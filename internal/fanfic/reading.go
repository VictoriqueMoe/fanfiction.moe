package fanfic

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

func (s *service) ListReading(ctx context.Context, reader spec.Reader) (*dto.ReadingListResponse, error) {
	progress, err := s.fanficRepo.ListReadingProgress(ctx, spec.ReadingProgressList{UserID: reader.ID, Limit: readingListLimit})
	if err != nil {
		return nil, err
	}

	result := &dto.ReadingListResponse{Items: []dto.ReadingItemResponse{}}
	if len(progress) == 0 {
		return result, nil
	}

	ids := make([]uuid.UUID, len(progress))
	for i, row := range progress {
		ids[i] = row.FanficID
	}

	fanfics, err := s.ListFanficsByIDs(ctx, reader, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]dto.FanficResponse, len(fanfics))
	for _, fanfic := range fanfics {
		byID[fanfic.ID] = fanfic
	}

	for _, row := range progress {
		fanfic, ok := byID[row.FanficID]
		if !ok {
			continue
		}

		result.Items = append(result.Items, dto.ReadingItemResponse{Fanfic: fanfic, ChapterNumber: row.ChapterNumber, ReadThrough: row.ReadThrough, UpdatedAt: row.UpdatedAt})
	}

	return result, nil
}

func (s *service) ListReadingShelf(ctx context.Context, reader spec.Reader, finished bool, search string, page bounds.Page) (*dto.FanficListResponse, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	shelf, total, hidden, err := s.fanficRepo.ListReadingShelf(ctx, spec.ReadingShelfPage{
		Reader:         reader,
		ExcludeUserIDs: blockedIDs,
		Finished:       finished,
		Search:         search,
		Limit:          page.Limit(),
		Offset:         page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(shelf))
	for _, entry := range shelf {
		ids = append(ids, entry.FanficID)
	}

	fanfics, err := s.ListFanficsByIDs(ctx, reader, ids)
	if err != nil {
		return nil, err
	}

	return &dto.FanficListResponse{Fanfics: fanfics, Total: total, HiddenCount: hidden, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) readableChapterNumber(ctx context.Context, fanficID uuid.UUID, chapterNumber int, viewerID uuid.UUID) error {
	if chapterNumber < 1 {
		return ErrInvalidChapterPage
	}

	found, err := s.fanficRepo.GetChapter(ctx, spec.FanficChapterLookup{FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return err
	}
	if found == nil {
		return ErrNotFound
	}

	readable, err := s.readable(ctx, found.AuthorID, found.Status, found.Visibility, viewerID)
	if err != nil {
		return err
	}
	if !readable {
		return ErrNotFound
	}
	if found.Chapter == nil {
		return ErrChapterNotFound
	}

	return nil
}

func (s *service) RecordReading(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error) {
	if err := s.readableChapterNumber(ctx, fanficID, chapterNumber, userID); err != nil {
		return nil, err
	}

	saved, err := s.fanficRepo.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: userID, FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}

	state := saved.ToResponse()

	return &state, nil
}

func (s *service) MarkRead(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error) {
	if err := s.readableChapterNumber(ctx, fanficID, chapterNumber, userID); err != nil {
		return nil, err
	}

	saved, err := s.fanficRepo.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: userID, FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}

	state := saved.ToResponse()

	return &state, nil
}

func (s *service) MarkUnread(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error) {
	if err := s.readableChapterNumber(ctx, fanficID, chapterNumber, userID); err != nil {
		return nil, err
	}

	saved, err := s.fanficRepo.MarkUnreadFrom(ctx, spec.FanficReadingProgress{UserID: userID, FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}

	state := dto.ReadingStateResponse{}
	if saved != nil {
		state = saved.ToResponse()
	}

	return &state, nil
}

func (s *service) ForgetReading(ctx context.Context, fanficID, userID uuid.UUID) error {
	return s.fanficRepo.DeleteReadingProgress(ctx, spec.FanficUserRef{UserID: userID, FanficID: fanficID})
}
