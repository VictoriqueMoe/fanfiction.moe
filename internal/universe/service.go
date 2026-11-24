package universe

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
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
		Create(ctx context.Context, ownerID uuid.UUID, req dto.CreateUniverseRequest) (*dto.CategoryResponse, error)
		List(ctx context.Context, ownerID *uuid.UUID, reader spec.Reader, search string, page bounds.Page) (*dto.UniverseListResponse, error)
		ListMine(ctx context.Context, ownerID uuid.UUID) ([]dto.FanficCategory, error)
		UpdateDetails(ctx context.Context, categoryID, userID uuid.UUID, req dto.UniverseUpdateRequest) error
		UploadCover(ctx context.Context, categoryID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		RemoveCover(ctx context.Context, categoryID, userID uuid.UUID) error
		Delete(ctx context.Context, categoryID, userID uuid.UUID) error

		ListLore(ctx context.Context, categoryID uuid.UUID) (*dto.LorePageListResponse, error)
		GetLorePage(ctx context.Context, pageID uuid.UUID) (*dto.LorePageResponse, error)
		CreateLorePage(ctx context.Context, categoryID, userID uuid.UUID, req dto.LorePageRequest) (uuid.UUID, error)
		UpdateLorePage(ctx context.Context, pageID, userID uuid.UUID, req dto.LorePageRequest) error
		DeleteLorePage(ctx context.Context, pageID, userID uuid.UUID) error
		ReorderLore(ctx context.Context, categoryID, userID uuid.UUID, pageIDs []uuid.UUID) error

		ListComments(ctx context.Context, target spec.CommentTarget, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListCommentLikers(ctx context.Context, target spec.CommentTarget, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		CreateComment(ctx context.Context, target spec.CommentTarget, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
	}

	service struct {
		repo          repository.LorePageRepository
		categoryRepo  repository.CategoryRepository
		universeRepo  repository.UniverseRepository
		auditRepo     repository.AuditLogRepository
		categories    category.Service
		commentSvc    comment.Service
		subscriptions subscription.Service
		uploadSvc     upload.Service
		blockSvc      block.Service
		settingsSvc   settings.Service
	}
)

const (
	maxTaglineRunes  = 200
	maxOverviewRunes = 5000
	maxTitleRunes    = 200
	maxLorePages     = 200
	coverSubDir      = "universes"
)

func NewService(
	repo repository.LorePageRepository,
	categoryRepo repository.CategoryRepository,
	universeRepo repository.UniverseRepository,
	auditRepo repository.AuditLogRepository,
	categories category.Service,
	commentSvc comment.Service,
	subscriptions subscription.Service,
	uploadSvc upload.Service,
	blockSvc block.Service,
	settingsSvc settings.Service,
) Service {
	return &service{
		repo:          repo,
		categoryRepo:  categoryRepo,
		universeRepo:  universeRepo,
		auditRepo:     auditRepo,
		categories:    categories,
		commentSvc:    commentSvc,
		subscriptions: subscriptions,
		uploadSvc:     uploadSvc,
		blockSvc:      blockSvc,
		settingsSvc:   settingsSvc,
	}
}

func (s *service) Delete(ctx context.Context, categoryID, userID uuid.UUID) error {
	row, err := s.ownedUniverse(ctx, categoryID, userID)
	if err != nil {
		return err
	}

	removed, err := s.universeRepo.DeleteUniverse(ctx, spec.UniverseDelete{CategoryID: categoryID, UniverseID: row.Universe.ID, OwnerID: userID})
	if err != nil {
		return fmt.Errorf("delete universe: %w", err)
	}

	if err := s.auditRepo.Create(ctx, audit.NewEntry{
		ActorID:    userID,
		Action:     audit.ActionUniverseDelete,
		TargetType: audit.TargetCategory,
		TargetID:   categoryID.String(),
		SubjectID:  userID,
	}); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(audit.ActionUniverseDelete)).Msg("failed to write audit log")
	}

	if row.Universe.Cover.URL != "" {
		removed = append(removed, row.Universe.Cover.URL)
	}

	s.uploadSvc.Delete(removed...)

	return nil
}

