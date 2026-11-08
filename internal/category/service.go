package category

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

const (
	maxNameRunes     = 100
	maxOverviewRunes = 5000
	universesLabel   = "Original universes"
)

type (
	Service interface {
		Browse(ctx context.Context, signedIn bool) (*dto.BrowseResponse, error)
		ListByMediaType(ctx context.Context, slug string, signedIn bool) (*dto.MediaTypeCategoriesResponse, error)
		Get(ctx context.Context, id, viewerID uuid.UUID) (*dto.CategoryResponse, error)
		CreateMedia(ctx context.Context, actorID uuid.UUID, req dto.CreateCategoryRequest) (*dto.CategoryResponse, error)
		CreateUniverse(ctx context.Context, ownerID uuid.UUID, req dto.CreateUniverseRequest) (*dto.CategoryResponse, error)
		ListMyUniverses(ctx context.Context, ownerID uuid.UUID) ([]dto.FanficCategory, error)
		CheckName(ctx context.Context, raw string) (string, error)
	}

	service struct {
		repo          repository.CategoryRepository
		contentFilter *contentfilter.Manager
	}
)

func NewService(repo repository.CategoryRepository, contentFilter *contentfilter.Manager) Service {
	return &service{repo: repo, contentFilter: contentFilter}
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

func (s *service) Get(ctx context.Context, id, viewerID uuid.UUID) (*dto.CategoryResponse, error) {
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

	response := row.ToResponse(aliases[id])
	response.CanEdit = viewerID != uuid.Nil && row.UniverseOwnerID != nil && *row.UniverseOwnerID == viewerID

	return &response, nil
}

func (s *service) CheckName(ctx context.Context, raw string) (string, error) {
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
	name, err := s.CheckName(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	if !req.DifferentWork {
		existing, err := s.repo.FindMediaByName(ctx, spec.CategoryNameLookup{Name: name})
		if err != nil {
			return nil, err
		}

		if existing != uuid.Nil {
			found, err := s.Get(ctx, existing, actorID)
			if err != nil {
				return nil, err
			}

			found.AlreadyExisted = true

			return found, nil
		}
	}

	taken, err := s.repo.MediaNameTaken(ctx, req.MediaType, name)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, ErrAlreadyExists
	}

	id, err := s.repo.CreateMedia(ctx, spec.NewMediaCategory{MediaType: req.MediaType, Name: name, CreatedBy: actorID, DifferentWork: req.DifferentWork})
	if errors.Is(err, daoerr.ErrConflict) {
		return nil, ErrAlreadyExists
	}
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrUnknownMediaType
	}
	if err != nil {
		return nil, err
	}

	return s.Get(ctx, id, actorID)
}

func (s *service) CreateUniverse(ctx context.Context, ownerID uuid.UUID, req dto.CreateUniverseRequest) (*dto.CategoryResponse, error) {
	name, err := s.CheckName(ctx, req.Name)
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

	return s.Get(ctx, id, ownerID)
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
