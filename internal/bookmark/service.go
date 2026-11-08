package bookmark

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

type (
	Service interface {
		Save(ctx context.Context, userID, fanficID uuid.UUID, req dto.BookmarkRequest) error
		Remove(ctx context.Context, userID, fanficID uuid.UUID) error
		List(ctx context.Context, ownerID, viewerID uuid.UUID, search string, page bounds.Page) (*dto.BookmarkListResponse, error)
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
	draftStatus  = "draft"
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
	notes := strings.TrimSpace(req.Notes)
	if utf8.RuneCountInString(notes) > maxNoteRunes {
		return ErrNotesTooLong
	}

	story, err := s.fanficRepo.GetByID(ctx, fanficID)
	if err != nil {
		return fmt.Errorf("load story: %w", err)
	}

	if story == nil || (story.Status == draftStatus && story.Author.ID != userID) {
		return ErrStoryMissing
	}

	blocked, err := s.blockSvc.IsBlockedEither(ctx, userID, story.Author.ID)
	if err != nil {
		return fmt.Errorf("block check: %w", err)
	}

	if blocked {
		return block.ErrUserBlocked
	}

	if err := s.filter.Check(ctx, notes); err != nil {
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

func (s *service) List(ctx context.Context, ownerID, viewerID uuid.UUID, search string, page bounds.Page) (*dto.BookmarkListResponse, error) {
	rows, total, err := s.repo.ListByUser(ctx, spec.BookmarkPage{
		UserID:         ownerID,
		ViewerID:       viewerID,
		IncludePrivate: ownerID == viewerID,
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

	stories, err := s.fanficSvc.ListFanficsByIDs(ctx, viewerID, ids)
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

		items = append(items, dto.BookmarkItemResponse{Fanfic: story, Bookmark: toResponse(row)})
	}

	return &dto.BookmarkListResponse{
		Bookmarks: items,
		Total:     total,
		Limit:     page.Limit(),
		Offset:    page.Offset(),
	}, nil
}

func toResponse(row model.Bookmark) dto.BookmarkResponse {
	return dto.BookmarkResponse{
		Notes:     row.Notes,
		IsPrivate: row.IsPrivate,
		IsRec:     row.IsRec,
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