func (s *service) UploadCover(ctx context.Context, categoryID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	row, err := s.ownedUniverse(ctx, categoryID, userID)
	if err != nil {
		return "", err
	}

	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, coverSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.categoryRepo.UpdateUniverseCover(ctx, spec.UniverseCoverUpdate{CategoryID: categoryID, ImageURL: urlPath}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	if row.Universe.Cover.URL != "" {
		s.uploadSvc.Delete(row.Universe.Cover.URL)
	}

	return urlPath, nil
}

func (s *service) RemoveCover(ctx context.Context, categoryID, userID uuid.UUID) error {
	row, err := s.ownedUniverse(ctx, categoryID, userID)
	if err != nil {
		return err
	}

	if err := s.categoryRepo.UpdateUniverseCover(ctx, spec.UniverseCoverUpdate{CategoryID: categoryID}); err != nil {
		return err
	}

	if row.Universe.Cover.URL != "" {
		s.uploadSvc.Delete(row.Universe.Cover.URL)
	}

	return nil
}

func (s *service) universe(ctx context.Context, categoryID uuid.UUID) (*model.Category, error) {
	row, err := s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	if row == nil || row.Kind != model.CategoryKindUniverse || row.Universe == nil || row.Universe.Deleted {
		return nil, ErrNotFound
	}

	return row, nil
}

func (s *service) ownedUniverse(ctx context.Context, categoryID, userID uuid.UUID) (*model.Category, error) {
	row, err := s.universe(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	if row.Universe.Owner.ID != userID {
		return nil, ErrNotOwner
	}

	return row, nil
}

func (s *service) checkDetails(ctx context.Context, name, tagline, overview, caption string) (spec.UniverseDetails, error) {
	checkedName, err := s.categories.CheckName(ctx, name)
	if err != nil {
		return spec.UniverseDetails{}, err
	}

	cleanOverview, fits := richtext.Simple.Clean(overview, richtext.MaxBytes)
	details := spec.UniverseDetails{
		Name:         checkedName,
		Tagline:      strings.TrimSpace(tagline),
		Overview:     cleanOverview,
		CoverCaption: strings.TrimSpace(caption),
	}

	if utf8.RuneCountInString(details.Tagline) > maxTaglineRunes {
		return spec.UniverseDetails{}, ErrTaglineTooLong
	}

	if !fits || richtext.TextLength(details.Overview) > maxOverviewRunes {
		return spec.UniverseDetails{}, ErrOverviewTooLong
	}

	return details, nil
}

func (s *service) Create(ctx context.Context, ownerID uuid.UUID, req dto.CreateUniverseRequest) (*dto.CategoryResponse, error) {
	details, err := s.checkDetails(ctx, req.Name, "", req.Overview, req.CoverCaption)
	if err != nil {
		return nil, err
	}

	id, err := s.categoryRepo.CreateUniverse(ctx, spec.NewUniverse{
		OwnerID:      ownerID,
		Name:         details.Name,
		Overview:     details.Overview,
		CoverCaption: details.CoverCaption,
	})
	if err != nil {
		return nil, err
	}

	return s.categories.Get(ctx, id, ownerID)
}

func (s *service) ListMine(ctx context.Context, ownerID uuid.UUID) ([]dto.FanficCategory, error) {
	rows, err := s.categoryRepo.ListUniversesByOwner(ctx, spec.UniversesOfOwner{OwnerID: ownerID})
	if err != nil {
		return nil, err
	}

	universes := make([]dto.FanficCategory, 0, len(rows))
	for _, row := range rows {
		universes = append(universes, dto.FanficCategory{ID: row.ID, Name: row.Name, Kind: row.Kind})
	}

	return universes, nil
}

func (s *service) List(ctx context.Context, ownerID *uuid.UUID, reader spec.Reader, search string, page bounds.Page) (*dto.UniverseListResponse, error) {
	blocked, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, err
	}

	rows, total, err := s.categoryRepo.ListUniverses(ctx, spec.UniversePage{
		OwnerID:        ownerID,
		Reader:         reader,
		ExcludeUserIDs: blocked,
		Search:         search,
		Limit:          page.Limit(),
		Offset:         page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	universes := make([]dto.UniverseSummaryResponse, 0, len(rows))
	for _, row := range rows {
		universes = append(universes, dto.UniverseSummaryResponse{
			ID:             row.ID,
			Name:           row.Name,
			Tagline:        row.Tagline,
			CoverImageURL:  row.Cover.URL,
			Owner:          dto.UserResponse{ID: row.Owner.ID, Username: row.Owner.Username, DisplayName: row.Owner.DisplayName},
			StoryCount:     row.StoryCount,
			HiddenCount:    row.HiddenCount,
			CharacterCount: row.CharacterCount,
		})
	}

	return &dto.UniverseListResponse{Universes: universes, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) UpdateDetails(ctx context.Context, categoryID, userID uuid.UUID, req dto.UniverseUpdateRequest) error {
	details, err := s.checkDetails(ctx, req.Name, req.Tagline, req.Overview, req.CoverCaption)
	if errors.Is(err, category.ErrEmptyName) {
		return ErrEmptyName
	}
	if err != nil {
		return err
	}

	if _, err := s.ownedUniverse(ctx, categoryID, userID); err != nil {
		return err
	}

	details.CategoryID = categoryID
	details.IsOpen = req.IsOpen

	return s.categoryRepo.SaveUniverseDetails(ctx, details)
}

func toLoreSummary(row model.LorePageSummary) dto.LorePageSummaryResponse {
	return dto.LorePageSummaryResponse{
		ID:        row.ID,
		Title:     row.Title,
		Position:  row.Position,
		UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *service) ListLore(ctx context.Context, categoryID uuid.UUID) (*dto.LorePageListResponse, error) {
	if _, err := s.universe(ctx, categoryID); err != nil {
		return nil, err
	}

	rows, err := s.repo.ListLorePages(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	pages := make([]dto.LorePageSummaryResponse, 0, len(rows))
	for _, row := range rows {
		pages = append(pages, toLoreSummary(row))
	}

	return &dto.LorePageListResponse{Pages: pages}, nil
}

func (s *service) lorePage(ctx context.Context, pageID uuid.UUID) (*model.LorePage, error) {
	page, err := s.repo.GetLorePage(ctx, pageID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrLorePageNotFound
	}

	return page, err
}

func (s *service) GetLorePage(ctx context.Context, pageID uuid.UUID) (*dto.LorePageResponse, error) {
	page, err := s.lorePage(ctx, pageID)
	if err != nil {
		return nil, err
	}

	response := &dto.LorePageResponse{
		ID:           page.ID,
		UniverseID:   page.CategoryID,
		UniverseName: page.UniverseName,
		OwnerID:      page.OwnerID,
		Title:        page.Title,
		Body:         page.Body,
		Position:     page.Position,
		CreatedAt:    page.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    page.UpdatedAt.UTC().Format(time.RFC3339),
	}

	if page.Previous != nil {
		response.Previous = new(toLoreSummary(*page.Previous))
	}

	if page.Next != nil {
		response.Next = new(toLoreSummary(*page.Next))
	}

	return response, nil
}

func checkLore(req dto.LorePageRequest) (string, string, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return "", "", ErrEmptyTitle
	}

	if utf8.RuneCountInString(title) > maxTitleRunes {
		return "", "", ErrTitleTooLong
	}

	body, ok := richtext.Rich.Clean(req.Body, richtext.MaxBytes)
	if !ok {
		return "", "", ErrBodyTooLong
	}

	return title, body, nil
}

func (s *service) CreateLorePage(ctx context.Context, categoryID, userID uuid.UUID, req dto.LorePageRequest) (uuid.UUID, error) {
	title, body, err := checkLore(req)
	if err != nil {
		return uuid.Nil, err
	}

	universe, err := s.ownedUniverse(ctx, categoryID, userID)
	if err != nil {
		return uuid.Nil, err
	}

	existing, err := s.repo.ListLorePages(ctx, categoryID)
	if err != nil {
		return uuid.Nil, err
	}

	if len(existing) >= maxLorePages {
		return uuid.Nil, ErrTooManyPages
	}

	pageID, err := s.repo.CreateLorePage(ctx, spec.NewLorePage{CategoryID: categoryID, Title: title, Body: body})
	if err != nil {
		return uuid.Nil, err
	}

	s.subscriptions.LorePageAdded(ctx, subscription.UniverseRef{ID: categoryID, OwnerID: userID, Name: universe.Name}, pageID, title)

	return pageID, nil
}

func (s *service) ownedLorePage(ctx context.Context, pageID, userID uuid.UUID) (*model.LorePage, error) {
	page, err := s.lorePage(ctx, pageID)
	if err != nil {
		return nil, err
	}

	if page.OwnerID != userID {
		return nil, ErrNotOwner
	}

	return page, nil
}

func (s *service) UpdateLorePage(ctx context.Context, pageID, userID uuid.UUID, req dto.LorePageRequest) error {
	title, body, err := checkLore(req)
	if err != nil {
		return err
	}

	if _, err := s.ownedLorePage(ctx, pageID, userID); err != nil {
		return err
	}

	return s.repo.UpdateLorePage(ctx, spec.LorePageUpdate{ID: pageID, Title: title, Body: body})
}

func (s *service) DeleteLorePage(ctx context.Context, pageID, userID uuid.UUID) error {
	page, err := s.ownedLorePage(ctx, pageID, userID)
	if err != nil {
		return err
	}

	return s.repo.RemoveLorePage(ctx, page.CategoryID, pageID)
}

func (s *service) ReorderLore(ctx context.Context, categoryID, userID uuid.UUID, pageIDs []uuid.UUID) error {
	if _, err := s.ownedUniverse(ctx, categoryID, userID); err != nil {
		return err
	}

	current, err := s.repo.ListLorePages(ctx, categoryID)
	if err != nil {
		return err
	}

	if len(current) != len(pageIDs) {
		return ErrOrderMismatch
	}

	remaining := make(map[uuid.UUID]bool, len(current))
	for _, page := range current {
		remaining[page.ID] = true
	}

	for _, id := range pageIDs {
		if !remaining[id] {
			return ErrOrderMismatch
		}

		delete(remaining, id)
	}

	return s.repo.ReorderLore(ctx, spec.LoreOrder{CategoryID: categoryID, PageIDs: pageIDs})
}

func (s *service) commentTargetExists(ctx context.Context, target spec.CommentTarget) error {
	switch target.Kind {
	case spec.CommentKindUniverse:
		_, err := s.universe(ctx, target.ID)

		return err
	case spec.CommentKindLorePage:
		_, err := s.lorePage(ctx, target.ID)

		return err
	}

	return fmt.Errorf("comments on %s: %w", target.Kind, ErrNotFound)
}

func (s *service) ListComments(ctx context.Context, target spec.CommentTarget, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if err := s.commentTargetExists(ctx, target); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, target, viewerID, page)
}

func (s *service) ListCommentLikers(ctx context.Context, target spec.CommentTarget, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	if err := s.commentTargetExists(ctx, target); err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, target, commentID, viewerID, page)
}

func (s *service) CreateComment(ctx context.Context, target spec.CommentTarget, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	if err := s.commentTargetExists(ctx, target); err != nil {
		return uuid.Nil, err
	}

	return s.commentSvc.Create(ctx, target, userID, req, files)
}
