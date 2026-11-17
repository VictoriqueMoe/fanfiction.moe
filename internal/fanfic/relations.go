package fanfic

import (
	"context"
	"slices"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
)

type (
	keptChoices struct {
		categories map[uuid.UUID]bool
		characters map[uuid.UUID]bool
	}

	storyCategories struct {
		ids        []uuid.UUID
		rows       map[uuid.UUID]model.Category
		newFandoms []spec.NewMediaCategory
		slots      []fandomSlot
	}

	fandomSlot struct {
		id      uuid.UUID
		created int
	}
)

func (s *service) resolveCategories(ctx context.Context, authorID uuid.UUID, kept keptChoices, raw []uuid.UUID, requested []dto.CreateCategoryRequest) (storyCategories, error) {
	ids := make([]uuid.UUID, 0, len(raw)+len(requested))
	for _, id := range raw {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	categories := storyCategories{slots: make([]fandomSlot, 0, len(requested))}
	for _, req := range requested {
		fandom, existing, err := s.categories.CheckNewMedia(ctx, authorID, req)
		if err != nil {
			return storyCategories{}, err
		}

		if existing != nil {
			categories.slots = append(categories.slots, fandomSlot{id: existing.ID})
			if !slices.Contains(ids, existing.ID) {
				ids = append(ids, existing.ID)
			}
			continue
		}

		categories.slots = append(categories.slots, fandomSlot{created: len(categories.newFandoms)})
		categories.newFandoms = append(categories.newFandoms, fandom)
	}

	if len(ids)+len(categories.newFandoms) > maxCategories {
		return storyCategories{}, ErrTooManyCategories
	}
	if len(ids) == 0 {
		return categories, nil
	}

	rows, err := s.categoryRepo.ListByIDs(ctx, ids)
	if err != nil {
		return storyCategories{}, err
	}

	categories.rows = make(map[uuid.UUID]model.Category, len(rows))
	for _, row := range rows {
		categories.rows[row.ID] = row
	}

	categories.ids = make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		row, ok := categories.rows[id]
		if !ok {
			return storyCategories{}, ErrUnknownCategory
		}

		closed := row.Kind == model.CategoryKindUniverse && row.Universe != nil &&
			!row.Universe.IsOpen && row.Universe.Owner.ID != authorID
		if closed && !kept.categories[id] {
			return storyCategories{}, ErrClosedUniverse
		}

		deleted := row.Universe != nil && row.Universe.Deleted
		if deleted && !kept.categories[id] {
			return storyCategories{}, ErrDeletedUniverse
		}

		target := id
		if row.MergedInto != nil {
			target = *row.MergedInto
		}

		if !slices.Contains(categories.ids, target) {
			categories.ids = append(categories.ids, target)
		}
	}

	return categories, nil
}

func (s *service) existingCanon(ctx context.Context, parent model.Category, req dto.CreateCharacterRequest) (uuid.UUID, error) {
	if req.IsOriginal || parent.Kind == model.CategoryKindUniverse {
		return uuid.Nil, nil
	}

	name, err := s.categories.CheckName(ctx, req.Name)
	if err != nil {
		return uuid.Nil, err
	}

	id, err := s.characterRepo.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{parent.ID}, Name: name})
	if err != nil || id == uuid.Nil {
		return uuid.Nil, err
	}

	rows, err := s.characterRepo.ListByIDs(ctx, []uuid.UUID{id})
	if err != nil {
		return uuid.Nil, err
	}
	if len(rows) == 0 || rows[0].IsOriginal {
		return uuid.Nil, nil
	}

	return id, nil
}

