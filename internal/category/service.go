package category

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

const (
	maxNameRunes     = 100
	maxOverviewRunes = 5000
	searchLimit      = 8
	universesLabel   = "Original universes"
)

type (
	Service interface {
		Browse(ctx context.Context, signedIn bool) (*dto.BrowseResponse, error)
		ListByMediaType(ctx context.Context, slug string, signedIn bool) (*dto.MediaTypeCategoriesResponse, error)
		Get(ctx context.Context, id uuid.UUID) (*dto.CategoryResponse, error)
		Search(ctx context.Context, query, kind, mediaType string) ([]dto.CategoryMatchResponse, error)
		CreateMedia(ctx context.Context, actorID uuid.UUID, req dto.CreateCategoryRequest) (*dto.CategoryResponse, error)
		CreateUniverse(ctx context.Context, ownerID uuid.UUID, req dto.CreateUniverseRequest) (*dto.CategoryResponse, error)
		ListMyUniverses(ctx context.Context, ownerID uuid.UUID) ([]dto.FanficCategory, error)
		Merge(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error

		GetCharacter(ctx context.Context, id uuid.UUID) (*dto.CharacterResponse, error)
		ListCharacters(ctx context.Context, categoryIDs []uuid.UUID) ([]dto.CharacterResponse, error)
		SearchCharacters(ctx context.Context, categoryIDs []uuid.UUID, query string) ([]dto.CharacterMatchResponse, error)
		CreateCharacter(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error)
		MergeCharacter(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error
	}

	service struct {
		repo          repository.CategoryRepository
		auditRepo     repository.AuditLogRepository
		authz         authz.Service
		contentFilter *contentfilter.Manager
	}
)

func NewService(repo repository.CategoryRepository, auditRepo repository.AuditLogRepository, authzSvc authz.Service, contentFilter *contentfilter.Manager) Service {
	return &service{
		repo:          repo,
		auditRepo:     auditRepo,
		authz:         authzSvc,
		contentFilter: contentFilter,
	}
}

func (s *service) Browse(ctx context.Context, signedIn bool) (*dto.BrowseResponse, error) {
	types, err := s.repo.ListMediaTypes(ctx, signedIn)
	if err != nil {
		return nil, err
	}

	universes, err := s.repo.CountUniverses(ctx, signedIn)
	if err != nil {
		return nil, err
	}

	mediaTypes := make([]dto.MediaTypeResponse, 0, len(types))
	for _, t := range types {
		mediaTypes = append(mediaTypes, t.ToResponse())
	}

	universes.Slug = model.CategoryKindUniverse
	universes.Name = universesLabel

	return &dto.BrowseResponse{MediaTypes: mediaTypes, Universes: universes.ToResponse()}, nil
}

func (s *service) ListByMediaType(ctx context.Context, slug string, signedIn bool) (*dto.MediaTypeCategoriesResponse, error) {
	mediaType, err := s.repo.GetMediaType(ctx, slug)
	if err != nil {
		return nil, err
	}
	if mediaType == nil {
		return nil, ErrUnknownMediaType
	}

	rows, err := s.repo.ListByMediaType(ctx, spec.MediaCategoryListing{MediaType: slug, SignedIn: signedIn})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	aliases, err := s.repo.Aliases(ctx, ids)
	if err != nil {
		return nil, err
	}

	categories := make([]dto.CategorySummaryResponse, 0, len(rows))
	stories := 0
	for _, row := range rows {
		categories = append(categories, row.ToResponse(aliases[row.ID]))
		stories += row.StoryCount
	}

	mediaType.CategoryCount = len(rows)
	mediaType.StoryCount = stories

	return &dto.MediaTypeCategoriesResponse{MediaType: mediaType.ToResponse(), Categories: categories}, nil
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*dto.CategoryResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrNotFound
	}

	aliases, err := s.repo.Aliases(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}

	return new(row.ToResponse(aliases[id])), nil
}

func (s *service) Search(ctx context.Context, query, kind, mediaType string) ([]dto.CategoryMatchResponse, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []dto.CategoryMatchResponse{}, nil
	}

	if kind != "" && kind != model.CategoryKindMedia && kind != model.CategoryKindUniverse {
		kind = ""
	}

	rows, err := s.repo.Search(ctx, spec.CategorySearch{Query: query, Kind: kind, MediaType: mediaType, Limit: searchLimit})
	if err != nil {
		return nil, err
	}

	matches := make([]dto.CategoryMatchResponse, 0, len(rows))
	for _, row := range rows {
		matches = append(matches, row.ToResponse())
	}

	return matches, nil
}

func (s *service) checkName(ctx context.Context, raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" {
		return "", ErrEmptyName
	}

	if utf8.RuneCountInString(name) > maxNameRunes {
		return "", ErrNameTooLong
	}

	if err := s.contentFilter.Check(ctx, name); err != nil {
		return "", err
	}

	return name, nil
}

