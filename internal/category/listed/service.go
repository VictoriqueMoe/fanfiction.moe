package listed

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
)

type (
	Service interface {
		FandomForTitle(ctx context.Context, userID uuid.UUID, ref model.ExternalRef) (*dto.CategoryResponse, error)
		FandomForTitleName(ctx context.Context, userID uuid.UUID, names []string) (uuid.UUID, error)
		LinkFandom(ctx context.Context, userID, categoryID uuid.UUID) (*dto.CategoryResponse, error)
		RunFetcher(stop <-chan struct{})
	}

	service struct {
		repo          repository.ListedRepository
		anilist       *anilist
		categories    category.Service
		notifications notification.Service
		hub           *ws.Hub
		wake          chan struct{}
	}
)

const (
	messageMoreCharacters = "fandom_characters"
	batchSize             = 50
	failurePause          = 5 * time.Minute
	maxAliases            = 50
	maxNameRunes          = 100
	referenceFandom       = "category"
)

func NewService(repo repository.ListedRepository, categories category.Service, notifications notification.Service, hub *ws.Hub) Service {
	return &service{repo: repo, anilist: newAnilist(), categories: categories, notifications: notifications, hub: hub, wake: make(chan struct{}, 1)}
}

func (s *service) FandomForTitle(ctx context.Context, userID uuid.UUID, ref model.ExternalRef) (*dto.CategoryResponse, error) {
	title, err := s.repo.GetTitle(ctx, ref)
	if err != nil {
		return nil, err
	}
	if title == nil {
		return nil, ErrUnknownTitle
	}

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
		ref, err := s.repo.FindTitleByName(ctx, name)
		if err != nil {
			return uuid.Nil, err
		}
		if ref == nil {
			continue
		}

		fandom, err := s.FandomForTitle(ctx, userID, *ref)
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
		ref, err := s.repo.FindUnlinkedTitleByName(ctx, spec.ExternalName{MediaType: *fandom.MediaType, Name: name})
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
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *service) RunFetcher(stop <-chan struct{}) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		<-stop
		cancel()
	}()

	for {
		var retry <-chan time.Time
		if wait := s.fetchQueue(ctx); wait > 0 {
			retry = time.After(wait)
		}

		select {
		case <-stop:
			return
		case <-s.wake:
		case <-retry:
		}
	}
}

func (s *service) fetchQueue(ctx context.Context) time.Duration {
	for {
		queued, err := s.repo.ListQueue(ctx, batchSize)
		if ctx.Err() != nil {
			return 0
		}
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Msg("could not read the queue of titles to fetch")

			return failurePause
		}

		if len(queued) > 0 {
			wait, err := s.fetch(ctx, queued)
			if ctx.Err() != nil {
				return 0
			}
			if err != nil {
				logger.Ctx(ctx).Error().Err(err).Msg("could not fetch queued titles")

				return wait
			}
		}

		if err := s.linkWaiting(ctx); err != nil {
			logger.Ctx(ctx).Error().Err(err).Msg("could not link fetched titles to their fandoms")
		}

		if len(queued) == 0 {
			return 0
		}
	}
}

func (s *service) fetch(ctx context.Context, refs []model.ExternalRef) (time.Duration, error) {
	kind := refs[0].Kind
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		ids = append(ids, ref.ExternalID)
	}

	entries, err := s.anilist.fetch(ctx, kind, ids)
	if limited, ok := errors.AsType[*RateLimitedError](err); ok {
		return limited.RetryAfter, err
	}
	if err != nil {
		return failurePause, err
	}

	if err := s.repo.SaveBatch(ctx, spec.ExternalBatch{MediaType: kind.MediaType(), Requested: refs, Entries: entries}); err != nil {
		return failurePause, err
	}

	logger.Ctx(ctx).Info().Int("count", len(entries)).Msg("fetched queued titles")

	return 0, nil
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

	fetched := make([]*model.ExternalTitleRow, 0, len(franchise))
	for _, member := range franchise {
		if member.Fetched {
			fetched = append(fetched, member)
		}
	}

	root := mostPopular(fetched)
	target := *title.CategoryID
	if root.CategoryID != nil {
		target = *root.CategoryID
	}

	names := namesFor(root)
	merges, err := s.mergesFor(ctx, fetched, target, root.MediaType, names[0])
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
		Aliases:   aliasesOf(fetched),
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

func (s *service) franchiseOf(ctx context.Context, ref model.ExternalRef) ([]*model.ExternalTitleRow, bool, error) {
	franchise, err := s.repo.ListFranchise(ctx, ref)
	if err != nil {
		return nil, false, err
	}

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

func mostPopular(titles []*model.ExternalTitleRow) *model.ExternalTitleRow {
	return slices.MaxFunc(titles, func(a, b *model.ExternalTitleRow) int {
		if a.Popularity != b.Popularity {
			return cmp.Compare(a.Popularity, b.Popularity)
		}

		return cmp.Compare(startYear(b), startYear(a))
	})
}

func startYear(title *model.ExternalTitleRow) int {
	if title.StartYear == nil {
		return math.MaxInt
	}

	return *title.StartYear
}

func (s *service) mergesFor(ctx context.Context, chain []*model.ExternalTitleRow, target uuid.UUID, mediaType, name string) ([]uuid.UUID, error) {
	var merges []uuid.UUID
	for _, member := range chain {
		if member.CategoryID != nil && *member.CategoryID != target && !slices.Contains(merges, *member.CategoryID) {
			merges = append(merges, *member.CategoryID)
		}
	}

	existing, err := s.repo.FindFandom(ctx, spec.ExternalName{MediaType: mediaType, Name: name})
	if err != nil {
		return nil, err
	}

	if existing != nil && !existing.FromExternal && existing.ID != target && !slices.Contains(merges, existing.ID) {
		merges = append(merges, existing.ID)
	}

	return merges, nil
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

func displayTitle(title *model.ExternalTitleRow) string {
	name := strings.TrimSpace(title.TitleEn)
	if name == "" {
		name = strings.TrimSpace(title.Title)
	}

	if utf8.RuneCountInString(name) > maxNameRunes {
		name = strings.TrimSpace(string([]rune(name)[:maxNameRunes]))
	}

	return name
}

func namesFor(title *model.ExternalTitleRow) []string {
	name := displayTitle(title)
	names := []string{name}

	if title.StartYear != nil {
		names = append(names, fmt.Sprintf("%s (%d)", name, *title.StartYear))
	}

	return append(names, fmt.Sprintf("%s (%s %s)", name, title.Kind, title.ExternalID))
}

func aliasesOf(chain []*model.ExternalTitleRow) []string {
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
