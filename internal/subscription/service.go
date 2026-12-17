package subscription

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

type (
	Service interface {
		Subscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error
		Unsubscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error
		IsSubscribed(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) (bool, error)
		List(ctx context.Context, reader spec.Reader, kind spec.SubscriptionKind, search string, page bounds.Page) (*dto.SubscriptionListResponse, error)
		FollowPairing(ctx context.Context, userID uuid.UUID, characterIDs [2]uuid.UUID, kind model.PairingKind) (uuid.UUID, error)

		ChapterPosted(ctx context.Context, story StoryRef, chapterID uuid.UUID, chapterNumber int)
		StoryPosted(ctx context.Context, story StoryRef, relations spec.FanficRelations)
		StoryChanged(ctx context.Context, story StoryRef, before, after spec.FanficRelations)
		SeriesGrew(ctx context.Context, seriesID uuid.UUID, seriesTitle string, story StoryRef)
		LorePageAdded(ctx context.Context, universe UniverseRef, pageID uuid.UUID, pageTitle string)
		CharacterAdded(ctx context.Context, universe UniverseRef, characterID uuid.UUID, characterName string)
	}

	StoryRef struct {
		ID        uuid.UUID
		AuthorID  uuid.UUID
		Title     string
		Language  string
		Anonymous bool
	}

	UniverseRef struct {
		ID      uuid.UUID
		OwnerID uuid.UUID
		Name    string
	}

	followed struct {
		ownerID  uuid.UUID
		title    string
		username string
	}

	reason struct {
		target spec.SubscriptionTarget
		params dto.NotifyParams
	}

	service struct {
		repo          repository.SubscriptionRepository
		fanficRepo    repository.FanficRepository
		seriesRepo    repository.SeriesRepository
		userRepo      repository.UserRepository
		categoryRepo  repository.CategoryRepository
		characterRepo repository.CharacterRepository
		blockSvc      block.Service
		notification  notification.Service
	}
)

func NewService(
	repo repository.SubscriptionRepository,
	fanficRepo repository.FanficRepository,
	seriesRepo repository.SeriesRepository,
	userRepo repository.UserRepository,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	blockSvc block.Service,
	notificationSvc notification.Service,
) Service {
	return &service{
		repo:          repo,
		fanficRepo:    fanficRepo,
		seriesRepo:    seriesRepo,
		userRepo:      userRepo,
		categoryRepo:  categoryRepo,
		characterRepo: characterRepo,
		blockSvc:      blockSvc,
		notification:  notificationSvc,
	}
}

func (s *service) ownerOf(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) (followed, error) {
	switch target.TargetKind {
	case spec.SubscriptionFanfic:
		story, err := s.fanficRepo.GetByID(ctx, target.TargetID)
		if err != nil {
			return followed{}, fmt.Errorf("load story: %w", err)
		}

		if story == nil || (story.Status == model.FanficStatusDraft && story.Author.ID != userID) {
			return followed{}, ErrNotFound
		}

		return followed{ownerID: story.Author.ID, title: story.Title}, nil
	case spec.SubscriptionSeries:
		series, err := s.seriesRepo.Get(ctx, target.TargetID)
		if errors.Is(err, daoerr.ErrNotFound) {
			return followed{}, ErrNotFound
		}

		if err != nil {
			return followed{}, fmt.Errorf("load series: %w", err)
		}

		return followed{ownerID: series.Author.ID, title: series.Title}, nil
	case spec.SubscriptionUser:
		member, err := s.userRepo.GetByID(ctx, target.TargetID)
		if err != nil {
			return followed{}, fmt.Errorf("load member: %w", err)
		}

		if member == nil {
			return followed{}, ErrNotFound
		}

		return followed{ownerID: member.ID, title: member.DisplayLabel(), username: member.Username}, nil
	case spec.SubscriptionUniverse:
		universe, err := s.categoryRepo.GetByID(ctx, target.TargetID)
		if err != nil {
			return followed{}, fmt.Errorf("load universe: %w", err)
		}

		if universe == nil || universe.Kind != model.CategoryKindUniverse || universe.MergedInto != nil || universe.Universe == nil || universe.Universe.Deleted {
			return followed{}, ErrNotFound
		}

		return followed{ownerID: universe.Universe.Owner.ID, title: universe.Name}, nil
	case spec.SubscriptionFandom:
		fandom, err := s.categoryRepo.GetByID(ctx, target.TargetID)
		if err != nil {
			return followed{}, fmt.Errorf("load fandom: %w", err)
		}

		if fandom == nil || fandom.Kind != model.CategoryKindMedia || fandom.MergedInto != nil {
			return followed{}, ErrNotFound
		}

		return followed{title: fandom.Name}, nil
	case spec.SubscriptionCharacter:
		character, err := s.characterRepo.GetByID(ctx, target.TargetID)
		if err != nil {
			return followed{}, fmt.Errorf("load character: %w", err)
		}

		if character == nil || character.MergedInto != nil {
			return followed{}, ErrNotFound
		}

		owner := uuid.Nil
		if character.Owner != nil {
			owner = character.Owner.ID
		}

		return followed{ownerID: owner, title: character.Name}, nil
	case spec.SubscriptionPairing:
		pairing, err := s.characterRepo.GetPairing(ctx, target.TargetID)
		if err != nil {
			return followed{}, err
		}

		if pairing == nil {
			return followed{}, ErrNotFound
		}

		return followed{title: pairing.Title()}, nil
	}

	return followed{}, ErrUnknownKind
}

