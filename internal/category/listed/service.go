package listed

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/external"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

type (
	Service interface {
		FandomForTitle(ctx context.Context, userID uuid.UUID, ref model.ExternalRef) (*dto.CategoryResponse, error)
		FandomForTitleName(ctx context.Context, userID uuid.UUID, names []string) (uuid.UUID, error)
		LinkFandom(ctx context.Context, userID, categoryID uuid.UUID) (*dto.CategoryResponse, error)
		FetchTitles(ctx context.Context, refs []model.ExternalRef) error
		FetchQueued(ctx context.Context) (int, error)
		FillCharacterDetails(ctx context.Context, characterID, viewerID uuid.UUID) bool
		FoldDuplicateFandoms(ctx context.Context) (int, error)
		SplitMixedFandoms(ctx context.Context) (int, error)
		SyncTitleLists(ctx context.Context) (int, error)
	}

	service struct {
		repo          repository.ListedRepository
		categoryRepo  repository.CategoryRepository
		wranglingRepo repository.WranglingRepository
		sources       *external.Manager
		categories    category.Service
		notifications notification.Service
		hub           *ws.Hub
		fetching      sync.Mutex
		pending       atomic.Bool
		detailMu      sync.Mutex
		detailing     map[uuid.UUID][]uuid.UUID
	}
)

const (
	messageMoreCharacters   = "fandom_characters"
	messageCharacterDetails = "character_details"
	batchSize               = 50
	listChunk               = 5000
	maxAliases              = 50
	maxNameRunes            = 100
	referenceFandom         = "category"
)

func NewService(repo repository.ListedRepository, categoryRepo repository.CategoryRepository, wranglingRepo repository.WranglingRepository, sources *external.Manager, categories category.Service, notifications notification.Service, hub *ws.Hub) Service {
	return &service{repo: repo, categoryRepo: categoryRepo, wranglingRepo: wranglingRepo, sources: sources, categories: categories, notifications: notifications, hub: hub, detailing: map[uuid.UUID][]uuid.UUID{}}
}

func (s *service) FandomForTitle(ctx context.Context, userID uuid.UUID, ref model.ExternalRef) (*dto.CategoryResponse, error) {
	title, err := s.repo.GetTitle(ctx, ref)
	if err != nil {
		return nil, err
	}
	if title == nil {
		return nil, ErrUnknownTitle
	}

	return s.claimFandom(ctx, userID, title)
}

func (s *service) claimFandom(ctx context.Context, userID uuid.UUID, title *model.ExternalTitle) (*dto.CategoryResponse, error) {
	ref := title.ExternalRef

	categoryID, err := s.repo.Claim(ctx, spec.ExternalClaim{Title: ref, MediaType: title.MediaType, UserID: userID, Names: namesFor(title)})
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrUnknownTitle
	}
	if err != nil {
		return nil, err
	}

	if _, err := s.link(ctx, ref, userID); err != nil {
		return nil, err
	}

	s.wakeFetcher()

	linked, err := s.repo.GetTitle(ctx, ref)
	if err != nil {
		return nil, err
	}
	if linked != nil && linked.CategoryID != nil {
		categoryID = *linked.CategoryID
	}

	return s.categories.Get(ctx, categoryID, userID)
}

func (s *service) FandomForTitleName(ctx context.Context, userID uuid.UUID, names []string) (uuid.UUID, error) {
	for _, name := range names {
		title, err := s.repo.FindTitleByName(ctx, name)
		if err != nil {
			return uuid.Nil, err
		}
		if title == nil {
			continue
		}

		fandom, err := s.claimFandom(ctx, userID, title)
		if err != nil {
			return uuid.Nil, err
		}

		return fandom.ID, nil
	}

	return uuid.Nil, nil
}

