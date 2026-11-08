package universe

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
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
		List(ctx context.Context, ownerID *uuid.UUID, signedIn bool, search string, page bounds.Page) (*dto.UniverseListResponse, error)
		UpdateDetails(ctx context.Context, categoryID, userID uuid.UUID, req dto.UniverseUpdateRequest) error

		ListLore(ctx context.Context, categoryID uuid.UUID) (*dto.LorePageListResponse, error)
		GetLorePage(ctx context.Context, pageID uuid.UUID) (*dto.LorePageResponse, error)
		CreateLorePage(ctx context.Context, categoryID, userID uuid.UUID, req dto.LorePageRequest) (uuid.UUID, error)
		UpdateLorePage(ctx context.Context, pageID, userID uuid.UUID, req dto.LorePageRequest) error
		DeleteLorePage(ctx context.Context, pageID, userID uuid.UUID) error
		ReorderLore(ctx context.Context, categoryID, userID uuid.UUID, pageIDs []uuid.UUID) error

		GetCharacterProfile(ctx context.Context, characterID, viewerID uuid.UUID) (*dto.CharacterProfileResponse, error)
		UpdateCharacterProfile(ctx context.Context, characterID, userID uuid.UUID, req dto.CharacterProfileRequest) error
		UploadCharacterImage(ctx context.Context, characterID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		SetRelationships(ctx context.Context, characterID, userID uuid.UUID, req dto.CharacterRelationshipsRequest) error

		ListComments(ctx context.Context, target spec.CommentTarget, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		CreateComment(ctx context.Context, target spec.CommentTarget, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
	}

	service struct {
		repo          repository.UniverseRepository
		categoryRepo  repository.CategoryRepository
		characterRepo repository.CharacterRepository
		commentSvc    comment.Service
		uploadSvc     upload.Service
		settingsSvc   settings.Service
		contentFilter *contentfilter.Manager
		subscriptions subscription.Service
	}
)

const (
	maxNameRunes        = 100
	maxTaglineRunes     = 200
	maxOverviewRunes    = 5000
	maxTitleRunes       = 200
	maxDescriptionRunes = 500
	maxRichTextBytes    = 1 << 20
	maxLorePages        = 200
	maxRelationships    = 50
	maxLabelRunes       = 60
	characterSubDir     = "characters"
)

func NewService(
	repo repository.UniverseRepository,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	commentSvc comment.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
	contentFilter *contentfilter.Manager,
	subscriptions subscription.Service,
) Service {
	return &service{
		repo:          repo,
		categoryRepo:  categoryRepo,
		characterRepo: characterRepo,
		commentSvc:    commentSvc,
		uploadSvc:     uploadSvc,
		settingsSvc:   settingsSvc,
		contentFilter: contentFilter,
		subscriptions: subscriptions,
	}
}

func cleanRichText(raw string) (string, bool) {
	body := strings.TrimSpace(richtext.HTMLPolicy().Sanitize(raw))

	return body, len(body) <= maxRichTextBytes
}

func (s *service) universe(ctx context.Context, categoryID uuid.UUID) (*model.CategoryRow, error) {
	row, err := s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	if row == nil || row.Kind != model.CategoryKindUniverse || row.UniverseOwnerID == nil {
		return nil, ErrNotFound
	}

	return row, nil
}

func (s *service) ownedUniverse(ctx context.Context, categoryID, userID uuid.UUID) (*model.CategoryRow, error) {
	row, err := s.universe(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	if *row.UniverseOwnerID != userID {
		return nil, ErrNotOwner
	}

	return row, nil
}

func (s *service) List(ctx context.Context, ownerID *uuid.UUID, signedIn bool, search string, page bounds.Page) (*dto.UniverseListResponse, error) {
	rows, total, err := s.categoryRepo.ListUniverses(ctx, spec.UniversePage{OwnerID: ownerID, SignedIn: signedIn, Search: search, Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	universes := make([]dto.UniverseSummaryResponse, 0, len(rows))
	for _, row := range rows {
		universes = append(universes, dto.UniverseSummaryResponse{
			ID:             row.ID,
			Name:           row.Name,
			Tagline:        row.Tagline,
			Owner:          dto.UserResponse{ID: row.OwnerID, Username: row.OwnerUsername, DisplayName: row.OwnerDisplayName},
			StoryCount:     row.StoryCount,
			CharacterCount: row.CharacterCount,
		})
	}

	return &dto.UniverseListResponse{Universes: universes, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) UpdateDetails(ctx context.Context, categoryID, userID uuid.UUID, req dto.UniverseUpdateRequest) error {
	name := strings.Join(strings.Fields(req.Name), " ")
	tagline := strings.TrimSpace(req.Tagline)
	overview := strings.TrimSpace(req.Overview)

	switch {
	case name == "":
		return ErrEmptyName
	case utf8.RuneCountInString(name) > maxNameRunes:
		return ErrNameTooLong
	case utf8.RuneCountInString(tagline) > maxTaglineRunes:
		return ErrTaglineTooLong
	case utf8.RuneCountInString(overview) > maxOverviewRunes:
		return ErrOverviewTooLong
	}

	if err := s.contentFilter.Check(ctx, name); err != nil {
		return err
	}

	if _, err := s.ownedUniverse(ctx, categoryID, userID); err != nil {
		return err
	}

	return s.categoryRepo.SaveUniverseDetails(ctx, spec.UniverseDetails{CategoryID: categoryID, Name: name, Tagline: tagline, Overview: overview, IsOpen: req.IsOpen})
}

func toLoreSummary(row model.LorePageSummaryRow) dto.LorePageSummaryResponse {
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

func (s *service) lorePage(ctx context.Context, pageID uuid.UUID) (*model.LorePageRow, error) {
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

	siblings, err := s.repo.ListLorePages(ctx, page.CategoryID)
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

	for i, sibling := range siblings {
		if sibling.ID != page.ID {
			continue
		}

		if i > 0 {
			response.Previous = new(toLoreSummary(siblings[i-1]))
		}

		if i < len(siblings)-1 {
			response.Next = new(toLoreSummary(siblings[i+1]))
		}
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

	body, ok := cleanRichText(req.Body)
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

func (s *service) ownedLorePage(ctx context.Context, pageID, userID uuid.UUID) (*model.LorePageRow, error) {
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

func (s *service) character(ctx context.Context, characterID uuid.UUID) (*model.CharacterRow, *model.CategoryRow, error) {
	row, err := s.characterRepo.GetByID(ctx, characterID)
	if err != nil {
		return nil, nil, err
	}

	if row == nil || row.MergedInto != nil {
		return nil, nil, ErrCharacterNotFound
	}

	home, err := s.categoryRepo.GetByID(ctx, row.CategoryID)
	if err != nil {
		return nil, nil, err
	}

	if home == nil {
		return nil, nil, ErrCharacterNotFound
	}

	return row, home, nil
}

func canEditCharacter(row *model.CharacterRow, home *model.CategoryRow, userID uuid.UUID) bool {
	if userID == uuid.Nil {
		return false
	}

	if row.IsOriginal && row.OwnerID != nil && *row.OwnerID == userID {
		return true
	}

	return home.Kind == model.CategoryKindUniverse && home.UniverseOwnerID != nil && *home.UniverseOwnerID == userID
}

func (s *service) editableCharacter(ctx context.Context, characterID, userID uuid.UUID) (*model.CharacterRow, error) {
	row, home, err := s.character(ctx, characterID)
	if err != nil {
		return nil, err
	}

	if !canEditCharacter(row, home, userID) {
		return nil, ErrNotCharacterOwner
	}

	return row, nil
}

func (s *service) GetCharacterProfile(ctx context.Context, characterID, viewerID uuid.UUID) (*dto.CharacterProfileResponse, error) {
	row, home, err := s.character(ctx, characterID)
	if err != nil {
		return nil, err
	}

	aliases, err := s.characterRepo.Aliases(ctx, []uuid.UUID{row.ID})
	if err != nil {
		return nil, err
	}

	backstory, err := s.characterRepo.GetBackstory(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	links, err := s.characterRepo.ListRelationships(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	relationships := make([]dto.CharacterRelationshipResponse, 0, len(links))
	for _, link := range links {
		if link.CharacterID == row.ID {
			relationships = append(relationships, dto.CharacterRelationshipResponse{ID: link.RelatedID, Name: link.RelatedName, Label: link.Label, Direction: "to"})
			continue
		}

		relationships = append(relationships, dto.CharacterRelationshipResponse{ID: link.CharacterID, Name: link.CharacterName, Label: link.Label, Direction: "from"})
	}

	return &dto.CharacterProfileResponse{
		CharacterResponse: row.ToResponse(aliases[row.ID]),
		Backstory:         backstory,
		Relationships:     relationships,
		CanEdit:           canEditCharacter(row, home, viewerID),
	}, nil
}

func (s *service) UpdateCharacterProfile(ctx context.Context, characterID, userID uuid.UUID, req dto.CharacterProfileRequest) error {
	description := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(description) > maxDescriptionRunes {
		return ErrDescriptionLong
	}

	backstory, ok := cleanRichText(req.Backstory)
	if !ok {
		return ErrBackstoryTooLong
	}

	if _, err := s.editableCharacter(ctx, characterID, userID); err != nil {
		return err
	}

	return s.characterRepo.UpdateProfile(ctx, spec.CharacterProfile{ID: characterID, Description: description, Backstory: backstory, IsOpen: req.IsOpen})
}

func (s *service) UploadCharacterImage(ctx context.Context, characterID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	row, err := s.editableCharacter(ctx, characterID, userID)
	if err != nil {
		return "", err
	}

	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, characterSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.characterRepo.SetImage(ctx, spec.CharacterImage{ID: characterID, ImageURL: urlPath, ThumbnailURL: urlPath}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	if row.ImageURL != "" {
		s.uploadSvc.Delete(row.ImageURL)
	}

	return urlPath, nil
}

func (s *service) SetRelationships(ctx context.Context, characterID, userID uuid.UUID, req dto.CharacterRelationshipsRequest) error {
	if len(req.Relationships) > maxRelationships {
		return ErrTooManyLinks
	}

	row, err := s.editableCharacter(ctx, characterID, userID)
	if err != nil {
		return err
	}

	ids := make([]uuid.UUID, 0, len(req.Relationships))
	for _, relationship := range req.Relationships {
		ids = append(ids, relationship.RelatedID)
	}

	related, err := s.characterRepo.ListByIDs(ctx, ids)
	if err != nil {
		return err
	}

	sameHome := make(map[uuid.UUID]bool, len(related))
	for _, other := range related {
		sameHome[other.ID] = other.CategoryID == row.CategoryID && other.MergedInto == nil
	}

	seen := make(map[uuid.UUID]bool, len(req.Relationships))
	links := make([]spec.CharacterRelationship, 0, len(req.Relationships))
	for _, relationship := range req.Relationships {
		label := strings.Join(strings.Fields(relationship.Label), " ")
		if label == "" || utf8.RuneCountInString(label) > maxLabelRunes || !sameHome[relationship.RelatedID] ||
			relationship.RelatedID == characterID || seen[relationship.RelatedID] {
			return ErrBadRelationship
		}

		seen[relationship.RelatedID] = true
		links = append(links, spec.CharacterRelationship{RelatedID: relationship.RelatedID, Label: label})
	}

	return s.characterRepo.ReplaceRelationships(ctx, spec.CharacterRelationships{CharacterID: characterID, Relationships: links})
}

func (s *service) commentTargetExists(ctx context.Context, target spec.CommentTarget) error {
	switch target.Kind {
	case spec.CommentKindUniverse:
		_, err := s.universe(ctx, target.ID)

		return err
	case spec.CommentKindLorePage:
		_, err := s.lorePage(ctx, target.ID)

		return err
	case spec.CommentKindCharacter:
		_, _, err := s.character(ctx, target.ID)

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

func (s *service) CreateComment(ctx context.Context, target spec.CommentTarget, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	if err := s.commentTargetExists(ctx, target); err != nil {
		return uuid.Nil, err
	}

	return s.commentSvc.Create(ctx, target, userID, req, files)
}