func (s *service) CreateMedia(ctx context.Context, actorID uuid.UUID, req dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	name, err := s.checkName(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	matches, err := s.repo.Search(ctx, spec.CategorySearch{Query: name, Kind: model.CategoryKindMedia, MediaType: req.MediaType, Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(matches) > 0 && matches[0].Rank == 0 {
		return nil, ErrAlreadyExists
	}

	id, err := s.repo.CreateMedia(ctx, spec.NewMediaCategory{MediaType: req.MediaType, Name: name, CreatedBy: actorID})
	if errors.Is(err, daoerr.ErrConflict) {
		return nil, ErrAlreadyExists
	}
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrUnknownMediaType
	}
	if err != nil {
		return nil, err
	}

	return s.Get(ctx, id)
}

func (s *service) CreateUniverse(ctx context.Context, ownerID uuid.UUID, req dto.CreateUniverseRequest) (*dto.CategoryResponse, error) {
	name, err := s.checkName(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	overview := strings.TrimSpace(req.Overview)
	if utf8.RuneCountInString(overview) > maxOverviewRunes {
		return nil, ErrOverviewTooLong
	}

	id, err := s.repo.CreateUniverse(ctx, spec.NewUniverse{OwnerID: ownerID, Name: name, Overview: overview})
	if err != nil {
		return nil, err
	}

	return s.Get(ctx, id)
}

func (s *service) ListMyUniverses(ctx context.Context, ownerID uuid.UUID) ([]dto.FanficCategory, error) {
	rows, err := s.repo.ListUniversesByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	universes := make([]dto.FanficCategory, 0, len(rows))
	for _, row := range rows {
		universes = append(universes, dto.FanficCategory{ID: row.ID, Name: row.Name, Kind: row.Kind})
	}

	return universes, nil
}

func (s *service) Merge(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return ErrForbidden
	}

	if sourceID == targetID {
		return ErrCannotMerge
	}

	rows, err := s.repo.ListByIDs(ctx, []uuid.UUID{sourceID, targetID})
	if err != nil {
		return err
	}
	if len(rows) != 2 {
		return ErrNotFound
	}

	for _, row := range rows {
		if row.Kind != model.CategoryKindMedia || row.MergedInto != nil {
			return ErrCannotMerge
		}
	}

	if err := s.repo.Merge(ctx, spec.CategoryMerge{SourceID: sourceID, TargetID: targetID}); err != nil {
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

func (s *service) GetCharacter(ctx context.Context, id uuid.UUID) (*dto.CharacterResponse, error) {
	row, err := s.repo.GetCharacter(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrCharacterNotFound
	}

	if row.MergedInto != nil {
		row, err = s.repo.GetCharacter(ctx, *row.MergedInto)
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, ErrCharacterNotFound
		}
	}

	aliases, err := s.repo.CharacterAliases(ctx, []uuid.UUID{row.ID})
	if err != nil {
		return nil, err
	}

	return new(row.ToResponse(aliases[row.ID])), nil
}

func (s *service) ListCharacters(ctx context.Context, categoryIDs []uuid.UUID) ([]dto.CharacterResponse, error) {
	if len(categoryIDs) > 2 {
		return nil, ErrTooManyCategories
	}

	rows, err := s.repo.ListCharacters(ctx, categoryIDs)
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	aliases, err := s.repo.CharacterAliases(ctx, ids)
	if err != nil {
		return nil, err
	}

	characters := make([]dto.CharacterResponse, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, row.ToResponse(aliases[row.ID]))
	}

	return characters, nil
}

func (s *service) SearchCharacters(ctx context.Context, categoryIDs []uuid.UUID, query string) ([]dto.CharacterMatchResponse, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(categoryIDs) == 0 {
		return []dto.CharacterMatchResponse{}, nil
	}

	if len(categoryIDs) > 2 {
		return nil, ErrTooManyCategories
	}

	rows, err := s.repo.SearchCharacters(ctx, spec.CharacterSearch{CategoryIDs: categoryIDs, Query: query, Limit: searchLimit})
	if err != nil {
		return nil, err
	}

	matches := make([]dto.CharacterMatchResponse, 0, len(rows))
	for _, row := range rows {
		matches = append(matches, row.ToResponse())
	}

	return matches, nil
}

func (s *service) CreateCharacter(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error) {
	name, err := s.checkName(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	category, err := s.repo.GetByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if category == nil || category.MergedInto != nil {
		return nil, ErrNotFound
	}

	isUniverse := category.Kind == model.CategoryKindUniverse
	if isUniverse && (category.UniverseOwnerID == nil || *category.UniverseOwnerID != actorID) {
		return nil, ErrNotUniverseOwner
	}

	newCharacter := spec.NewCharacter{
		CategoryID: categoryID,
		Name:       name,
		IsOriginal: req.IsOriginal || isUniverse,
		Status:     model.ReviewStatusUnreviewed,
		CreatedBy:  actorID,
	}

	if newCharacter.IsOriginal {
		newCharacter.OwnerID = &actorID
		newCharacter.Status = model.ReviewStatusReviewed
	}

	if !newCharacter.IsOriginal {
		matches, err := s.repo.SearchCharacters(ctx, spec.CharacterSearch{CategoryIDs: []uuid.UUID{categoryID}, Query: name, Limit: 1})
		if err != nil {
			return nil, err
		}
		if len(matches) > 0 && matches[0].Rank == 0 {
			return nil, ErrAlreadyExists
		}
	}

	id, err := s.repo.CreateCharacter(ctx, newCharacter)
	if errors.Is(err, daoerr.ErrConflict) {
		return nil, ErrAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	row, err := s.repo.GetCharacter(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, fmt.Errorf("character %s vanished after it was created: %w", id, ErrCharacterNotFound)
	}

	return new(row.ToResponse(nil)), nil
}

func (s *service) MergeCharacter(ctx context.Context, actorID, sourceID, targetID uuid.UUID) error {
	if !s.authz.Can(ctx, actorID, authz.PermWrangleCategories) {
		return ErrForbidden
	}

	if sourceID == targetID {
		return ErrCannotMerge
	}

	rows, err := s.repo.ListCharactersByIDs(ctx, []uuid.UUID{sourceID, targetID})
	if err != nil {
		return err
	}
	if len(rows) != 2 {
		return ErrCharacterNotFound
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

func (s *service) writeAudit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}