func (s *service) LinkFandom(ctx context.Context, userID, categoryID uuid.UUID) (*dto.CategoryResponse, error) {
	fandom, err := s.categories.Get(ctx, categoryID, userID)
	if err != nil {
		return nil, err
	}
	if fandom.External != "" || fandom.MediaType == nil {
		return fandom, nil
	}

	for _, name := range append([]string{fandom.Name}, fandom.Aliases...) {
		ref, err := s.repo.FindUnclaimedTitleByName(ctx, spec.ExternalName{MediaType: *fandom.MediaType, Name: name})
		if err != nil {
			return nil, err
		}
		if ref == nil {
			continue
		}

		if _, err := s.repo.Claim(ctx, spec.ExternalClaim{Title: *ref, MediaType: *fandom.MediaType, UserID: userID, Names: []string{fandom.Name}}); err != nil {
			return nil, err
		}

		if _, err := s.link(ctx, *ref, userID); err != nil {
			return nil, err
		}

		s.wakeFetcher()

		return s.categories.Get(ctx, categoryID, userID)
	}

	return fandom, nil
}

func (s *service) wakeFetcher() {
	go func() {
		ctx, span := otel.Tracer(tracerName).Start(context.Background(), "fetch picked outside titles")
		defer span.End()

		fetched, err := s.FetchQueued(ctx)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			logger.Ctx(ctx).Error().Err(err).Int("count", fetched).Msg("could not fetch picked outside titles")

			return
		}

		if fetched > 0 {
			logger.Ctx(ctx).Info().Int("count", fetched).Msg("fetched picked outside titles")
		}
	}()
}

func (s *service) FillCharacterDetails(ctx context.Context, characterID, viewerID uuid.UUID) bool {
	if s.waitForDetails(characterID, viewerID) {
		return true
	}

	source, err := s.repo.GetCharacterSource(ctx, characterID)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("character_id", characterID.String()).Msg("could not tell whether an outside character needs filling in")

		return false
	}
	if source == nil || source.DetailsFetched {
		return false
	}

	s.detailMu.Lock()
	if viewers, busy := s.detailing[characterID]; busy {
		s.detailing[characterID] = append(viewers, viewerID)
		s.detailMu.Unlock()

		return true
	}
	s.detailing[characterID] = []uuid.UUID{viewerID}
	s.detailMu.Unlock()

	go func() {
		ctx, span := otel.Tracer(tracerName).Start(context.WithoutCancel(ctx), "fill in an outside character")
		defer span.End()

		err := s.storeCharacterDetails(ctx, characterID, source)

		s.detailMu.Lock()
		viewers := s.detailing[characterID]
		delete(s.detailing, characterID)
		s.detailMu.Unlock()

		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			logger.Ctx(ctx).Error().Err(err).Str("character_id", characterID.String()).Msg("could not fill in an outside character")

			return
		}

		s.hub.SendToUsers(slices.DeleteFunc(viewers, func(id uuid.UUID) bool { return id == uuid.Nil }), ws.Message{Type: messageCharacterDetails, Data: dto.CharacterDetailsResponse{CharacterID: characterID}})
	}()

	return true
}

func (s *service) waitForDetails(characterID, viewerID uuid.UUID) bool {
	s.detailMu.Lock()
	defer s.detailMu.Unlock()

	viewers, busy := s.detailing[characterID]
	if busy {
		s.detailing[characterID] = append(viewers, viewerID)
	}

	return busy
}

func (s *service) storeCharacterDetails(ctx context.Context, characterID uuid.UUID, source *model.ExternalCharacterSource) error {
	found, err := s.sources.FetchCharacters(ctx, source.MediaType, []string{source.SourceID})
	if err != nil {
		return err
	}

	details := spec.ExternalCharacterDetailsSave{CharacterID: characterID}
	for _, candidate := range found {
		if candidate.SourceID == source.SourceID {
			details.Description = richtext.FromPlainText(candidate.Description)
			details.Backstory, _ = richtext.Rich.Clean(candidate.About, richtext.MaxBytes)
			details.ImageURL = candidate.ImageURL
			details.ImageCredit = candidate.ImageCredit
			details.ImageSourceURL = candidate.ImageSourceURL
		}
	}

	return s.repo.StoreCharacterDetails(ctx, details)
}