func (s *service) Subscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error {
	if target.TargetKind == spec.SubscriptionUser && target.TargetID == userID {
		return ErrCannotFollowSelf
	}

	owner, err := s.ownerOf(ctx, userID, target)
	if err != nil {
		return err
	}

	if owner.ownerID != uuid.Nil {
		blocked, err := s.blockSvc.IsBlockedEither(ctx, userID, owner.ownerID)
		if err != nil {
			return fmt.Errorf("block check: %w", err)
		}

		if blocked {
			return block.ErrUserBlocked
		}
	}

	return s.repo.Subscribe(ctx, spec.SubscriptionRef{UserID: userID, TargetKind: target.TargetKind, TargetID: target.TargetID})
}

func (s *service) FollowPairing(ctx context.Context, userID uuid.UUID, characterIDs [2]uuid.UUID, kind model.PairingKind) (uuid.UUID, error) {
	if characterIDs[0] == characterIDs[1] {
		return uuid.Nil, ErrPairingOfOne
	}

	if !kind.Known() {
		return uuid.Nil, ErrUnknownPairingKind
	}

	characters, err := s.characterRepo.ListByIDs(ctx, characterIDs[:])
	if err != nil {
		return uuid.Nil, err
	}

	if len(characters) != len(characterIDs) {
		return uuid.Nil, ErrNotFound
	}

	for _, character := range characters {
		if character.MergedInto != nil {
			return uuid.Nil, ErrNotFound
		}
	}

	pairingID, err := s.characterRepo.FindOrCreatePairing(ctx, spec.NewPairing(characterIDs[0], characterIDs[1], kind))
	if err != nil {
		return uuid.Nil, err
	}

	if err := s.Subscribe(ctx, userID, spec.SubscriptionTarget{TargetKind: spec.SubscriptionPairing, TargetID: pairingID}); err != nil {
		return uuid.Nil, err
	}

	return pairingID, nil
}

func (s *service) Unsubscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error {
	if !knownKind(target.TargetKind) {
		return ErrUnknownKind
	}

	_, err := s.repo.Unsubscribe(ctx, spec.SubscriptionRef{UserID: userID, TargetKind: target.TargetKind, TargetID: target.TargetID})

	return err
}

func (s *service) IsSubscribed(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) (bool, error) {
	if !knownKind(target.TargetKind) {
		return false, ErrUnknownKind
	}

	return s.repo.IsSubscribed(ctx, spec.SubscriptionRef{UserID: userID, TargetKind: target.TargetKind, TargetID: target.TargetID})
}

