package fanfic

import (
	"context"
	"fmt"
	"slices"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
)

func (s *service) fillInspirations(ctx context.Context, detail *dto.FanficDetailResponse, viewerID uuid.UUID) error {
	links, err := s.inspirationRepo.ListLinks(ctx, detail.ID)
	if err != nil {
		return fmt.Errorf("fanfic inspirations: %w", err)
	}

	inspiredBy := []dto.InspirationResponse{}
	for _, link := range links {
		visible := link.Author.ID == viewerID ||
			(link.Status != model.FanficStatusDraft && link.Visibility != VisibilityUnlisted &&
				(link.Visibility == DefaultVisibility || viewerID != uuid.Nil))
		if !visible {
			continue
		}

		inspiredBy = append(inspiredBy, s.inspirationResponse(ctx, link, viewerID))
	}

	detail.InspiredBy = inspiredBy

	return nil
}

func (s *service) inspirationResponse(ctx context.Context, link model.InspirationLink, viewerID uuid.UUID) dto.InspirationResponse {
	response := link.ToResponse()
	if link.Anonymous && s.seesAnonymousWriter(ctx, link.Author.ID, viewerID) {
		response.Author = link.AuthorResponse()
	}

	return response
}

func (s *service) ListInspired(ctx context.Context, id uuid.UUID, reader spec.Reader, page bounds.Page) (*dto.InspirationListResponse, error) {
	if _, err := s.loadReadable(ctx, id, reader.ID); err != nil {
		return nil, err
	}

	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	listing := spec.InspiredStoryPage{FanficID: id, Reader: reader, ExcludeUserIDs: blockedIDs, Limit: page.Limit(), Offset: page.Offset()}

	links, err := s.inspirationRepo.ListInspired(ctx, listing)
	if err != nil {
		return nil, err
	}

	total, hidden, err := s.inspirationRepo.CountInspired(ctx, listing)
	if err != nil {
		return nil, err
	}

	stories := make([]dto.InspirationResponse, 0, len(links))
	for _, link := range links {
		stories = append(stories, s.inspirationResponse(ctx, link, reader.ID))
	}

	return &dto.InspirationListResponse{Stories: stories, Total: total, HiddenCount: hidden, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) checkInspirations(ctx context.Context, storyID, authorID uuid.UUID, raw []uuid.UUID) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(raw))
	for _, id := range raw {
		if id != storyID && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	if len(ids) > maxInspirations {
		return nil, ErrTooManyInspirations
	}

	for _, id := range ids {
		row, err := s.fanficRepo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}

		if row == nil || row.Status == model.FanficStatusDraft {
			return nil, ErrUnknownInspiration
		}

		readable, err := s.readable(ctx, row.Author.ID, row.Status, row.Visibility, authorID)
		if err != nil {
			return nil, err
		}
		if !readable {
			return nil, ErrUnknownInspiration
		}
	}

	return ids, nil
}

func (s *service) notifyInspired(ctx context.Context, story subscription.StoryRef, inspiredByIDs []uuid.UUID) {
	if len(inspiredByIDs) == 0 {
		return
	}

	author, err := s.userRepo.GetByID(ctx, story.AuthorID)
	if err != nil || author == nil {
		logger.Ctx(ctx).Warn().Err(err).Str("fanfic_id", story.ID.String()).Msg("inspiring authors were not told, the author could not be loaded")

		return
	}

	possessive := author.Possessive()
	if story.Anonymous {
		possessive = "their"
	}

	params := make([]dto.NotifyParams, 0, len(inspiredByIDs))
	for _, id := range inspiredByIDs {
		inspiring, err := s.fanficRepo.GetByID(ctx, id)
		if err != nil || inspiring == nil {
			continue
		}

		params = append(params, dto.NotifyParams{
			RecipientID:   inspiring.Author.ID,
			Type:          dto.NotifStoryInspired,
			ReferenceID:   story.ID,
			ReferenceType: "fanfic",
			ActorID:       story.AuthorID,
			HideActor:     story.Anonymous,
			Message:       inspiring.Title,
			EmailActor:    author.DisplayLabel(),
			EmailAction:   fmt.Sprintf("says %q inspired %s story", inspiring.Title, possessive),
			EmailTitle:    story.Title,
			EmailLink:     "/stories/" + story.ID.String(),
		})
	}

	s.notification.NotifyMany(ctx, params)
}