func (s *service) SyncTitleLists(ctx context.Context) (int, error) {
	total := 0

	var errs []error
	for _, mediaType := range s.sources.MediaTypes() {
		started := time.Now()
		logger.Ctx(ctx).Info().Str("media_type", mediaType).Msg("syncing outside title list")

		listings, err := s.sources.List(ctx, mediaType)
		if err != nil {
			errs = append(errs, fmt.Errorf("list %s: %w", mediaType, err))
			continue
		}

		changed, err := s.saveList(ctx, mediaType, listings)
		total += changed
		if err != nil {
			errs = append(errs, fmt.Errorf("save %s list: %w", mediaType, err))
			continue
		}

		ranked, err := s.repo.RankListings(ctx, mediaType)
		if err != nil {
			errs = append(errs, fmt.Errorf("rank %s list: %w", mediaType, err))
			continue
		}

		logger.Ctx(ctx).Info().Str("media_type", mediaType).Int("listed", len(listings)).Int("changed", changed).Int("reranked", ranked).Dur("took", time.Since(started)).Msg("synced outside title list")
	}

	return total, errors.Join(errs...)
}

func (s *service) saveList(ctx context.Context, mediaType string, listings []spec.ExternalListing) (int, error) {
	changed := 0
	for chunk := range slices.Chunk(listings, listChunk) {
		saved, err := s.repo.UpsertListings(ctx, spec.ExternalListings{MediaType: mediaType, Listings: chunk})
		if err != nil {
			return changed, err
		}
		changed += saved
	}

	return changed, nil
}

func (s *service) FetchTitles(ctx context.Context, refs []model.ExternalRef) error {
	if len(refs) == 0 {
		return nil
	}

	if err := s.fetch(ctx, refs, triggerBackground); err != nil {
		return err
	}

	return s.linkWaiting(ctx)
}

func (s *service) FetchQueued(ctx context.Context) (int, error) {
	s.pending.Store(true)

	total := 0
	for s.pending.Load() && s.fetching.TryLock() {
		fetched, err := s.drainQueue(ctx)
		total += fetched
		if err != nil {
			return total, err
		}
	}

	return total, nil
}

func (s *service) drainQueue(ctx context.Context) (int, error) {
	defer s.fetching.Unlock()

	total := 0
	for s.pending.Swap(false) {
		for {
			queued, err := s.repo.ListQueue(ctx, batchSize)
			if err != nil {
				return total, err
			}

			if len(queued) > 0 {
				if err := s.fetch(ctx, queued, triggerPick); err != nil {
					return total, err
				}
				total += len(queued)
			}

			if err := s.linkWaiting(ctx); err != nil {
				return total, err
			}

			if len(queued) == 0 {
				break
			}
		}
	}

	return total, nil
}

func (s *service) fetch(ctx context.Context, refs []model.ExternalRef, trigger string) error {
	byKind := map[model.ExternalKind][]model.ExternalRef{}
	for _, ref := range refs {
		byKind[ref.Kind] = append(byKind[ref.Kind], ref)
	}

	for kind, requested := range byKind {
		ids := make([]string, 0, len(requested))
		for _, ref := range requested {
			ids = append(ids, ref.ExternalID)
		}

		entries, err := s.sources.Fetch(ctx, kind, ids)
		if err != nil {
			fetchFailures.WithLabelValues(string(kind), trigger, failureReason(err)).Inc()

			return fmt.Errorf("fetch %d %s titles: %w", len(requested), kind, err)
		}

		if err := s.repo.SaveBatch(ctx, spec.ExternalBatch{MediaType: kind.MediaType(), Requested: requested, Entries: entries}); err != nil {
			fetchFailures.WithLabelValues(string(kind), trigger, failureSave).Inc()

			return fmt.Errorf("save %d %s titles: %w", len(requested), kind, err)
		}

		recordFetched(kind, trigger, requested, entries)
		logger.Ctx(ctx).Debug().Str("kind", string(kind)).Str("trigger", trigger).Int("asked", len(requested)).Int("returned", len(entries)).Msg("fetched outside titles")
	}

	return nil
}

func (s *service) linkWaiting(ctx context.Context) error {
	waiting, err := s.repo.ListUnlinked(ctx)
	if err != nil {
		return err
	}

	var errs []error
	covered := map[model.ExternalRef]bool{}
	for _, ref := range waiting {
		if covered[ref] {
			continue
		}

		linked, err := s.link(ctx, ref, uuid.Nil)
		if err != nil {
			errs = append(errs, fmt.Errorf("link %s %s: %w", ref.Kind, ref.ExternalID, err))
			continue
		}

		for _, done := range linked {
			covered[done] = true
		}
	}

	return errors.Join(errs...)
}

