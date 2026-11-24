package wrangling

import (
	"context"
	"errors"
	"fmt"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/character"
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
		ListCategories(ctx context.Context, actorID uuid.UUID, search string, page bounds.Page) (*dto.WranglingCategoryListResponse, error)
		ApproveCategory(ctx context.Context, actorID, id uuid.UUID) error
		RenameCategory(ctx context.Context, actorID, id uuid.UUID, name string) error
		SetMediaType(ctx context.Context, actorID, id uuid.UUID, mediaType string) error
		MergeCategory(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error
		RejectCategory(ctx context.Context, actorID, id, moveToID uuid.UUID) error

		ListCharacters(ctx context.Context, actorID uuid.UUID, search string, page bounds.Page) (*dto.WranglingCharacterListResponse, error)
		ApproveCharacter(ctx context.Context, actorID, id uuid.UUID) error
		ApproveFanMade(ctx context.Context, actorID, id uuid.UUID) error
		MakeOriginal(ctx context.Context, actorID, id uuid.UUID) error
		RenameCharacter(ctx context.Context, actorID, id uuid.UUID, name string) error
		MoveCharacter(ctx context.Context, actorID, id, categoryID uuid.UUID) error
		MergeCharacter(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error
		RejectCharacter(ctx context.Context, actorID, id uuid.UUID) error

		ListStories(ctx context.Context, actorID uuid.UUID, query spec.WranglingStoryQuery) (*dto.WranglingStoryListResponse, error)
		ListStoryCharacters(ctx context.Context, actorID uuid.UUID, selection spec.StorySelection, targetID uuid.UUID) (*dto.StoryCharacterListResponse, error)
		MoveStories(ctx context.Context, actorID uuid.UUID, selection spec.StorySelection, targetID uuid.UUID, choices []spec.CharacterChoice) (int, error)
	}

	service struct {
		repo          repository.WranglingRepository
		categoryRepo  repository.CategoryRepository
		characterRepo repository.CharacterRepository
		fanficRepo    repository.FanficRepository
		categories    category.Service
		auditRepo     repository.AuditLogRepository
		authz         authz.Service
		notifications notification.Service
	}
)

func NewService(
	repo repository.WranglingRepository,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	fanficRepo repository.FanficRepository,
	categories category.Service,
	auditRepo repository.AuditLogRepository,
	authzSvc authz.Service,
	notifications notification.Service,
) Service {
	return &service{
		repo:          repo,
		categoryRepo:  categoryRepo,
		characterRepo: characterRepo,
		fanficRepo:    fanficRepo,
		categories:    categories,
		auditRepo:     auditRepo,
		authz:         authzSvc,
		notifications: notifications,
	}
}

func (s *service) ListCategories(ctx context.Context, actorID uuid.UUID, search string, page bounds.Page) (*dto.WranglingCategoryListResponse, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	rows, total, err := s.categoryRepo.ListUnreviewedMedia(ctx, spec.WranglingPage{Search: search, Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	similar, err := s.categoryRepo.ListSimilarMedia(ctx, ids)
	if err != nil {
		return nil, err
	}

	categories := make([]dto.WranglingCategoryResponse, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, row.ToResponse(similar[row.ID]))
	}

	return &dto.WranglingCategoryListResponse{Categories: categories, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) ListCharacters(ctx context.Context, actorID uuid.UUID, search string, page bounds.Page) (*dto.WranglingCharacterListResponse, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	rows, total, err := s.characterRepo.ListUnreviewed(ctx, spec.WranglingPage{Search: search, Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	similar, err := s.characterRepo.ListSimilar(ctx, ids)
	if err != nil {
		return nil, err
	}

	characters := make([]dto.WranglingCharacterResponse, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, row.ToResponse(similar[row.ID]))
	}

	return &dto.WranglingCharacterListResponse{Characters: characters, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) wranglableCategory(ctx context.Context, actorID, id uuid.UUID) (*model.Category, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	row, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, category.ErrNotFound
	}
	if row.Kind != model.CategoryKindMedia {
		return nil, ErrNotWranglable
	}
	if row.MergedInto != nil {
		return nil, category.ErrNotFound
	}

	return row, nil
}

func (s *service) wranglableCharacter(ctx context.Context, actorID, id uuid.UUID) (*model.Character, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	row, err := s.characterRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, character.ErrNotFound
	}
	if row.IsOriginal {
		return nil, ErrNotWranglable
	}
	if row.MergedInto != nil {
		return nil, character.ErrNotFound
	}

	return row, nil
}

func (s *service) ApproveCategory(ctx context.Context, actorID, id uuid.UUID) error {
	row, err := s.wranglableCategory(ctx, actorID, id)
	if err != nil {
		return err
	}

	if _, err := s.categoryRepo.ApproveMedia(ctx, id); err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCategoryApprove,
		TargetType: audit.TargetCategory,
		TargetID:   id.String(),
		Details:    "name=" + row.Name,
	})

	return nil
}

func (s *service) RenameCategory(ctx context.Context, actorID, id uuid.UUID, rawName string) error {
	row, err := s.wranglableCategory(ctx, actorID, id)
	if err != nil {
		return err
	}

	name, err := s.categories.CheckName(ctx, rawName)
	if err != nil {
		return err
	}

	err = s.categoryRepo.Rename(ctx, spec.CategoryRename{ID: id, Name: name})
	if errors.Is(err, daoerr.ErrConflict) {
		return category.ErrAlreadyExists
	}
	if err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCategoryRename,
		TargetType: audit.TargetCategory,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("from=%s to=%s", row.Name, name),
	})

	return nil
}

