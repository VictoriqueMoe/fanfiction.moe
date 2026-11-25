package dao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/dynamicsql"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	CharacterDAO interface {
		ListByCategories(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error)
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Character, error)
		ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error)
		ListWithoutCategory(ctx context.Context, ownerID uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error)
		Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error)
		NameTaken(ctx context.Context, categoryID uuid.UUID, name string, tx ...*sql.Tx) (bool, error)
		Create(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error)
		FindByName(ctx context.Context, s spec.CharacterNameLookup, tx ...*sql.Tx) (uuid.UUID, error)
		InsertListed(ctx context.Context, s spec.ExternalChain, tx ...*sql.Tx) ([]uuid.UUID, error)
		ReviewListed(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error)
		SaveListedDetails(ctx context.Context, s spec.ExternalCharacterDetailsSave, tx ...*sql.Tx) error
		AddListedAliases(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error)
		FindOrCreatePairing(ctx context.Context, s spec.Pairing, tx ...*sql.Tx) (uuid.UUID, error)
		GetPairing(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Pairing, error)
		ListPairingsFor(ctx context.Context, pairs []spec.Pairing, tx ...*sql.Tx) ([]model.Pairing, error)
		UpdateProfile(ctx context.Context, s spec.CharacterProfile, tx ...*sql.Tx) error
		SetImage(ctx context.Context, s spec.CharacterImage, tx ...*sql.Tx) error
		ListRelatedTo(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		DeleteRelationships(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		ReduceToName(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		AddRelationship(ctx context.Context, characterID uuid.UUID, s spec.CharacterRelationship, tx ...*sql.Tx) error
		ListNameClashes(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) ([]spec.CharacterMerge, error)
		MoveAllToCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		MoveListedToCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) ([]uuid.UUID, error)
		AddAlias(ctx context.Context, characterID uuid.UUID, alias string, tx ...*sql.Tx) error
		MoveAliases(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		AddMergedPairings(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		DeletePairingsFor(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error
		MarkMerged(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		ListUnreviewed(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCharacter, int, error)
		ListSimilar(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarName, error)
		ListLikelyMatches(ctx context.Context, s spec.LikelyMatches, tx ...*sql.Tx) (map[uuid.UUID][]uuid.UUID, error)
		Approve(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		UpdateName(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) (bool, error)
		Move(ctx context.Context, s spec.CharacterMove, tx ...*sql.Tx) (bool, error)
		MakeCanon(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		MarkFanMade(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		MakeOriginal(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*uuid.UUID, error)
		Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		InStories(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		DeleteUnused(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		ListMergedInto(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error)
		ListOfUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error)
		ListPairings(ctx context.Context, s spec.CharacterPairingPage, tx ...*sql.Tx) ([]model.CharacterPairing, error)
		CountPairings(ctx context.Context, s spec.CharacterPairingPage, tx ...*sql.Tx) (int, error)
	}

	characterDAO struct {
		db *sql.DB
	}

	characterJoinRow = sqlcgen.ListCharactersByIDsRow

	pairingRow = sqlcgen.GetPairingRow
)

func toPairing(row pairingRow) model.Pairing {
	return model.Pairing{
		ID:     row.ID,
		Kind:   model.PairingKind(row.Kind),
		First:  model.PairingMember{CharacterID: row.FirstCharacterID, Name: row.FirstName, OwnerID: row.FirstOwnerID},
		Second: model.PairingMember{CharacterID: row.SecondCharacterID, Name: row.SecondName, OwnerID: row.SecondOwnerID},
	}
}

func characterOwner(id *uuid.UUID, username string) *model.UserSummary {
	if id == nil {
		return nil
	}

	return &model.UserSummary{ID: *id, Username: username}
}

func toCharacterSummary(row characterJoinRow) model.CharacterSummary {
	return model.CharacterSummary{
		ID:          row.ID,
		CategoryID:  row.CategoryID,
		Name:        row.Name,
		Status:      row.Status,
		MergedInto:  row.MergedInto,
		IsOriginal:  row.IsOriginal,
		FanMade:     row.FanMade,
		IsOpen:      row.IsOpen,
		Description: row.Description,
		Owner:       characterOwner(row.OwnerID, row.OwnerUsername),
		Image:       model.Image{URL: row.ImageUrl, ThumbnailURL: row.ImageThumbnailUrl},
	}
}

func (r *characterDAO) ListByCategories(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error) {
	if len(categoryIDs) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).ListCharactersByCategory(ctx, categoryIDs)
	if err != nil {
		return nil, fmt.Errorf("list characters: %w", err)
	}

	characters := make([]model.CharacterSummary, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, model.CharacterSummary{
			ID:          row.ID,
			CategoryID:  row.CategoryID,
			Name:        row.Name,
			Status:      row.Status,
			IsOriginal:  row.IsOriginal,
			FanMade:     row.FanMade,
			IsOpen:      row.IsOpen,
			Description: row.Description,
			Owner:       characterOwner(row.OwnerID, row.OwnerUsername),
			Image:       model.Image{URL: row.ImageUrl, ThumbnailURL: row.ImageThumbnailUrl},
		})
	}

	return characters, nil
}

func (r *characterDAO) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Character, error) {
	row, err := genQueries(r.db, tx).GetCharacter(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get character: %w", err)
	}

	var relationships []model.CharacterRelationship
	if err := json.Unmarshal(row.Relationships, &relationships); err != nil {
		return nil, fmt.Errorf("read relationships of character %s: %w", id, err)
	}

	return &model.Character{
		ID:              row.ID,
		CategoryID:      row.CategoryID,
		Name:            row.Name,
		Status:          row.Status,
		MergedInto:      row.MergedInto,
		IsOriginal:      row.IsOriginal,
		FanMade:         row.FanMade,
		IsOpen:          row.IsOpen,
		Description:     row.Description,
		Owner:           characterOwner(row.OwnerID, row.OwnerUsername),
		Image:           model.Image{URL: row.ImageUrl, ThumbnailURL: row.ImageThumbnailUrl},
		Backstory:       row.Backstory,
		ImageCredit:     row.ImageCredit,
		ImageSourceURL:  row.ImageSourceUrl,
		Aliases:         row.Aliases,
		Relationships:   relationships,
		UniverseOwnerID: row.UniverseOwnerID,
	}, nil
}

func (r *characterDAO) ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).ListCharactersByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list characters by id: %w", err)
	}

	characters := make([]model.CharacterSummary, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, toCharacterSummary(row))
	}

	return characters, nil
}

func (r *characterDAO) Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error) {
	aliases := map[uuid.UUID][]string{}
	if len(ids) == 0 {
		return aliases, nil
	}

	rows, err := genQueries(r.db, tx).ListCharacterAliases(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list character aliases: %w", err)
	}

	for _, row := range rows {
		aliases[row.CharacterID] = append(aliases[row.CharacterID], row.Alias)
	}

	return aliases, nil
}

