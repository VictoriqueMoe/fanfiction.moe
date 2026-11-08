package character

import (
	"context"
	"errors"
	"fmt"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
)

const (
	maxCategories = 2
)

type (
	Service interface {
		Get(ctx context.Context, id uuid.UUID) (*dto.CharacterResponse, error)
		List(ctx context.Context, categoryIDs []uuid.UUID) ([]dto.CharacterResponse, error)
		Create(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error)
	}

	service struct {
		repo          repository.CharacterRepository
		categoryRepo  repository.CategoryRepository
		categories    category.Service
		subscriptions subscription.Service
	}
)

func NewService(repo repository.CharacterRepository, categoryRepo repository.CategoryRepository, categories category.Service, subscriptions subscription.Service) Service {
	return &service{repo: repo, categoryRepo: categoryRepo, categories: categories, subscriptions: subscriptions}
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*dto.CharacterResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrNotFound
	}

	if row.MergedInto != nil {
		row, err = s.repo.GetByID(ctx, *row.MergedInto)
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, ErrNotFound
		}
	}

	aliases, err := s.repo.Aliases(ctx, []uuid.UUID{row.ID})
	if err != nil {
		return nil, err
	}

	return new(row.ToResponse(aliases[row.ID])), nil
}

func (s *service) List(ctx context.Context, categoryIDs []uuid.UUID) ([]dto.CharacterResponse, error) {
	if len(categoryIDs) > maxCategories {
		return nil, ErrTooManyCategories
	}

	rows, err := s.repo.ListByCategories(ctx, categoryIDs)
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

	characters := make([]dto.CharacterResponse, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, row.ToResponse(aliases[row.ID]))
	}

	return characters, nil
}

func (s *service) Create(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error) {
	name, err := s.categories.CheckName(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	home, err := s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if home == nil || home.MergedInto != nil {
		return nil, category.ErrNotFound
	}

	isUniverse := home.Kind == model.CategoryKindUniverse
	if isUniverse && (home.UniverseOwnerID == nil || *home.UniverseOwnerID != actorID) {
		return nil, ErrNotUniverseOwner
	}

	newCharacter := spec.NewCharacter{
		CategoryID: categoryID,
		Name:       name,
		IsOriginal: req.IsOriginal || isUniverse,
		Status:     model.ReviewStatusUnreviewed,
		CreatedBy:  actorID,
	}

	if !newCharacter.IsOriginal && home.FromExternal && !home.ExternalLoading {
		return nil, ErrListedFandom
	}

	if newCharacter.IsOriginal {
		newCharacter.OwnerID = &actorID
		newCharacter.Status = model.ReviewStatusReviewed
	}

	if !newCharacter.IsOriginal {
		taken, err := s.repo.NameTaken(ctx, categoryID, name)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, category.ErrAlreadyExists
		}
	}

	id, err := s.repo.Create(ctx, newCharacter)
	if errors.Is(err, daoerr.ErrConflict) {
		return nil, category.ErrAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, fmt.Errorf("character %s vanished after it was created: %w", id, ErrNotFound)
	}

	if isUniverse {
		s.subscriptions.CharacterAdded(ctx, subscription.UniverseRef{ID: categoryID, OwnerID: actorID, Name: home.Name}, id, name)
	}

	return new(row.ToResponse(nil)), nil
}
