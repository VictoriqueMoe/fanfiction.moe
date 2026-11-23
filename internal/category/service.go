package category

import (
	"context"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

const (
	maxNameRunes   = 100
	universesLabel = "Original universes"
	noFandomLabel  = "No fandom"
	otherLetter    = "#"
	ascending      = "asc"
)

type (
	Service interface {
		Browse(ctx context.Context, reader spec.Reader) (*dto.BrowseResponse, error)
		ListByMediaType(ctx context.Context, slug string, reader spec.Reader, query dto.MediaTypeCategoriesQuery, page bounds.Page) (*dto.MediaTypeCategoriesResponse, error)
		Get(ctx context.Context, id, viewerID uuid.UUID) (*dto.CategoryResponse, error)
		ListWrittenBy(ctx context.Context, userID uuid.UUID, page bounds.Page) ([]dto.CategoryResponse, error)
		CheckName(ctx context.Context, raw string) (string, error)
		CheckNewMedia(ctx context.Context, actorID uuid.UUID, req dto.CreateCategoryRequest) (spec.NewMediaCategory, *dto.CategoryResponse, error)
	}

	service struct {
		repo          repository.CategoryRepository
		contentFilter *contentfilter.Manager
		blockSvc      block.Service
	}
)

func NewService(repo repository.CategoryRepository, contentFilter *contentfilter.Manager, blockSvc block.Service) Service {
	return &service{repo: repo, contentFilter: contentFilter, blockSvc: blockSvc}
}

func (s *service) Browse(ctx context.Context, reader spec.Reader) (*dto.BrowseResponse, error) {
	blocked, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, err
	}

	counts := spec.CatalogueCounts{Reader: reader, ExcludeUserIDs: blocked}

	types, err := s.repo.ListMediaTypes(ctx, counts)
	if err != nil {
		return nil, err
	}

	universes, err := s.repo.CountUniverses(ctx, counts)
	if err != nil {
		return nil, err
	}

	noFandom, err := s.repo.CountWithoutFandom(ctx, counts)
	if err != nil {
		return nil, err
	}

	mediaTypes := make([]dto.MediaTypeResponse, 0, len(types))
	for _, t := range types {
		mediaTypes = append(mediaTypes, t.ToResponse())
	}

	universes.Slug = model.CategoryKindUniverse
	universes.Name = universesLabel

	noFandom.Slug = model.NoFandomScope
	noFandom.Name = noFandomLabel

	return &dto.BrowseResponse{MediaTypes: mediaTypes, Universes: universes.ToResponse(), NoFandom: noFandom.ToResponse()}, nil
}

func (s *service) ListByMediaType(ctx context.Context, slug string, reader spec.Reader, query dto.MediaTypeCategoriesQuery, page bounds.Page) (*dto.MediaTypeCategoriesResponse, error) {
	blocked, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, err
	}

	mediaType, err := s.repo.GetMediaTypeTotals(ctx, spec.MediaTypeTotalsLookup{Slug: slug, Reader: reader, ExcludeUserIDs: blocked})
	if err != nil {
		return nil, err
	}
	if mediaType == nil {
		return nil, ErrUnknownMediaType
	}

	order := catalogueSort(query.Sort)

	rows, total, err := s.repo.ListByMediaType(ctx, spec.MediaCategoryListing{
		MediaType:      slug,
		Reader:         reader,
		ExcludeUserIDs: blocked,
		Letter:         catalogueLetter(query.Letter),
		Search:         query.Search,
		Sort:           order,
		Ascending:      query.Direction == ascending || (query.Direction == "" && order == spec.CategorySortName),
		Limit:          page.Limit(),
		Offset:         page.Offset(),
	})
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
	for _, row := range rows {
		categories = append(categories, row.ToResponse(aliases[row.ID]))
	}

	return &dto.MediaTypeCategoriesResponse{
		MediaType:  mediaType.ToResponse(),
		Categories: categories,
		Total:      total,
		Limit:      page.Limit(),
		Offset:     page.Offset(),
	}, nil
}

func catalogueSort(raw string) spec.CategorySort {
	switch order := spec.CategorySort(raw); order {
	case spec.CategorySortFollowers, spec.CategorySortName, spec.CategorySortCreated:
		return order
	default:
		return spec.CategorySortStories
	}
}

func catalogueLetter(raw string) string {
	letter := strings.ToUpper(raw)
	if letter == otherLetter || (len(letter) == 1 && letter[0] >= 'A' && letter[0] <= 'Z') {
		return letter
	}

	return ""
}

func (s *service) Get(ctx context.Context, id, viewerID uuid.UUID) (*dto.CategoryResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrNotFound
	}

	response := row.ToResponse()
	response.CanEdit = viewerID != uuid.Nil && row.Universe != nil && row.Universe.Owner.ID == viewerID

	return &response, nil
}

func (s *service) ListWrittenBy(ctx context.Context, userID uuid.UUID, page bounds.Page) ([]dto.CategoryResponse, error) {
	rows, err := s.repo.ListWrittenBy(ctx, spec.CategoriesWrittenBy{UserID: userID, Limit: page.Limit()})
	if err != nil {
		return nil, err
	}

	categories := make([]dto.CategoryResponse, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, row.ToResponse())
	}

	return categories, nil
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

func (s *service) CheckNewMedia(ctx context.Context, actorID uuid.UUID, req dto.CreateCategoryRequest) (spec.NewMediaCategory, *dto.CategoryResponse, error) {
	name, err := s.CheckName(ctx, req.Name)
	if err != nil {
		return spec.NewMediaCategory{}, nil, err
	}

	if !req.DifferentWork {
		existing, err := s.repo.FindMediaByName(ctx, spec.CategoryNameLookup{Name: name})
		if err != nil {
			return spec.NewMediaCategory{}, nil, err
		}

		if existing != uuid.Nil {
			found, err := s.Get(ctx, existing, actorID)
			if err != nil {
				return spec.NewMediaCategory{}, nil, err
			}

			found.AlreadyExisted = true

			return spec.NewMediaCategory{}, found, nil
		}
	}

	taken, err := s.repo.MediaNameTaken(ctx, req.MediaType, name)
	if err != nil {
		return spec.NewMediaCategory{}, nil, err
	}
	if taken {
		return spec.NewMediaCategory{}, nil, ErrAlreadyExists
	}

	return spec.NewMediaCategory{MediaType: req.MediaType, Name: name, CreatedBy: actorID, DifferentWork: req.DifferentWork}, nil, nil
}