func (s *service) link(ctx context.Context, ref model.ExternalRef, picker uuid.UUID) ([]model.ExternalRef, error) {
	title, err := s.repo.GetTitle(ctx, ref)
	if err != nil {
		return nil, err
	}
	if title == nil || title.CategoryID == nil || title.Linked {
		return nil, nil
	}

	franchise, complete, err := s.franchiseOf(ctx, title.ExternalRef)
	if err != nil || !title.Fetched {
		return nil, err
	}

	fetched := make([]*model.ExternalTitle, 0, len(franchise))
	for _, member := range franchise {
		if member.Fetched {
			fetched = append(fetched, member)
		}
	}

	root := namedAfter(fetched)
	target := *title.CategoryID
	if root.CategoryID != nil {
		target = *root.CategoryID
	}

	names := namesFor(root)
	aliases := aliasesOf(fetched)
	merges, err := s.mergesFor(ctx, fetched, target, slices.Concat(names, aliases))
	if err != nil {
		return nil, err
	}

	refs := make([]model.ExternalRef, 0, len(fetched))
	for _, member := range fetched {
		refs = append(refs, member.ExternalRef)
	}

	waiters, err := s.repo.LinkFranchise(ctx, spec.FranchiseLink{
		Chain:     spec.ExternalChain{CategoryID: target, Titles: refs},
		MediaType: root.MediaType,
		MergeIDs:  merges,
		Names:     names,
		Aliases:   aliases,
		Complete:  complete,
	})
	if err != nil {
		return nil, err
	}

	if complete {
		s.tellWaiters(ctx, waiters, picker, target, names[0])
	} else {
		s.hub.SendToUsers(waiters, ws.Message{Type: messageMoreCharacters, Data: dto.FandomCharactersResponse{CategoryID: target}})
	}

	return refs, nil
}

func (s *service) franchiseOf(ctx context.Context, ref model.ExternalRef) ([]*model.ExternalTitle, bool, error) {
	connected, err := s.repo.ListFranchise(ctx, ref)
	if err != nil {
		return nil, false, err
	}

	franchise := groupOf(groupFranchise(connected), ref)

	complete := true
	for _, member := range franchise {
		if member.Fetched {
			continue
		}

		complete = false
		if err := s.repo.Queue(ctx, member.ExternalRef); err != nil {
			return nil, false, err
		}
	}

	return franchise, complete, nil
}

func mostPopular(titles []*model.ExternalTitle) *model.ExternalTitle {
	return slices.MaxFunc(titles, func(a, b *model.ExternalTitle) int {
		if a.Popularity != b.Popularity {
			return cmp.Compare(a.Popularity, b.Popularity)
		}

		return cmp.Compare(startYear(b), startYear(a))
	})
}

func startYear(title *model.ExternalTitle) int {
	if title.StartYear == nil {
		return math.MaxInt
	}

	return *title.StartYear
}

func (s *service) mergesFor(ctx context.Context, chain []*model.ExternalTitle, target uuid.UUID, names []string) ([]uuid.UUID, error) {
	var merges []uuid.UUID
	for _, member := range chain {
		if member.CategoryID != nil && *member.CategoryID != target && !slices.Contains(merges, *member.CategoryID) {
			merges = append(merges, *member.CategoryID)
		}
	}

	handAdded, err := s.categoryRepo.ListHandAddedFandoms(ctx, names)
	if err != nil {
		return nil, err
	}

	for _, id := range handAdded {
		if id != target && !slices.Contains(merges, id) {
			merges = append(merges, id)
		}
	}

	return merges, nil
}

func (s *service) FoldDuplicateFandoms(ctx context.Context) (int, error) {
	folds, err := s.categoryRepo.ListFoldableFandoms(ctx)
	if err != nil {
		return 0, err
	}

	folded := 0

	var errs []error
	for _, fold := range folds {
		if err := s.wranglingRepo.MergeCategory(ctx, fold); err != nil {
			errs = append(errs, fmt.Errorf("fold fandom %s into %s: %w", fold.SourceID, fold.TargetID, err))
			continue
		}

		folded++
	}

	return folded, errors.Join(errs...)
}