func (r *characterDAO) NameTaken(ctx context.Context, categoryID uuid.UUID, name string, tx ...*sql.Tx) (bool, error) {
	taken, err := genQueries(r.db, tx).CharacterNameTaken(ctx, sqlcgen.CharacterNameTakenParams{CategoryID: &categoryID, Name: name})
	if err != nil {
		return false, fmt.Errorf("character name taken: %w", err)
	}

	return taken, nil
}

func (r *characterDAO) Create(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateCharacter(ctx, sqlcgen.CreateCharacterParams{
		CategoryID: s.CategoryID,
		Name:       s.Name,
		IsOriginal: s.IsOriginal,
		OwnerID:    s.OwnerID,
		Status:     s.Status,
		CreatedBy:  &s.CreatedBy,
	})
	if isUniqueViolation(err) {
		return uuid.Nil, fmt.Errorf("create character %q: %w", s.Name, daoerr.ErrConflict)
	}
	if isForeignKeyViolation(err) {
		return uuid.Nil, fmt.Errorf("create character in category %s: %w", s.CategoryID, daoerr.ErrNotFound)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("create character: %w", err)
	}

	return id, nil
}

func (r *characterDAO) FindByName(ctx context.Context, s spec.CharacterNameLookup, tx ...*sql.Tx) (uuid.UUID, error) {
	if len(s.CategoryIDs) == 0 && s.OwnerID == nil {
		return uuid.Nil, nil
	}

	id, err := genQueries(r.db, tx).FindCharacterByName(ctx, sqlcgen.FindCharacterByNameParams{CategoryIds: s.CategoryIDs, OwnerID: s.OwnerID, Name: s.Name})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("find character by name: %w", err)
	}

	return id, nil
}