func (s *service) newCharacter(ctx context.Context, authorID uuid.UUID, categories storyCategories, req dto.NewFanficCharacter) (spec.FanficCharacterChoice, error) {
	if req.NewFandom != nil {
		if *req.NewFandom < 0 || *req.NewFandom >= len(categories.slots) {
			return spec.FanficCharacterChoice{}, ErrUnknownCategory
		}

		slot := categories.slots[*req.NewFandom]
		if slot.id == uuid.Nil {
			character, err := s.characters.CheckNew(ctx, authorID, &model.Category{Kind: model.CategoryKindMedia}, req.CreateCharacterRequest)
			if err != nil {
				return spec.FanficCharacterChoice{}, err
			}

			return spec.FanficCharacterChoice{New: &character, NewFandom: new(slot.created)}, nil
		}

		req.CategoryID = &slot.id
	}

	if req.CategoryID == nil {
		if len(categories.ids)+len(categories.newFandoms) > 0 {
			return spec.FanficCharacterChoice{}, ErrUnknownCategory
		}

		character, err := s.characters.CheckNew(ctx, authorID, nil, req.CreateCharacterRequest)
		if err != nil {
			return spec.FanficCharacterChoice{}, err
		}

		return spec.FanficCharacterChoice{New: &character}, nil
	}

	parent, ok := categories.rows[*req.CategoryID]
	if !ok || parent.MergedInto != nil {
		return spec.FanficCharacterChoice{}, ErrUnknownCategory
	}

	existing, err := s.existingCanon(ctx, parent, req.CreateCharacterRequest)
	if err != nil {
		return spec.FanficCharacterChoice{}, err
	}
	if existing != uuid.Nil {
		return spec.FanficCharacterChoice{CharacterID: existing}, nil
	}

	character, err := s.characters.CheckNew(ctx, authorID, &parent, req.CreateCharacterRequest)
	if err != nil {
		return spec.FanficCharacterChoice{}, err
	}

	return spec.FanficCharacterChoice{New: &character}, nil
}

func belongsIn(characterCategory *uuid.UUID, storyCategories []uuid.UUID) bool {
	if characterCategory == nil {
		return len(storyCategories) == 0
	}

	return slices.Contains(storyCategories, *characterCategory)
}

func (s *service) resolveCharacters(ctx context.Context, authorID uuid.UUID, kept keptChoices, categories storyCategories, raw []dto.FanficCharacterChoice) ([]spec.FanficCharacterChoice, []int, error) {
	if len(raw) > MaxCharacters {
		return nil, nil, ErrTooManyCharacters
	}
	if len(raw) == 0 {
		return nil, nil, nil
	}

	ids := make([]uuid.UUID, 0, len(raw))
	for _, c := range raw {
		if c.New == nil {
			ids = append(ids, c.ID)
		}
	}

	byID := map[uuid.UUID]model.CharacterSummary{}
	if len(ids) > 0 {
		rows, err := s.characterRepo.ListByIDs(ctx, ids)
		if err != nil {
			return nil, nil, err
		}

		for _, row := range rows {
			byID[row.ID] = row
		}
	}

	choices := make([]spec.FanficCharacterChoice, 0, len(raw))
	placed := make([]int, len(raw))
	at := map[uuid.UUID]int{}
	for i, c := range raw {
		if c.New != nil {
			choice, err := s.newCharacter(ctx, authorID, categories, *c.New)
			if err != nil {
				return nil, nil, err
			}

			if choice.CharacterID != uuid.Nil {
				if index, ok := at[choice.CharacterID]; ok {
					placed[i] = index
					continue
				}
				at[choice.CharacterID] = len(choices)
			}

			placed[i] = len(choices)
			choices = append(choices, choice)
			continue
		}

		row, ok := byID[c.ID]
		if !ok {
			return nil, nil, ErrUnknownCharacter
		}

		closed := row.IsOriginal && !row.IsOpen && row.Owner != nil && row.Owner.ID != authorID
		if closed && !kept.characters[row.ID] {
			return nil, nil, ErrClosedCharacter
		}

		target := row.ID
		if row.MergedInto != nil {
			target = *row.MergedInto
		}

		if row.MergedInto == nil && (!belongsIn(row.CategoryID, categories.ids) || (row.CategoryID == nil && len(categories.newFandoms) > 0)) {
			return nil, nil, ErrUnknownCharacter
		}

		if index, ok := at[target]; ok {
			placed[i] = index
			continue
		}
		at[target] = len(choices)

		placed[i] = len(choices)
		choices = append(choices, spec.FanficCharacterChoice{CharacterID: target})
	}

	return choices, placed, nil
}