func (s *service) List(ctx context.Context, reader spec.Reader, kind spec.SubscriptionKind, search string, page bounds.Page) (*dto.SubscriptionListResponse, error) {
	if !knownKind(kind) {
		return nil, ErrUnknownKind
	}

	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, err
	}

	listing := spec.SubscriptionPage{Reader: reader, ExcludeUserIDs: blockedIDs, Kind: kind, Search: search, Limit: page.Limit(), Offset: page.Offset()}

	rows, err := s.repo.ListOfKind(ctx, listing)
	if err != nil {
		return nil, err
	}

	counts, err := s.repo.CountByKind(ctx, spec.SubscriptionCounts{Reader: reader, ExcludeUserIDs: blockedIDs})
	if err != nil {
		return nil, err
	}

	hidden := 0
	if kind == spec.SubscriptionFanfic {
		hidden, err = s.repo.CountHiddenStories(ctx, listing)
		if err != nil {
			return nil, err
		}
	}

	total := counts[string(kind)]
	if search != "" {
		total = 0
		if len(rows) > 0 {
			total = int(rows[0].Total)
		}
	}

	result := &dto.SubscriptionListResponse{
		Subscriptions: make([]dto.SubscriptionResponse, 0, len(rows)),
		Counts:        counts,
		Total:         total,
		HiddenCount:   hidden,
		Limit:         page.Limit(),
		Offset:        page.Offset(),
	}
	for _, row := range rows {
		result.Subscriptions = append(result.Subscriptions, dto.SubscriptionResponse{
			Kind:      string(kind),
			ID:        row.TargetID,
			Title:     row.Title,
			Username:  row.Username,
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return result, nil
}

func (s *service) ChapterPosted(ctx context.Context, story StoryRef, chapterID uuid.UUID, chapterNumber int) {
	go s.fanOut(context.WithoutCancel(ctx), spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story.ID}, story.Language, dto.NotifyParams{
		Type:          dto.NotifStoryUpdated,
		ReferenceID:   chapterID,
		ReferenceType: "chapter",
		ActorID:       story.AuthorID,
		HideActor:     story.Anonymous,
		Message:       story.Title,
		EmailAction:   fmt.Sprintf("posted chapter %d of", chapterNumber),
		EmailTitle:    story.Title,
		EmailLink:     fmt.Sprintf("/stories/%s/chapters/%d", story.ID, chapterNumber),
	})
}

func (s *service) StoryPosted(ctx context.Context, story StoryRef, relations spec.FanficRelations) {
	go s.tellAboutStory(context.WithoutCancel(ctx), story, spec.FanficRelations{}, relations, true)
}

func (s *service) StoryChanged(ctx context.Context, story StoryRef, before, after spec.FanficRelations) {
	go s.tellAboutStory(context.WithoutCancel(ctx), story, before, after, false)
}

func (s *service) SeriesGrew(ctx context.Context, seriesID uuid.UUID, seriesTitle string, story StoryRef) {
	go s.fanOut(context.WithoutCancel(ctx), spec.SubscriptionTarget{TargetKind: spec.SubscriptionSeries, TargetID: seriesID}, story.Language, dto.NotifyParams{
		Type:          dto.NotifSeriesUpdated,
		ReferenceID:   story.ID,
		ReferenceType: "fanfic",
		ActorID:       story.AuthorID,
		Message:       seriesTitle,
		EmailAction:   fmt.Sprintf("added a story to %s:", seriesTitle),
		EmailTitle:    story.Title,
		EmailLink:     "/stories/" + story.ID.String(),
	})
}

func (s *service) LorePageAdded(ctx context.Context, universe UniverseRef, pageID uuid.UUID, pageTitle string) {
	go s.fanOut(context.WithoutCancel(ctx), spec.SubscriptionTarget{TargetKind: spec.SubscriptionUniverse, TargetID: universe.ID}, "", dto.NotifyParams{
		Type:          dto.NotifUniverseLore,
		ReferenceID:   pageID,
		ReferenceType: "lore_page",
		ActorID:       universe.OwnerID,
		Message:       universe.Name,
		EmailAction:   fmt.Sprintf("added a lore page to %s:", universe.Name),
		EmailTitle:    pageTitle,
		EmailLink:     "/lore/" + pageID.String(),
	})
}

func (s *service) CharacterAdded(ctx context.Context, universe UniverseRef, characterID uuid.UUID, characterName string) {
	go s.fanOut(context.WithoutCancel(ctx), spec.SubscriptionTarget{TargetKind: spec.SubscriptionUniverse, TargetID: universe.ID}, "", dto.NotifyParams{
		Type:          dto.NotifUniverseCharacter,
		ReferenceID:   characterID,
		ReferenceType: "character",
		ActorID:       universe.OwnerID,
		Message:       universe.Name,
		EmailAction:   fmt.Sprintf("added a character to %s:", universe.Name),
		EmailTitle:    characterName,
		EmailLink:     "/characters/" + characterID.String(),
	})
}

func (s *service) tellAboutStory(ctx context.Context, story StoryRef, before, after spec.FanficRelations, toFollowers bool) {
	reasons, err := s.storyReasons(ctx, story, before, after, toFollowers)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("fanfic_id", story.ID.String()).Msg("the universes, pairings and characters a story was newly filed under could not be loaded, their subscribers were not told")

		return
	}

	s.fanOutOnce(ctx, story.AuthorID, story.Language, reasons)
}