func (r *characterDAO) InsertListed(ctx context.Context, s spec.ExternalChain, tx ...*sql.Tx) ([]uuid.UUID, error) {
	kinds, ids := chainArrays(s.Titles)

	inserted, err := genQueries(r.db, tx).InsertListedCharacters(ctx, sqlcgen.InsertListedCharactersParams{CategoryID: s.CategoryID, Kinds: kinds, ExternalIds: ids})
	if err != nil {
		return nil, fmt.Errorf("insert listed characters: %w", err)
	}

	return inserted, nil
}

func (r *characterDAO) ReviewListed(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error) {
	kinds, ids := chainArrays(titles)

	reviewed, err := genQueries(r.db, tx).ReviewListedCharacters(ctx, sqlcgen.ReviewListedCharactersParams{Kinds: kinds, ExternalIds: ids})
	if err != nil {
		return nil, fmt.Errorf("review listed characters: %w", err)
	}

	return reviewed, nil
}

func (r *characterDAO) SaveListedDetails(ctx context.Context, s spec.ExternalCharacterDetailsSave, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).SaveListedCharacterDetails(ctx, sqlcgen.SaveListedCharacterDetailsParams{
		Description:    s.Description,
		Backstory:      s.Backstory,
		ImageUrl:       s.ImageURL,
		ImageCredit:    s.ImageCredit,
		ImageSourceUrl: s.ImageSourceURL,
		CharacterID:    s.CharacterID,
	}); err != nil {
		return fmt.Errorf("save details of character %s: %w", s.CharacterID, err)
	}

	return nil
}

func (r *characterDAO) AddListedAliases(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error) {
	kinds, ids := chainArrays(titles)

	changed, err := genQueries(r.db, tx).AddListedCharacterAliases(ctx, sqlcgen.AddListedCharacterAliasesParams{Kinds: kinds, ExternalIds: ids})
	if err != nil {
		return nil, fmt.Errorf("add listed character aliases: %w", err)
	}

	return changed, nil
}

func (r *characterDAO) FindOrCreatePairing(ctx context.Context, s spec.Pairing, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).FindOrCreatePairing(ctx, sqlcgen.FindOrCreatePairingParams{
		FirstCharacterID:  s.FirstCharacterID,
		SecondCharacterID: s.SecondCharacterID,
		Kind:              string(s.Kind),
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("find or create pairing: %w", err)
	}

	return id, nil
}

func (r *characterDAO) GetPairing(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Pairing, error) {
	row, err := genQueries(r.db, tx).GetPairing(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pairing: %w", err)
	}

	return new(toPairing(row)), nil
}

func (r *characterDAO) ListPairingsFor(ctx context.Context, pairs []spec.Pairing, tx ...*sql.Tx) ([]model.Pairing, error) {
	params := sqlcgen.ListPairingsForParams{
		Firsts:  make([]uuid.UUID, 0, len(pairs)),
		Seconds: make([]uuid.UUID, 0, len(pairs)),
		Kinds:   make([]string, 0, len(pairs)),
	}
	for _, pair := range pairs {
		params.Firsts = append(params.Firsts, pair.FirstCharacterID)
		params.Seconds = append(params.Seconds, pair.SecondCharacterID)
		params.Kinds = append(params.Kinds, string(pair.Kind))
	}

	rows, err := genQueries(r.db, tx).ListPairingsFor(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list pairings: %w", err)
	}

	pairings := make([]model.Pairing, 0, len(rows))
	for _, row := range rows {
		pairings = append(pairings, toPairing(pairingRow(row)))
	}

	return pairings, nil
}