func (s *service) SetMediaType(ctx context.Context, actorID, id uuid.UUID, mediaType string) error {
	row, err := s.wranglableCategory(ctx, actorID, id)
	if err != nil {
		return err
	}

	known, err := s.categoryRepo.GetMediaType(ctx, mediaType)
	if err != nil {
		return err
	}
	if known == nil {
		return category.ErrUnknownMediaType
	}

	_, err = s.categoryRepo.SetMediaType(ctx, spec.CategoryMediaTypeChange{ID: id, MediaType: mediaType})
	if errors.Is(err, daoerr.ErrConflict) {
		return category.ErrAlreadyExists
	}
	if err != nil {
		return err
	}

	from := ""
	if row.MediaType != nil {
		from = *row.MediaType
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCategoryMediaType,
		TargetType: audit.TargetCategory,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("from=%s to=%s", from, mediaType),
	})

	return nil
}

func (s *service) MergeCategory(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return ErrForbidden
	}

	if sourceID == targetID {
		return ErrCannotMerge
	}

	rows, err := s.categoryRepo.ListByIDs(ctx, []uuid.UUID{sourceID, targetID})
	if err != nil {
		return err
	}
	if len(rows) != 2 {
		return category.ErrNotFound
	}

	for _, row := range rows {
		if row.Kind != model.CategoryKindMedia || row.MergedInto != nil {
			return ErrCannotMerge
		}
	}

	if err := s.repo.MergeCategory(ctx, spec.CategoryMerge{SourceID: sourceID, TargetID: targetID}); err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCategoryMerge,
		TargetType: audit.TargetCategory,
		TargetID:   sourceID.String(),
		Details:    "into=" + targetID.String(),
	})

	return nil
}

func (s *service) RejectCategory(ctx context.Context, actorID, id, moveToID uuid.UUID) error {
	row, err := s.wranglableCategory(ctx, actorID, id)
	if err != nil {
		return err
	}
	if row.Status != model.ReviewStatusUnreviewed {
		return ErrAlreadyReviewed
	}
	if moveToID == id {
		return ErrBadTarget
	}

	target, err := s.categoryRepo.GetByID(ctx, moveToID)
	if err != nil {
		return err
	}
	if target == nil || target.Kind != model.CategoryKindMedia || target.MergedInto != nil {
		return ErrBadTarget
	}

	affected, err := s.repo.RejectCategory(ctx, spec.CategoryReject{SourceID: id, TargetID: moveToID})
	if err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCategoryReject,
		TargetType: audit.TargetCategory,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("name=%s stories_moved_to=%s stories=%d", row.Name, target.Name, len(affected)),
	})

	s.tellAuthors(ctx, actorID, affected, dto.NotifStoryRefiled, func(story model.StoryAuthor) string {
		return fmt.Sprintf("“%s” is now filed under %s instead of %s.", story.Title, target.Name, row.Name)
	})

	return nil
}

func (s *service) ApproveCharacter(ctx context.Context, actorID, id uuid.UUID) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}

	if _, err := s.characterRepo.Approve(ctx, id); err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCharacterApprove,
		TargetType: audit.TargetCharacter,
		TargetID:   id.String(),
		Details:    "name=" + row.Name,
	})

	return nil
}

func (s *service) ApproveFanMade(ctx context.Context, actorID, id uuid.UUID) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}

	if _, err := s.characterRepo.MarkFanMade(ctx, id); err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCharacterFanMade,
		TargetType: audit.TargetCharacter,
		TargetID:   id.String(),
		Details:    "name=" + row.Name,
	})

	return nil
}

