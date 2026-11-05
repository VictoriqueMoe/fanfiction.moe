package category

import (
	"context"
	"errors"
	"fmt"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

func (s *service) ListWranglingCategories(ctx context.Context, actorID uuid.UUID, page bounds.Page) (*dto.WranglingCategoryListResponse, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	rows, total, err := s.repo.ListUnreviewed(ctx, spec.WranglingPage{Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	similar, err := s.repo.SimilarCategories(ctx, ids)
	if err != nil {
		return nil, err
	}

	categories := make([]dto.WranglingCategoryResponse, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, row.ToResponse(similar[row.ID]))
	}

	return &dto.WranglingCategoryListResponse{Categories: categories, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) ListWranglingCharacters(ctx context.Context, actorID uuid.UUID, page bounds.Page) (*dto.WranglingCharacterListResponse, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	rows, total, err := s.repo.ListUnreviewedCharacters(ctx, spec.WranglingPage{Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	similar, err := s.repo.SimilarCharacters(ctx, ids)
	if err != nil {
		return nil, err
	}

	characters := make([]dto.WranglingCharacterResponse, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, row.ToResponse(similar[row.ID]))
	}

	return &dto.WranglingCharacterListResponse{Characters: characters, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) wranglableCategory(ctx context.Context, actorID, id uuid.UUID) (*model.CategoryRow, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrNotFound
	}
	if row.Kind != model.CategoryKindMedia {
		return nil, ErrNotWranglable
	}
	if row.MergedInto != nil {
		return nil, ErrNotFound
	}

	return row, nil
}

func (s *service) wranglableCharacter(ctx context.Context, actorID, id uuid.UUID) (*model.CharacterRow, error) {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return nil, ErrForbidden
	}

	row, err := s.repo.GetCharacter(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrCharacterNotFound
	}
	if row.IsOriginal {
		return nil, ErrNotWranglable
	}
	if row.MergedInto != nil {
		return nil, ErrCharacterNotFound
	}

	return row, nil
}

func (s *service) ApproveCategory(ctx context.Context, actorID, id uuid.UUID) error {
	row, err := s.wranglableCategory(ctx, actorID, id)
	if err != nil {
		return err
	}

	if _, err := s.repo.Approve(ctx, id); err != nil {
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

	name, err := s.checkName(ctx, rawName)
	if err != nil {
		return err
	}

	err = s.repo.Rename(ctx, spec.CategoryRename{ID: id, Name: name})
	if errors.Is(err, daoerr.ErrConflict) {
		return ErrAlreadyExists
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

	known, err := s.repo.GetMediaType(ctx, mediaType)
	if err != nil {
		return err
	}
	if known == nil {
		return ErrUnknownMediaType
	}

	_, err = s.repo.SetMediaType(ctx, spec.CategoryMediaTypeChange{ID: id, MediaType: mediaType})
	if errors.Is(err, daoerr.ErrConflict) {
		return ErrAlreadyExists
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

	target, err := s.repo.GetByID(ctx, moveToID)
	if err != nil {
		return err
	}
	if target == nil || target.Kind != model.CategoryKindMedia || target.MergedInto != nil {
		return ErrBadTarget
	}

	affected, err := s.repo.Reject(ctx, spec.CategoryReject{SourceID: id, TargetID: moveToID})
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

	s.tellAuthors(ctx, actorID, affected, dto.NotifStoryRefiled, func(story model.StoryAuthorRow) string {
		return fmt.Sprintf("“%s” is now filed under %s instead of %s.", story.Title, target.Name, row.Name)
	})

	return nil
}

func (s *service) ApproveCharacter(ctx context.Context, actorID, id uuid.UUID) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}

	if _, err := s.repo.ApproveCharacter(ctx, id); err != nil {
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

func (s *service) RenameCharacter(ctx context.Context, actorID, id uuid.UUID, rawName string) error {
	row, err := s.wranglableCharacter(ctx, actorID, id)
	if err != nil {
		return err
	}

	name, err := s.checkName(ctx, rawName)
	if err != nil {
		return err
	}

	err = s.repo.RenameCharacter(ctx, spec.CharacterRename{ID: id, Name: name})
	if errors.Is(err, daoerr.ErrConflict) {
		return ErrAlreadyExists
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
	if row.CategoryID == categoryID {
		return ErrBadTarget
	}

	target, err := s.repo.GetByID(ctx, categoryID)
	if err != nil {
		return err
	}
	if target == nil || target.Kind != model.CategoryKindMedia || target.MergedInto != nil {
		return ErrBadTarget
	}

	_, err = s.repo.MoveCharacter(ctx, spec.CharacterMove{ID: id, CategoryID: categoryID})
	if errors.Is(err, daoerr.ErrConflict) {
		return ErrAlreadyExists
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

	s.tellAuthors(ctx, actorID, affected, dto.NotifCharacterRemoved, func(story model.StoryAuthorRow) string {
		return fmt.Sprintf("%s is no longer listed on “%s”.", row.Name, story.Title)
	})

	return nil
}

func (s *service) tellAuthors(ctx context.Context, actorID uuid.UUID, stories []model.StoryAuthorRow, kind dto.NotificationType, message func(model.StoryAuthorRow) string) {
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