func (r *characterDAO) UpdateProfile(ctx context.Context, s spec.CharacterProfile, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateCharacterProfile(ctx, sqlcgen.UpdateCharacterProfileParams{
		ID:          s.ID,
		Name:        s.Name,
		Description: s.Description,
		Backstory:   s.Backstory,
		IsOpen:      s.IsOpen,
	})
	if err != nil {
		return fmt.Errorf("update character profile: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update character profile %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *characterDAO) SetImage(ctx context.Context, s spec.CharacterImage, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetCharacterImage(ctx, sqlcgen.SetCharacterImageParams{ID: s.ID, ImageUrl: s.ImageURL, ImageThumbnailUrl: s.ThumbnailURL})
	if err != nil {
		return fmt.Errorf("set character picture: %w", err)
	}

	return nil
}

func (r *characterDAO) ListRelatedTo(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	related, err := genQueries(r.db, tx).ListCharactersRelatedTo(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list characters related to others: %w", err)
	}

	return related, nil
}

func (r *characterDAO) DeleteRelationships(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	related, err := genQueries(r.db, tx).DeleteCharacterRelationships(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("clear character relationships: %w", err)
	}

	return related, nil
}

func (r *characterDAO) ReduceToName(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).ReduceCharacterToName(ctx, id); err != nil {
		return fmt.Errorf("reduce character %s to its name: %w", id, err)
	}

	return nil
}

func (r *characterDAO) AddRelationship(ctx context.Context, characterID uuid.UUID, s spec.CharacterRelationship, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).AddCharacterRelationship(ctx, sqlcgen.AddCharacterRelationshipParams{
		CharacterID: characterID,
		RelatedID:   s.RelatedID,
		Label:       s.Label,
	})
	if err != nil {
		return fmt.Errorf("add character relationship: %w", err)
	}

	return nil
}

func (r *characterDAO) ListNameClashes(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) ([]spec.CharacterMerge, error) {
	rows, err := genQueries(r.db, tx).ListCharacterNameClashes(ctx, sqlcgen.ListCharacterNameClashesParams{
		TargetCategoryID: &s.TargetID,
		SourceCategoryID: &s.SourceID,
	})
	if err != nil {
		return nil, fmt.Errorf("list character name clashes: %w", err)
	}

	clashes := make([]spec.CharacterMerge, 0, len(rows))
	for _, row := range rows {
		clashes = append(clashes, spec.CharacterMerge(row))
	}

	return clashes, nil
}

func (r *characterDAO) MoveListedToCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) ([]uuid.UUID, error) {
	moved, err := genQueries(r.db, tx).MoveListedCharactersToCategory(ctx, sqlcgen.MoveListedCharactersToCategoryParams{
		TargetCategoryID: s.TargetID,
		SourceCategoryID: s.SourceID,
	})
	if err != nil {
		return nil, fmt.Errorf("move listed characters: %w", err)
	}

	return moved, nil
}

func (r *characterDAO) MoveAllToCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MoveCharactersToCategory(ctx, sqlcgen.MoveCharactersToCategoryParams{
		TargetCategoryID: &s.TargetID,
		SourceCategoryID: &s.SourceID,
	}); err != nil {
		return fmt.Errorf("move characters: %w", err)
	}

	return nil
}

func (r *characterDAO) AddAlias(ctx context.Context, characterID uuid.UUID, alias string, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddCharacterAlias(ctx, sqlcgen.AddCharacterAliasParams{CharacterID: characterID, Alias: alias}); err != nil {
		return fmt.Errorf("add alias to character %s: %w", characterID, err)
	}

	return nil
}

func (r *characterDAO) MoveAliases(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MoveCharacterAliases(ctx, sqlcgen.MoveCharacterAliasesParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("move character aliases: %w", err)
	}

	return nil
}

