package series

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
)

type (
	Service interface {
		Create(ctx context.Context, userID uuid.UUID, req dto.SeriesRequest) (uuid.UUID, error)
		Update(ctx context.Context, id, userID uuid.UUID, req dto.SeriesRequest) error
		Delete(ctx context.Context, id, userID uuid.UUID) error
		Get(ctx context.Context, id uuid.UUID, reader spec.Reader) (*dto.SeriesResponse, error)
		ListByUser(ctx context.Context, userID uuid.UUID, reader spec.Reader, search string, page bounds.Page) (*dto.SeriesListResponse, error)
		AddStory(ctx context.Context, id, userID, fanficID uuid.UUID) error
		RemoveStory(ctx context.Context, id, userID, fanficID uuid.UUID) error
		Reorder(ctx context.Context, id, userID uuid.UUID, fanficIDs []uuid.UUID) error
		UploadCover(ctx context.Context, id, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		RemoveCover(ctx context.Context, id, userID uuid.UUID) error
	}

	service struct {
		repo          repository.SeriesRepository
		fanficRepo    repository.FanficRepository
		fanficSvc     fanfic.Service
		subscriptions subscription.Service
		blockSvc      block.Service
		uploadSvc     upload.Service
		settingsSvc   settings.Service
	}
)

const (
	maxTitleRunes   = 200
	maxSummaryRunes = 2000
	maxStories      = 200
	coverSubDir     = "series"
)

func NewService(
	repo repository.SeriesRepository,
	fanficRepo repository.FanficRepository,
	fanficSvc fanfic.Service,
	subscriptions subscription.Service,
	blockSvc block.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
) Service {
	return &service{
		repo:          repo,
		fanficRepo:    fanficRepo,
		fanficSvc:     fanficSvc,
		subscriptions: subscriptions,
		blockSvc:      blockSvc,
		uploadSvc:     uploadSvc,
		settingsSvc:   settingsSvc,
	}
}

func cleanRequest(req dto.SeriesRequest) (spec.SeriesUpdate, error) {
	summary, fits := richtext.Simple.Clean(req.Summary, richtext.MaxBytes)
	title := strings.TrimSpace(req.Title)

	if title == "" {
		return spec.SeriesUpdate{}, ErrEmptyTitle
	}

	if utf8.RuneCountInString(title) > maxTitleRunes {
		return spec.SeriesUpdate{}, ErrTitleTooLong
	}

	if !fits || richtext.TextLength(summary) > maxSummaryRunes {
		return spec.SeriesUpdate{}, ErrSummaryTooLong
	}

	return spec.SeriesUpdate{Title: title, Summary: summary, CoverCaption: strings.TrimSpace(req.CoverCaption), IsComplete: req.IsComplete}, nil
}

func (s *service) owned(ctx context.Context, id, userID uuid.UUID) (*model.Series, error) {
	found, err := s.repo.Get(ctx, id)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	if found.Author.ID != userID {
		return nil, ErrNotOwner
	}

	return found, nil
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, req dto.SeriesRequest) (uuid.UUID, error) {
	cleaned, err := cleanRequest(req)
	if err != nil {
		return uuid.Nil, err
	}

	return s.repo.Create(ctx, spec.NewSeries{
		UserID:       userID,
		Title:        cleaned.Title,
		Summary:      cleaned.Summary,
		CoverCaption: cleaned.CoverCaption,
		IsComplete:   cleaned.IsComplete,
	})
}

func (s *service) Update(ctx context.Context, id, userID uuid.UUID, req dto.SeriesRequest) error {
	update, err := cleanRequest(req)
	if err != nil {
		return err
	}

	if _, err := s.owned(ctx, id, userID); err != nil {
		return err
	}

	update.ID = id

	return s.repo.Update(ctx, update)
}

func (s *service) Delete(ctx context.Context, id, userID uuid.UUID) error {
	found, err := s.owned(ctx, id, userID)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	if found.Cover.URL != "" {
		s.uploadSvc.Delete(found.Cover.URL)
	}

	return nil
}

func (s *service) UploadCover(ctx context.Context, id, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	found, err := s.owned(ctx, id, userID)
	if err != nil {
		return "", err
	}

	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, coverSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.repo.UpdateCover(ctx, spec.SeriesCoverUpdate{ID: id, ImageURL: urlPath}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	if found.Cover.URL != "" {
		s.uploadSvc.Delete(found.Cover.URL)
	}

	return urlPath, nil
}

func (s *service) RemoveCover(ctx context.Context, id, userID uuid.UUID) error {
	found, err := s.owned(ctx, id, userID)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateCover(ctx, spec.SeriesCoverUpdate{ID: id}); err != nil {
		return err
	}

	if found.Cover.URL != "" {
		s.uploadSvc.Delete(found.Cover.URL)
	}

	return nil
}

func (s *service) Get(ctx context.Context, id uuid.UUID, reader spec.Reader) (*dto.SeriesResponse, error) {
	found, err := s.repo.Get(ctx, id)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	parts := found.FanficIDs
	if found.Author.ID != reader.ID {
		parts = slices.DeleteFunc(slices.Clone(parts), func(id uuid.UUID) bool { return slices.Contains(found.UnlistedIDs, id) })
	}

	stories, err := s.fanficSvc.ListFanficsByIDs(ctx, reader, parts)
	if err != nil {
		return nil, err
	}

	hidden, err := s.fanficSvc.CountHiddenByIDs(ctx, reader, parts)
	if err != nil {
		return nil, err
	}

	if len(stories) == 0 && hidden == 0 && found.Author.ID != reader.ID {
		return nil, ErrNotFound
	}

	response := toResponse(*found)
	response.StoryCount = len(stories)
	response.HiddenCount = hidden
	response.Stories = stories

	return &response, nil
}

func (s *service) ListByUser(ctx context.Context, userID uuid.UUID, reader spec.Reader, search string, page bounds.Page) (*dto.SeriesListResponse, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, err
	}

	rows, total, err := s.repo.ListByUser(ctx, spec.SeriesListing{
		UserID:         userID,
		Reader:         reader,
		ExcludeUserIDs: blockedIDs,
		Search:         search,
		Limit:          page.Limit(),
		Offset:         page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	result := &dto.SeriesListResponse{Series: make([]dto.SeriesResponse, 0, len(rows)), Total: total, Limit: page.Limit(), Offset: page.Offset()}
	for _, row := range rows {
		result.Series = append(result.Series, toResponse(row))
	}

	return result, nil
}

func (s *service) AddStory(ctx context.Context, id, userID, fanficID uuid.UUID) error {
	found, err := s.owned(ctx, id, userID)
	if err != nil {
		return err
	}

	story, err := s.fanficRepo.GetByID(ctx, fanficID)
	if err != nil {
		return fmt.Errorf("load story: %w", err)
	}

	if story == nil {
		return ErrStoryMissing
	}

	if story.Author.ID != userID {
		return ErrNotStoryAuthor
	}

	if story.Anonymous {
		return ErrAnonymousStory
	}

	if len(found.FanficIDs) >= maxStories {
		return ErrSeriesFull
	}

	added, err := s.repo.AddFanfic(ctx, spec.SeriesFanficRef{SeriesID: id, FanficID: fanficID})
	if err != nil {
		return err
	}

	if added && story.Status != model.FanficStatusDraft && story.Visibility != fanfic.VisibilityUnlisted {
		s.subscriptions.SeriesGrew(ctx, id, found.Title, subscription.StoryRef{ID: story.ID, AuthorID: story.Author.ID, Title: story.Title, Language: story.Language})
	}

	return nil
}

func (s *service) RemoveStory(ctx context.Context, id, userID, fanficID uuid.UUID) error {
	if _, err := s.owned(ctx, id, userID); err != nil {
		return err
	}

	removed, err := s.repo.RemoveFanfic(ctx, spec.SeriesFanficRef{SeriesID: id, FanficID: fanficID})
	if err != nil {
		return err
	}

	if !removed {
		return ErrStoryMissing
	}

	return nil
}

func (s *service) Reorder(ctx context.Context, id, userID uuid.UUID, fanficIDs []uuid.UUID) error {
	found, err := s.owned(ctx, id, userID)
	if err != nil {
		return err
	}

	if !sameStories(found.FanficIDs, fanficIDs) {
		return ErrOrderMismatch
	}

	return s.repo.Reorder(ctx, spec.SeriesOrder{SeriesID: id, FanficIDs: fanficIDs})
}

func sameStories(current, proposed []uuid.UUID) bool {
	if len(current) != len(proposed) {
		return false
	}

	remaining := make(map[uuid.UUID]bool, len(current))
	for _, id := range current {
		remaining[id] = true
	}

	for _, id := range proposed {
		if !remaining[id] {
			return false
		}

		delete(remaining, id)
	}

	return true
}

func toResponse(row model.Series) dto.SeriesResponse {
	return dto.SeriesResponse{
		ID: row.ID,
		Author: dto.UserResponse{
			ID:          row.Author.ID,
			Username:    row.Author.Username,
			DisplayName: row.Author.DisplayName,
		},
		Title:         row.Title,
		Summary:       row.Summary,
		CoverImageURL: row.Cover.URL,
		CoverCaption:  row.CoverCaption,
		IsComplete:    row.IsComplete,
		StoryCount:    row.StoryCount,
		HiddenCount:   row.HiddenCount,
		CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