func (s *service) storyReasons(ctx context.Context, story StoryRef, before, after spec.FanficRelations, toFollowers bool) ([]reason, error) {
	storyParams := dto.NotifyParams{ReferenceID: story.ID, ReferenceType: "fanfic", ActorID: story.AuthorID, HideActor: story.Anonymous}

	var reasons []reason
	if toFollowers && !story.Anonymous {
		params := storyParams
		params.Type = dto.NotifAuthorPosted
		params.Message = story.Title
		params.EmailAction = "posted a new story,"
		params.EmailTitle = story.Title
		params.EmailLink = "/stories/" + story.ID.String()
		reasons = append(reasons, reason{target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: story.AuthorID}, params: params})
	}

	categories, err := s.categoryRepo.ListByIDs(ctx, added(before.CategoryIDs, after.CategoryIDs))
	if err != nil {
		return nil, err
	}

	for _, category := range categories {
		if category.MergedInto != nil {
			continue
		}

		kind := spec.SubscriptionFandom
		params := storyParams
		params.Type = dto.NotifFandomStory
		params.Message = category.Name

		if category.Kind == model.CategoryKindUniverse {
			kind = spec.SubscriptionUniverse
			params.Type = dto.NotifUniverseStory
			params.EmailAction = fmt.Sprintf("filed a new story in %s:", category.Name)
			params.EmailTitle = story.Title
			params.EmailLink = "/stories/" + story.ID.String()
		}

		reasons = append(reasons, reason{target: spec.SubscriptionTarget{TargetKind: kind, TargetID: category.ID}, params: params})
	}

	newPairs := make([]spec.Pairing, 0)
	known := pairsOf(before)
	for pair := range pairsOf(after) {
		if !known[pair] {
			newPairs = append(newPairs, pair)
		}
	}

	pairings, err := s.characterRepo.ListPairingsFor(ctx, newPairs)
	if err != nil {
		return nil, err
	}

	for _, pairing := range pairings {
		params := storyParams
		params.Type = dto.NotifPairingStory
		params.Message = pairing.Title()
		reasons = append(reasons, reason{target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionPairing, TargetID: pairing.ID}, params: params})
	}

	characters, err := s.characterRepo.ListByIDs(ctx, added(characterIDs(before.Characters), characterIDs(after.Characters)))
	if err != nil {
		return nil, err
	}

	for _, character := range characters {
		params := storyParams
		params.Type = dto.NotifCharacterStory
		params.Message = character.Name
		reasons = append(reasons, reason{target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionCharacter, TargetID: character.ID}, params: params})
	}

	return reasons, nil
}

func (s *service) fanOut(ctx context.Context, target spec.SubscriptionTarget, storyLanguage string, base dto.NotifyParams) {
	s.fanOutOnce(ctx, base.ActorID, storyLanguage, []reason{{target: target, params: base}})
}

func (s *service) fanOutOnce(ctx context.Context, actorID uuid.UUID, storyLanguage string, reasons []reason) {
	told := map[uuid.UUID]bool{}
	var params []dto.NotifyParams
	for _, cause := range reasons {
		subscribers, err := s.repo.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: cause.target, StoryLanguage: storyLanguage})
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Str("kind", string(cause.target.TargetKind)).Str("target_id", cause.target.TargetID.String()).Msg("subscribers could not be loaded, nobody was told about the update")

			continue
		}

		for _, subscriberID := range subscribers {
			if told[subscriberID] {
				continue
			}

			told[subscriberID] = true
			next := cause.params
			next.RecipientID = subscriberID
			params = append(params, next)
		}
	}

	if len(params) == 0 {
		return
	}

	actor, err := s.userRepo.GetByID(ctx, actorID)
	if err != nil || actor == nil {
		logger.Ctx(ctx).Error().Err(err).Str("actor_id", actorID.String()).Msg("author could not be loaded, subscribers were not told about the update")

		return
	}

	for i := range params {
		params[i].EmailActor = actor.DisplayLabel()
	}

	s.notification.NotifyMany(ctx, params)
}

func added(before, after []uuid.UUID) []uuid.UUID {
	had := make(map[uuid.UUID]bool, len(before))
	for _, id := range before {
		had[id] = true
	}

	fresh := make([]uuid.UUID, 0, len(after))
	for _, id := range after {
		if !had[id] {
			had[id] = true
			fresh = append(fresh, id)
		}
	}

	return fresh
}

func characterIDs(characters []spec.FanficCharacterChoice) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(characters))
	for _, character := range characters {
		ids = append(ids, character.CharacterID)
	}

	return ids
}

func pairsOf(relations spec.FanficRelations) map[spec.Pairing]bool {
	pairs := map[spec.Pairing]bool{}
	for _, pairing := range relations.Pairings {
		for i, first := range pairing.Members {
			for _, second := range pairing.Members[i+1:] {
				a, b := relations.Characters[first].CharacterID, relations.Characters[second].CharacterID
				if a != b {
					pairs[spec.NewPairing(a, b, pairing.Kind)] = true
				}
			}
		}
	}

	return pairs
}

func knownKind(kind spec.SubscriptionKind) bool {
	switch kind {
	case spec.SubscriptionFanfic, spec.SubscriptionSeries, spec.SubscriptionUser, spec.SubscriptionUniverse, spec.SubscriptionFandom, spec.SubscriptionCharacter, spec.SubscriptionPairing:
		return true
	}

	return false
}