func (s *service) MakeOriginal(ctx context.Context, actorID, id uuid.UUID) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}

	owner, err := s.characterRepo.MakeOriginal(ctx, id)
	if err != nil {
		return err
	}
	if owner == nil {
		return ErrNoCreator
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCharacterOriginal,
		TargetType: audit.TargetCharacter,
		TargetID:   id.String(),
		Details:    "name=" + row.Name,
		SubjectID:  *owner,
	})

	return nil
}

func (s *service) RenameCharacter(ctx context.Context, actorID, id uuid.UUID, rawName string) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}

	name, err := s.categories.CheckName(ctx, rawName)
	if err != nil {
		return err
	}

	err = s.characterRepo.Rename(ctx, spec.CharacterRename{ID: id, Name: name})
	if errors.Is(err, daoerr.ErrConflict) {
		return category.ErrAlreadyExists
	}
	if err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCharacterRename,
		TargetType: audit.TargetCharacter,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("from=%s to=%s", row.Name, name),
	})

	return nil
}

func (s *service) MoveCharacter(ctx context.Context, actorID, id, categoryID uuid.UUID) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}
	if row.CategoryID != nil && *row.CategoryID == categoryID {
		return ErrBadTarget
	}

	target, err := s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return err
	}
	if target == nil || target.Kind != model.CategoryKindMedia || target.MergedInto != nil {
		return ErrBadTarget
	}

	_, err = s.characterRepo.Move(ctx, spec.CharacterMove{ID: id, CategoryID: categoryID})
	if errors.Is(err, daoerr.ErrConflict) {
		return category.ErrAlreadyExists
	}
	if err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCharacterMove,
		TargetType: audit.TargetCharacter,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("name=%s from=%s to=%s", row.Name, row.CategoryID, categoryID),
	})

	return nil
}

func (s *service) MergeCharacter(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return ErrForbidden
	}

	if sourceID == targetID {
		return ErrCannotMerge
	}

	rows, err := s.characterRepo.ListByIDs(ctx, []uuid.UUID{sourceID, targetID})
	if err != nil {
		return err
	}
	if len(rows) != 2 {
		return character.ErrNotFound
	}

	for _, row := range rows {
		if row.IsOriginal || row.MergedInto != nil {
			return ErrCannotMerge
		}
	}

	if err := s.repo.MergeCharacter(ctx, spec.CharacterMerge{SourceID: sourceID, TargetID: targetID}); err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCharacterMerge,
		TargetType: audit.TargetCharacter,
		TargetID:   sourceID.String(),
		Details:    "into=" + targetID.String(),
	})

	return nil
}

func (s *service) RejectCharacter(ctx context.Context, actorID, id uuid.UUID) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}
	if row.Status != model.ReviewStatusUnreviewed {
		return ErrAlreadyReviewed
	}

	affected, err := s.repo.RejectCharacter(ctx, id)
	if err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionCharacterReject,
		TargetType: audit.TargetCharacter,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("name=%s stories=%d", row.Name, len(affected)),
	})

	s.tellAuthors(ctx, actorID, affected, dto.NotifCharacterRemoved, func(story model.StoryAuthor) string {
		return fmt.Sprintf("%s is no longer listed on “%s”.", row.Name, story.Title)
	})

	return nil
}

func (s *service) ListStories(ctx context.Context, actorID uuid.UUID, query spec.WranglingStoryQuery) (*dto.WranglingStoryListResponse, error) {
	if _, err := s.movableFandom(ctx, actorID, query.CategoryID); err != nil {
		return nil, err
	}

	rows, total, err := s.fanficRepo.ListWranglingStories(ctx, query)
	if err != nil {
		return nil, err
	}

	stories := make([]dto.WranglingStoryResponse, 0, len(rows))
	for _, row := range rows {
		stories = append(stories, row.ToResponse())
	}

	return &dto.WranglingStoryListResponse{Stories: stories, Total: total, Limit: query.Limit, Offset: query.Offset}, nil
}

func (s *service) ListStoryCharacters(ctx context.Context, actorID uuid.UUID, selection spec.StorySelection, targetID uuid.UUID) (*dto.StoryCharacterListResponse, error) {
	if _, err := s.movableFandom(ctx, actorID, selection.CategoryID); err != nil {
		return nil, err
	}

	ids, err := s.chosenStories(ctx, selection)
	if err != nil {
		return nil, err
	}

	rows, err := s.fanficRepo.ListCharactersOfStories(ctx, spec.StoryCharacters{CategoryID: selection.CategoryID, FanficIDs: ids})
	if err != nil {
		return nil, err
	}

	used := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		used = append(used, row.ID)
	}

	likely, err := s.characterRepo.ListLikelyMatches(ctx, spec.LikelyMatches{CharacterIDs: used, CategoryID: targetID})
	if err != nil {
		return nil, err
	}

	characters := make([]dto.StoryCharacterResponse, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, row.ToResponse(likely[row.ID]))
	}

	return &dto.StoryCharacterListResponse{Stories: len(ids), Characters: characters}, nil
}