func (r *characterDAO) AddMergedPairings(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddMergedPairings(ctx, sqlcgen.AddMergedPairingsParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("add merged pairings: %w", err)
	}

	return nil
}

func (r *characterDAO) DeletePairingsFor(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeletePairingsFor(ctx, characterID); err != nil {
		return fmt.Errorf("drop pairings of character %s: %w", characterID, err)
	}

	return nil
}

func (r *characterDAO) MarkMerged(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkCharacterMerged(ctx, sqlcgen.MarkCharacterMergedParams{TargetID: &s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("mark character merged: %w", err)
	}

	return nil
}

func (r *characterDAO) ListUnreviewed(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCharacter, int, error) {
	queries := genQueries(r.db, tx)

	prefix := dynamicsql.PrefixQuery(s.Search)

	total, err := queries.CountUnreviewedCharacters(ctx, sqlcgen.CountUnreviewedCharactersParams{Search: s.Search, SearchPrefix: prefix})
	if err != nil {
		return nil, 0, fmt.Errorf("count unreviewed characters: %w", err)
	}

	rows, err := queries.ListUnreviewedCharacters(ctx, sqlcgen.ListUnreviewedCharactersParams{Search: s.Search, SearchPrefix: prefix, RowLimit: int32(s.Limit), RowOffset: int32(s.Offset)})
	if err != nil {
		return nil, 0, fmt.Errorf("list unreviewed characters: %w", err)
	}

	out := make([]model.WranglingCharacter, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.WranglingCharacter{
			ID:                row.ID,
			Name:              row.Name,
			CategoryID:        row.CategoryID,
			CategoryName:      row.CategoryName,
			CreatedAt:         row.CreatedAt,
			CreatedByUsername: row.CreatedByUsername,
			StoryCount:        int(row.StoryCount),
		})
	}

	return out, int(total), nil
}

func (r *characterDAO) ListSimilar(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarName, error) {
	if len(ids) == 0 {
		return map[uuid.UUID][]model.SimilarName{}, nil
	}

	rows, err := genQueries(r.db, tx).ListSimilarCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list similar characters: %w", err)
	}

	similar := make(map[uuid.UUID][]model.SimilarName, len(ids))
	for _, row := range rows {
		similar[row.SourceID] = append(similar[row.SourceID], model.SimilarName{ID: row.ID, Name: row.Name})
	}

	return similar, nil
}

func (r *characterDAO) ListLikelyMatches(ctx context.Context, s spec.LikelyMatches, tx ...*sql.Tx) (map[uuid.UUID][]uuid.UUID, error) {
	if len(s.CharacterIDs) == 0 {
		return map[uuid.UUID][]uuid.UUID{}, nil
	}

	rows, err := genQueries(r.db, tx).ListLikelyMatches(ctx, sqlcgen.ListLikelyMatchesParams{CategoryID: s.CategoryID, Ids: s.CharacterIDs})
	if err != nil {
		return nil, fmt.Errorf("list likely matches in category %s: %w", s.CategoryID, err)
	}

	likely := make(map[uuid.UUID][]uuid.UUID, len(s.CharacterIDs))
	for _, row := range rows {
		likely[row.SourceID] = append(likely[row.SourceID], row.ID)
	}

	return likely, nil
}

func (r *characterDAO) Approve(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).ApproveCharacter(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approve character: %w", err)
	}

	return changed > 0, nil
}

func (r *characterDAO) UpdateName(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).RenameCharacter(ctx, sqlcgen.RenameCharacterParams{Name: s.Name, ID: s.ID})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("rename character: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("rename character: %w", err)
	}

	return changed > 0, nil
}

func (r *characterDAO) Move(ctx context.Context, s spec.CharacterMove, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).MoveCharacter(ctx, sqlcgen.MoveCharacterParams{CategoryID: &s.CategoryID, ID: s.ID})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("move character: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("move character: %w", err)
	}

	return changed > 0, nil
}

