package bookmark

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"

	"github.com/google/uuid"
)

type (
	Service interface {
		Save(ctx context.Context, userID, fanficID uuid.UUID, req dto.BookmarkRequest) error
		Remove(ctx context.Context, userID, fanficID uuid.UUID) error
		List(ctx context.Context, ownerID uuid.UUID, reader spec.Reader, search string, page bounds.Page) (*dto.BookmarkListResponse, error)
	}

	service struct {
		repo       repository.BookmarkRepository
		fanficRepo repository.FanficRepository
		blockSvc   block.Service
		fanficSvc  fanfic.Service
		filter     *contentfilter.Manager
	}
)

const (
	maxNoteRunes = 5000
)

func NewService(
	repo repository.BookmarkRepository,
	fanficRepo repository.FanficRepository,
	blockSvc block.Service,
	fanficSvc fanfic.Service,
	filter *contentfilter.Manager,
) Service {
	return &service{
		repo:       repo,
		fanficRepo: fanficRepo,
		blockSvc:   blockSvc,
		fanficSvc:  fanficSvc,
		filter:     filter,
	}
}

func (s *service) Save(ctx context.Context, userID, fanficID uuid.UUID, req dto.BookmarkRequest) error {
	notes, ok := richtext.Simple.Clean(req.Notes, richtext.MaxBytes)
	if !ok || richtext.TextLength(notes) > maxNoteRunes {
		return ErrNotesTooLong
	}

	story, err := s.fanficRepo.GetByID(ctx, fanficID)
	if err != nil {
		return fmt.Errorf("load story: %w", err)
	}

	if story == nil || (story.Status == model.FanficStatusDraft && story.Author.ID != userID) {
		return ErrStoryMissing
	}

	blocked, err := s.blockSvc.IsBlockedEither(ctx, userID, story.Author.ID)
	if err != nil {
		return fmt.Errorf("block check: %w", err)
	}

	if blocked {
		return block.ErrUserBlocked
	}

	if err := s.filter.Check(ctx, notes, richtext.PlainText(notes)); err != nil {
		return err
	}

	private := req.IsPrivate && !req.IsRec

	return s.repo.Upsert(ctx, spec.BookmarkUpsert{
		UserID:    userID,
		FanficID:  fanficID,
		Notes:     notes,
		IsPrivate: private,
		IsRec:     req.IsRec,
	})
}

func (s *service) Remove(ctx context.Context, userID, fanficID uuid.UUID) error {
	removed, err := s.repo.Delete(ctx, spec.FanficUserRef{UserID: userID, FanficID: fanficID})
	if err != nil {
		return err
	}

	if !removed {
		return ErrNotFound
	}

	return nil
}

func (s *service) List(ctx context.Context, ownerID uuid.UUID, reader spec.Reader, search string, page bounds.Page) (*dto.BookmarkListResponse, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, err
	}

	anyLanguage := spec.Reader{ID: reader.ID, HidesMature: reader.HidesMature}

	rows, total, hidden, err := s.repo.ListByUser(ctx, spec.BookmarkPage{
		UserID:         ownerID,
		Reader:         anyLanguage,
		ExcludeUserIDs: blockedIDs,
		IncludePrivate: ownerID == reader.ID,
		Search:         search,
		Limit:          page.Limit(),
		Offset:         page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.FanficID)
	}

	stories, err := s.fanficSvc.ListFanficsByIDs(ctx, anyLanguage, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]dto.FanficResponse, len(stories))
	for _, story := range stories {
		byID[story.ID] = story
	}

	items := make([]dto.BookmarkItemResponse, 0, len(rows))
	for _, row := range rows {
		story, ok := byID[row.FanficID]
		if !ok {
			continue
		}

		items = append(items, dto.BookmarkItemResponse{Fanfic: story, Bookmark: row.ToResponse()})
	}

	return &dto.BookmarkListResponse{
		Bookmarks:   items,
		Total:       total,
		HiddenCount: hidden,
		Limit:       page.Limit(),
		Offset:      page.Offset(),
	}, nil
}