func resolvePairings(raw []dto.FanficPairingChoice, placed []int) ([]spec.FanficPairingChoice, error) {
	if len(raw) > MaxPairings {
		return nil, ErrTooManyPairings
	}

	pairings := make([]spec.FanficPairingChoice, 0, len(raw))
	seen := map[string]bool{}
	for _, p := range raw {
		kind := model.PairingKind(p.Kind)
		if !kind.Known() {
			return nil, ErrInvalidPairing
		}

		members := make([]int, 0, len(p.Members))
		for _, member := range p.Members {
			if member < 0 || member >= len(placed) {
				return nil, ErrInvalidPairing
			}

			if !slices.Contains(members, placed[member]) {
				members = append(members, placed[member])
			}
		}

		if len(members) < 2 {
			return nil, ErrInvalidPairing
		}

		key := spec.PairingKey(kind, members)
		if seen[key] {
			return nil, ErrDuplicatePairing
		}
		seen[key] = true

		pairings = append(pairings, spec.FanficPairingChoice{Kind: kind, Side: p.Side, Members: members})
	}

	return pairings, nil
}

func (s *service) relations(ctx context.Context, authorID uuid.UUID, kept keptChoices, warnings, genres, tags []string, categoryIDs []uuid.UUID, newFandoms []dto.CreateCategoryRequest, characters []dto.FanficCharacterChoice, pairings []dto.FanficPairingChoice) (spec.FanficRelations, map[uuid.UUID]model.Category, error) {
	checkedWarnings, err := validateWarnings(warnings)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	checkedGenres, err := s.validateGenres(ctx, genres)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	checkedTags, err := s.validateTags(ctx, tags)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	categories, err := s.resolveCategories(ctx, authorID, kept, categoryIDs, newFandoms)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	resolvedCharacters, placed, err := s.resolveCharacters(ctx, authorID, kept, categories, characters)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	resolvedPairings, err := resolvePairings(pairings, placed)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	return spec.FanficRelations{
		Warnings:    checkedWarnings,
		Genres:      checkedGenres,
		Tags:        checkedTags,
		CategoryIDs: categories.ids,
		NewFandoms:  categories.newFandoms,
		Characters:  resolvedCharacters,
		Pairings:    resolvedPairings,
	}, categories.rows, nil
}

func (s *service) announceNewCharacters(ctx context.Context, authorID uuid.UUID, categoryRows map[uuid.UUID]model.Category, asked, saved []spec.FanficCharacterChoice) {
	for i, choice := range asked {
		if choice.New == nil || choice.New.CategoryID == nil {
			continue
		}

		parent, ok := categoryRows[*choice.New.CategoryID]
		if !ok || parent.Kind != model.CategoryKindUniverse {
			continue
		}

		s.subscriptions.CharacterAdded(ctx, subscription.UniverseRef{ID: parent.ID, OwnerID: authorID, Name: parent.Name}, saved[i].CharacterID, choice.New.Name)
	}
}

func relationsBefore(before model.FanficRelations) spec.FanficRelations {
	relations := spec.FanficRelations{
		CategoryIDs: make([]uuid.UUID, 0, len(before.Categories)),
		Characters:  make([]spec.FanficCharacterChoice, 0, len(before.Characters)),
	}

	for _, category := range before.Categories {
		relations.CategoryIDs = append(relations.CategoryIDs, category.ID)
	}

	at := make(map[uuid.UUID]int, len(before.Characters))
	for i, character := range before.Characters {
		at[character.ID] = i
		relations.Characters = append(relations.Characters, spec.FanficCharacterChoice{CharacterID: character.ID})
	}

	for _, pairing := range before.Pairings {
		members := make([]int, 0, len(pairing.CharacterIDs))
		for _, id := range pairing.CharacterIDs {
			if index, ok := at[id]; ok {
				members = append(members, index)
			}
		}

		relations.Pairings = append(relations.Pairings, spec.FanficPairingChoice{Kind: pairing.Kind, Side: pairing.Side, Members: members})
	}

	return relations
}

func keptFrom(before model.FanficRelations) keptChoices {
	kept := keptChoices{
		categories: make(map[uuid.UUID]bool, len(before.Categories)),
		characters: make(map[uuid.UUID]bool, len(before.Characters)),
	}

	for _, category := range before.Categories {
		kept.categories[category.ID] = true
	}

	for _, character := range before.Characters {
		kept.characters[character.ID] = true
	}

	return kept
}