func (s *service) SplitMixedFandoms(ctx context.Context) (int, error) {
	ids, err := s.repo.ListCategoriesWithTitles(ctx)
	if err != nil {
		return 0, err
	}

	split := 0

	var errs []error
	for _, id := range ids {
		parts, err := s.splitFandom(ctx, id)
		if err != nil {
			errs = append(errs, fmt.Errorf("split fandom %s: %w", id, err))
			continue
		}

		split += parts
	}

	return split, errors.Join(errs...)
}

func (s *service) splitFandom(ctx context.Context, id uuid.UUID) (int, error) {
	titles, err := s.repo.ListCategoryTitles(ctx, id)
	if err != nil {
		return 0, err
	}

	groups := groupFranchise(titles)
	if len(groups) < 2 {
		return 0, nil
	}

	fandom, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return 0, err
	}
	if fandom == nil || fandom.MediaType == nil {
		return 0, nil
	}

	split := splitOf(fandom.Name, groups)
	if len(split.Parts) == 0 {
		return 0, nil
	}

	split.SourceID = id
	split.MediaType = *fandom.MediaType

	results, err := s.repo.SplitFandom(ctx, split)
	if err != nil {
		return 0, err
	}

	s.tellRefiled(ctx, fandom.Name, results)

	return len(results), nil
}

func (s *service) tellRefiled(ctx context.Context, from string, results []model.SplitOffFandom) {
	var params []dto.NotifyParams
	for _, result := range results {
		if len(result.Stories) == 0 {
			continue
		}

		fandom, err := s.categoryRepo.GetByID(ctx, result.CategoryID)
		if err != nil || fandom == nil {
			logger.Ctx(ctx).Warn().Err(err).Str("category", result.CategoryID.String()).Msg("split fandom: writers not told where their stories went")
			continue
		}

		for _, story := range result.Stories {
			params = append(params, dto.NotifyParams{
				RecipientID:   story.AuthorID,
				Type:          dto.NotifStoryRefiled,
				ReferenceID:   story.FanficID,
				ReferenceType: "fanfic",
				Message:       fmt.Sprintf("“%s” is now filed under %s instead of %s.", story.Title, fandom.Name, from),
			})
		}
	}

	if len(params) > 0 {
		s.notifications.NotifyMany(context.WithoutCancel(ctx), params)
	}
}

func (s *service) tellWaiters(ctx context.Context, waiters []uuid.UUID, picker, categoryID uuid.UUID, name string) {
	params := make([]dto.NotifyParams, 0, len(waiters))
	for _, userID := range waiters {
		if userID == picker {
			continue
		}

		params = append(params, dto.NotifyParams{
			RecipientID:   userID,
			Type:          dto.NotifCharactersReady,
			ReferenceID:   categoryID,
			ReferenceType: referenceFandom,
			Message:       name,
		})
	}

	if len(params) > 0 {
		s.notifications.NotifyMany(ctx, params)
	}
}

func displayTitle(title *model.ExternalTitle) string {
	name := strings.TrimSpace(title.TitleEn)
	if name == "" {
		name = strings.TrimSpace(title.Title)
	}

	if utf8.RuneCountInString(name) > maxNameRunes {
		name = strings.TrimSpace(string([]rune(name)[:maxNameRunes]))
	}

	return name
}

func namesFor(title *model.ExternalTitle) []string {
	name := displayTitle(title)
	names := []string{name}

	if title.StartYear != nil {
		names = append(names, fmt.Sprintf("%s (%d)", name, *title.StartYear))
	}

	return append(names, fmt.Sprintf("%s (%s %s)", name, title.Kind, title.ExternalID))
}

func aliasesOf(chain []*model.ExternalTitle) []string {
	seen := map[string]bool{}
	var aliases []string

	for _, member := range chain {
		candidates := append([]string{member.Title, member.TitleEn, member.TitleJa}, member.Synonyms...)
		for _, candidate := range candidates {
			candidate = strings.Join(strings.Fields(candidate), " ")
			key := strings.ToLower(candidate)
			if candidate == "" || seen[key] || utf8.RuneCountInString(candidate) > maxNameRunes {
				continue
			}

			seen[key] = true
			aliases = append(aliases, candidate)
			if len(aliases) == maxAliases {
				return aliases
			}
		}
	}

	return aliases
}