func (r *characterDAO) MakeCanon(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).MakeCharacterCanon(ctx, id)
	if isUniqueViolation(err) {
		return false, fmt.Errorf("make character %s canon: %w", id, daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("make character %s canon: %w", id, err)
	}

	return changed > 0, nil
}

func (r *characterDAO) MarkFanMade(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).MarkCharacterFanMade(ctx, id)
	if err != nil {
		return false, fmt.Errorf("mark character %s fan-made: %w", id, err)
	}

	return changed > 0, nil
}

func (r *characterDAO) MakeOriginal(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*uuid.UUID, error) {
	owner, err := genQueries(r.db, tx).MakeCharacterOriginal(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("make character %s original: %w", id, err)
	}

	return owner, nil
}

func (r *characterDAO) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteCharacter(ctx, id); err != nil {
		return fmt.Errorf("delete character %s: %w", id, err)
	}

	return nil
}

func (r *characterDAO) InStories(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	listed, err := genQueries(r.db, tx).CharacterInStories(ctx, id)
	if err != nil {
		return false, fmt.Errorf("check the stories of character %s: %w", id, err)
	}

	return listed, nil
}

func (r *characterDAO) DeleteUnused(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	deleted, err := genQueries(r.db, tx).DeleteUnusedCharacter(ctx, id)
	if err != nil {
		return false, fmt.Errorf("delete unused character %s: %w", id, err)
	}

	return deleted > 0, nil
}

func (r *characterDAO) ListMergedInto(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error) {
	rows, err := genQueries(r.db, tx).ListCharactersMergedInto(ctx, &id)
	if err != nil {
		return nil, fmt.Errorf("list characters merged into %s: %w", id, err)
	}

	characters := make([]model.CharacterSummary, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, toCharacterSummary(characterJoinRow(row)))
	}

	return characters, nil
}

func (r *characterDAO) ListWithoutCategory(ctx context.Context, ownerID uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error) {
	rows, err := genQueries(r.db, tx).ListCharactersWithoutCategory(ctx, &ownerID)
	if err != nil {
		return nil, fmt.Errorf("list characters of %s without a fandom: %w", ownerID, err)
	}

	characters := make([]model.CharacterSummary, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, toCharacterSummary(characterJoinRow(row)))
	}

	return characters, nil
}

func (r *characterDAO) ListOfUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error) {
	rows, err := genQueries(r.db, tx).ListCharactersOfUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list characters of user %s: %w", userID, err)
	}

	characters := make([]model.CharacterSummary, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, toCharacterSummary(characterJoinRow(row)))
	}

	return characters, nil
}

func (r *characterDAO) ListPairings(ctx context.Context, s spec.CharacterPairingPage, tx ...*sql.Tx) ([]model.CharacterPairing, error) {
	rows, err := genQueries(r.db, tx).ListCharacterPairings(ctx, sqlcgen.ListCharacterPairingsParams{
		CharacterID:  s.CharacterID,
		Reader:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		RowLimit:     int32(s.Limit),
		RowOffset:    int32(s.Offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list character pairings: %w", err)
	}

	pairings := make([]model.CharacterPairing, 0, len(rows))
	for _, row := range rows {
		pairings = append(pairings, model.CharacterPairing{
			PartnerID:   row.PartnerID,
			PartnerName: row.PartnerName,
			Kind:        model.PairingKind(row.Kind),
			StoryCount:  int(row.StoryCount),
			HiddenCount: int(row.HiddenCount),
		})
	}

	return pairings, nil
}

func (r *characterDAO) CountPairings(ctx context.Context, s spec.CharacterPairingPage, tx ...*sql.Tx) (int, error) {
	total, err := genQueries(r.db, tx).CountCharacterPairings(ctx, sqlcgen.CountCharacterPairingsParams{
		CharacterID:  s.CharacterID,
		Reader:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
	})
	if err != nil {
		return 0, fmt.Errorf("count character pairings: %w", err)
	}

	return int(total), nil
}