func (s *service) MoveStories(ctx context.Context, actorID uuid.UUID, selection spec.StorySelection, targetID uuid.UUID, choices []spec.CharacterChoice) (int, error) {
	source, err := s.movableFandom(ctx, actorID, selection.CategoryID)
	if err != nil {
		return 0, err
	}
	if targetID == source.ID {
		return 0, ErrBadTarget
	}

	target, err := s.categoryRepo.GetByID(ctx, targetID)
	if err != nil {
		return 0, err
	}
	if target == nil || target.Kind != model.CategoryKindMedia || target.MergedInto != nil {
		return 0, ErrBadTarget
	}

	ids, err := s.chosenStories(ctx, selection)
	if err != nil {
		return 0, err
	}

	used, err := s.fanficRepo.ListCharactersOfStories(ctx, spec.StoryCharacters{CategoryID: source.ID, FanficIDs: ids})
	if err != nil {
		return 0, err
	}

	characters, err := s.characterChoices(ctx, used, choices, target.ID)
	if err != nil {
		return 0, err
	}

	moved, err := s.repo.MoveStories(ctx, spec.StoryMove{ActorID: actorID, SourceID: source.ID, TargetID: target.ID, FanficIDs: ids, Characters: characters})
	if err != nil {
		return 0, err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionStoriesMove,
		TargetType: audit.TargetCategory,
		TargetID:   source.ID.String(),
		Details:    fmt.Sprintf("from=%s to=%s stories=%d characters=%d", source.Name, target.Name, len(moved), len(characters)),
	})

	s.tellAuthors(ctx, actorID, moved, dto.NotifStoryRefiled, func(story model.StoryAuthor) string {
		return fmt.Sprintf("“%s” is now filed under %s instead of %s.", story.Title, target.Name, source.Name)
	})

	return len(moved), nil
}

func (s *service) movableFandom(ctx context.Context, actorID, id uuid.UUID) (*model.Category, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	row, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil || row.MergedInto != nil {
		return nil, category.ErrNotFound
	}
	if row.Kind != model.CategoryKindMedia {
		return nil, ErrNotWranglable
	}

	return row, nil
}

func (s *service) chosenStories(ctx context.Context, selection spec.StorySelection) ([]uuid.UUID, error) {
	ids, err := s.fanficRepo.ListWranglingStoryIDs(ctx, selection)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrNoStories
	}

	return ids, nil
}

func (s *service) characterChoices(ctx context.Context, used []model.StoryCharacter, choices []spec.CharacterChoice, targetID uuid.UUID) ([]spec.CharacterChoice, error) {
	chosen := make(map[uuid.UUID]uuid.UUID, len(choices))
	for _, choice := range choices {
		chosen[choice.SourceID] = choice.TargetID
	}

	into := make([]uuid.UUID, 0, len(choices))
	for _, choice := range choices {
		if choice.TargetID != uuid.Nil {
			into = append(into, choice.TargetID)
		}
	}

	targets, err := s.characterRepo.ListByIDs(ctx, into)
	if err != nil {
		return nil, err
	}

	valid := make(map[uuid.UUID]bool, len(targets))
	for _, target := range targets {
		valid[target.ID] = target.CategoryID != nil && *target.CategoryID == targetID && target.MergedInto == nil && !target.IsOriginal
	}

	known := make(map[uuid.UUID]bool, len(used))
	out := make([]spec.CharacterChoice, 0, len(used))
	for _, character := range used {
		known[character.ID] = true

		target := chosen[character.ID]
		if target != uuid.Nil && !valid[target] {
			return nil, ErrBadCharacter
		}

		out = append(out, spec.CharacterChoice{SourceID: character.ID, TargetID: target})
	}

	for _, choice := range choices {
		if !known[choice.SourceID] {
			return nil, ErrBadCharacter
		}
	}

	return out, nil
}

func (s *service) tellAuthors(ctx context.Context, actorID uuid.UUID, stories []model.StoryAuthor, kind dto.NotificationType, message func(model.StoryAuthor) string) {
	if len(stories) == 0 {
		return
	}

	params := make([]dto.NotifyParams, 0, len(stories))
	for _, story := range stories {
		params = append(params, dto.NotifyParams{
			RecipientID:   story.AuthorID,
			ActorID:       actorID,
			Type:          kind,
			ReferenceID:   story.FanficID,
			ReferenceType: "fanfic",
			Message:       message(story),
		})
	}

	s.notifications.NotifyMany(context.WithoutCancel(ctx), params)
}

func (s *service) writeAudit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}
