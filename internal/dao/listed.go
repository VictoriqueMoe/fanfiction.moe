package dao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	ListedDAO interface {
		SaveEntry(ctx context.Context, s spec.ExternalSavedEntry, tx ...*sql.Tx) error
		AddParent(ctx context.Context, s spec.ExternalParent, tx ...*sql.Tx) error
		ReplaceTitleCharacters(ctx context.Context, s spec.ExternalTitleCharacters, tx ...*sql.Tx) error
		ReplaceRelations(ctx context.Context, s spec.ExternalRelations, tx ...*sql.Tx) error
		ListFranchise(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) ([]*model.ExternalTitleRow, error)
		MarkFetched(ctx context.Context, s spec.ExternalFetched, tx ...*sql.Tx) error
		ListQueue(ctx context.Context, limit int, tx ...*sql.Tx) ([]model.ExternalRef, error)
		CountTitles(ctx context.Context, tx ...*sql.Tx) ([]model.ExternalTitleCounts, error)
		AnyQueued(ctx context.Context, mediaType string, tx ...*sql.Tx) (bool, error)
		ListUnfetched(ctx context.Context, kind model.ExternalKind, limit int, tx ...*sql.Tx) ([]model.ExternalRef, error)
		Queue(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) error
		GetTitle(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) (*model.ExternalTitleRow, error)
		LockTitle(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) (*model.ExternalTitleRow, error)
		FindTitleByName(ctx context.Context, name string, tx ...*sql.Tx) (*model.ExternalRef, error)
		FindUnlinkedTitleByName(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalRef, error)
		SetTitleCategory(ctx context.Context, s spec.ExternalTitleCategory, tx ...*sql.Tx) error
		ListUnlinked(ctx context.Context, tx ...*sql.Tx) ([]model.ExternalRef, error)
		LinkTitles(ctx context.Context, s spec.ExternalLink, tx ...*sql.Tx) error
		RepointTitles(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		AddWaiter(ctx context.Context, s spec.ExternalWaiter, tx ...*sql.Tx) error
		ListWaiters(ctx context.Context, refs []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error)
		TakeWaiters(ctx context.Context, refs []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error)
		FindFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalFandomRow, error)
		InsertFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (uuid.UUID, error)
		ReviewFandom(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		AddFandomAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error
		InsertCharacters(ctx context.Context, s spec.ExternalChain, tx ...*sql.Tx) error
		MapCharacters(ctx context.Context, s spec.ExternalChain, tx ...*sql.Tx) error
		ReviewCharacters(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) error
		AddCharacterAliases(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) error
	}

	listedDAO struct {
		db *sql.DB
	}

	listedTitleRow = sqlcgen.GetListedTitleRow
)

func positiveInt32(value int) sql.NullInt32 {
	return sql.NullInt32{Int32: int32(value), Valid: value > 0}
}

func chainArrays(refs []model.ExternalRef) ([]string, []string) {
	kinds := make([]string, 0, len(refs))
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		kinds = append(kinds, string(ref.Kind))
		ids = append(ids, ref.ExternalID)
	}

	return kinds, ids
}

func toExternalRefs[T sqlcgen.ListListedQueueRow | sqlcgen.ListListedUnfetchedRow | sqlcgen.ListUnlinkedListedTitlesRow](rows []T) []model.ExternalRef {
	refs := make([]model.ExternalRef, 0, len(rows))
	for _, row := range rows {
		ref := sqlcgen.ListListedQueueRow(row)
		refs = append(refs, model.ExternalRef{Kind: model.ExternalKind(ref.Kind), ExternalID: ref.ExternalID})
	}

	return refs
}

func toExternalTitle(row listedTitleRow) *model.ExternalTitleRow {
	title := &model.ExternalTitleRow{
		Kind:       model.ExternalKind(row.Kind),
		ExternalID: row.ExternalID,
		MediaType:  row.MediaType,
		Title:      row.Title,
		TitleEn:    row.TitleEn,
		TitleJa:    row.TitleJa,
		Synonyms:   row.Synonyms,
		Popularity: int(row.Popularity),
		Fetched:    row.FetchedAt.Valid,
		CategoryID: row.CategoryID,
		Linked:     row.Linked,
	}

	if row.StartYear.Valid {
		title.StartYear = new(int(row.StartYear.Int32))
	}

	if row.ParentKind.Valid && row.ParentExternalID.Valid {
		title.Parent = &model.ExternalRef{Kind: model.ExternalKind(row.ParentKind.String), ExternalID: row.ParentExternalID.String}
	}

	return title
}

func (r *listedDAO) SaveEntry(ctx context.Context, s spec.ExternalSavedEntry, tx ...*sql.Tx) error {
	entry := s.Entry
	params := sqlcgen.SaveListedEntryParams{
		Kind:       string(entry.Kind),
		ExternalID: entry.ExternalID,
		MediaType:  s.MediaType,
		Title:      entry.Title,
		TitleEn:    entry.TitleEn,
		TitleJa:    entry.TitleJa,
		Synonyms:   entry.Synonyms,
		Popularity: int32(entry.Popularity),
		StartYear:  positiveInt32(entry.StartYear),
		Airing:     entry.Airing,
	}
	if params.Synonyms == nil {
		params.Synonyms = []string{}
	}

	if entry.Parent != nil {
		params.ParentKind = sql.NullString{String: string(entry.Parent.Kind), Valid: true}
		params.ParentExternalID = sql.NullString{String: entry.Parent.ExternalID, Valid: true}
	}

	if err := genQueries(r.db, tx).SaveListedEntry(ctx, params); err != nil {
		return fmt.Errorf("save listed entry %s %s: %w", entry.Kind, entry.ExternalID, err)
	}

	return nil
}

func (r *listedDAO) AddParent(ctx context.Context, s spec.ExternalParent, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddListedParent(ctx, sqlcgen.AddListedParentParams{
		Kind:       string(s.Listing.Kind),
		ExternalID: s.Listing.ExternalID,
		MediaType:  s.MediaType,
		Title:      s.Listing.Title,
		TitleEn:    s.Listing.TitleEn,
		TitleJa:    s.Listing.TitleJa,
		StartYear:  positiveInt32(s.Listing.StartYear),
	}); err != nil {
		return fmt.Errorf("add listed parent %s %s: %w", s.Listing.Kind, s.Listing.ExternalID, err)
	}

	return nil
}

func (r *listedDAO) ReplaceTitleCharacters(ctx context.Context, s spec.ExternalTitleCharacters, tx ...*sql.Tx) error {
	queries := genQueries(r.db, tx)

	if err := queries.DeleteListedTitleCharacters(ctx, sqlcgen.DeleteListedTitleCharactersParams{Kind: string(s.Title.Kind), ExternalID: s.Title.ExternalID}); err != nil {
		return fmt.Errorf("clear listed title characters: %w", err)
	}

	if len(s.Characters) == 0 {
		return nil
	}

	params := sqlcgen.AddListedTitleCharactersParams{Kind: string(s.Title.Kind), ExternalID: s.Title.ExternalID}
	for _, character := range s.Characters {
		aliases := character.Aliases
		if aliases == nil {
			aliases = []string{}
		}

		encoded, err := json.Marshal(aliases)
		if err != nil {
			return fmt.Errorf("encode aliases of character %s %s: %w", character.Source, character.SourceID, err)
		}

		params.Sources = append(params.Sources, character.Source)
		params.SourceIds = append(params.SourceIds, character.SourceID)
		params.Names = append(params.Names, character.Name)
		params.Aliases = append(params.Aliases, string(encoded))
	}

	if err := queries.AddListedTitleCharacters(ctx, params); err != nil {
		return fmt.Errorf("add listed title characters: %w", err)
	}

	return nil
}

func (r *listedDAO) ReplaceRelations(ctx context.Context, s spec.ExternalRelations, tx ...*sql.Tx) error {
	queries := genQueries(r.db, tx)

	if err := queries.DeleteListedRelations(ctx, sqlcgen.DeleteListedRelationsParams{Kind: string(s.Title.Kind), ExternalID: s.Title.ExternalID}); err != nil {
		return fmt.Errorf("clear listed relations: %w", err)
	}

	if len(s.Related) == 0 {
		return nil
	}

	kinds, ids := chainArrays(s.Related)
	if err := queries.AddListedRelations(ctx, sqlcgen.AddListedRelationsParams{
		Kind:               string(s.Title.Kind),
		ExternalID:         s.Title.ExternalID,
		RelatedKinds:       kinds,
		RelatedExternalIds: ids,
	}); err != nil {
		return fmt.Errorf("add listed relations: %w", err)
	}

	return nil
}

func (r *listedDAO) ListFranchise(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) ([]*model.ExternalTitleRow, error) {
	rows, err := genQueries(r.db, tx).ListListedFranchise(ctx, sqlcgen.ListListedFranchiseParams{Kind: string(ref.Kind), ExternalID: ref.ExternalID})
	if err != nil {
		return nil, fmt.Errorf("list listed franchise: %w", err)
	}

	titles := make([]*model.ExternalTitleRow, 0, len(rows))
	for _, row := range rows {
		titles = append(titles, toExternalTitle(listedTitleRow(row)))
	}

	return titles, nil
}

func (r *listedDAO) MarkFetched(ctx context.Context, s spec.ExternalFetched, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkListedFetched(ctx, sqlcgen.MarkListedFetchedParams{Kind: string(s.Kind), ExternalIds: s.ExternalIDs}); err != nil {
		return fmt.Errorf("mark listed titles fetched: %w", err)
	}

	return nil
}

func (r *listedDAO) ListQueue(ctx context.Context, limit int, tx ...*sql.Tx) ([]model.ExternalRef, error) {
	rows, err := genQueries(r.db, tx).ListListedQueue(ctx, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("list listed queue: %w", err)
	}

	return toExternalRefs(rows), nil
}

func (r *listedDAO) CountTitles(ctx context.Context, tx ...*sql.Tx) ([]model.ExternalTitleCounts, error) {
	rows, err := genQueries(r.db, tx).CountListedTitles(ctx)
	if err != nil {
		return nil, fmt.Errorf("count listed titles: %w", err)
	}

	counts := make([]model.ExternalTitleCounts, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, model.ExternalTitleCounts{
			Kind:      model.ExternalKind(row.Kind),
			Fetched:   int(row.Fetched),
			Queued:    int(row.Queued),
			Unfetched: int(row.Unfetched),
		})
	}

	return counts, nil
}

func (r *listedDAO) AnyQueued(ctx context.Context, mediaType string, tx ...*sql.Tx) (bool, error) {
	queued, err := genQueries(r.db, tx).AnyListedQueued(ctx, mediaType)
	if err != nil {
		return false, fmt.Errorf("check queued %s titles: %w", mediaType, err)
	}

	return queued, nil
}

func (r *listedDAO) ListUnfetched(ctx context.Context, kind model.ExternalKind, limit int, tx ...*sql.Tx) ([]model.ExternalRef, error) {
	rows, err := genQueries(r.db, tx).ListListedUnfetched(ctx, sqlcgen.ListListedUnfetchedParams{Kind: string(kind), RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("list unfetched listed titles: %w", err)
	}

	return toExternalRefs(rows), nil
}

func (r *listedDAO) Queue(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).QueueListedTitle(ctx, sqlcgen.QueueListedTitleParams{Kind: string(ref.Kind), ExternalID: ref.ExternalID}); err != nil {
		return fmt.Errorf("queue listed title %s %s: %w", ref.Kind, ref.ExternalID, err)
	}

	return nil
}

func (r *listedDAO) GetTitle(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) (*model.ExternalTitleRow, error) {
	row, err := genQueries(r.db, tx).GetListedTitle(ctx, sqlcgen.GetListedTitleParams{Kind: string(ref.Kind), ExternalID: ref.ExternalID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get listed title: %w", err)
	}

	return toExternalTitle(row), nil
}

func (r *listedDAO) LockTitle(ctx context.Context, ref model.ExternalRef, tx ...*sql.Tx) (*model.ExternalTitleRow, error) {
	row, err := genQueries(r.db, tx).LockListedTitle(ctx, sqlcgen.LockListedTitleParams{Kind: string(ref.Kind), ExternalID: ref.ExternalID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lock listed title: %w", err)
	}

	return toExternalTitle(listedTitleRow(row)), nil
}

func (r *listedDAO) FindTitleByName(ctx context.Context, name string, tx ...*sql.Tx) (*model.ExternalRef, error) {
	row, err := genQueries(r.db, tx).FindListedTitleByName(ctx, name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find listed title by name: %w", err)
	}

	return &model.ExternalRef{Kind: model.ExternalKind(row.Kind), ExternalID: row.ExternalID}, nil
}

func (r *listedDAO) FindUnlinkedTitleByName(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalRef, error) {
	row, err := genQueries(r.db, tx).FindUnlinkedListedTitleByName(ctx, sqlcgen.FindUnlinkedListedTitleByNameParams{MediaType: s.MediaType, Name: s.Name})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find unlinked listed title by name: %w", err)
	}

	return &model.ExternalRef{Kind: model.ExternalKind(row.Kind), ExternalID: row.ExternalID}, nil
}

func (r *listedDAO) SetTitleCategory(ctx context.Context, s spec.ExternalTitleCategory, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).SetListedTitleCategory(ctx, sqlcgen.SetListedTitleCategoryParams{
		CategoryID: s.CategoryID,
		Kind:       string(s.Title.Kind),
		ExternalID: s.Title.ExternalID,
	}); err != nil {
		return fmt.Errorf("set listed title category: %w", err)
	}

	return nil
}

func (r *listedDAO) ListUnlinked(ctx context.Context, tx ...*sql.Tx) ([]model.ExternalRef, error) {
	rows, err := genQueries(r.db, tx).ListUnlinkedListedTitles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list unlinked listed titles: %w", err)
	}

	return toExternalRefs(rows), nil
}

func (r *listedDAO) LinkTitles(ctx context.Context, s spec.ExternalLink, tx ...*sql.Tx) error {
	kinds, ids := chainArrays(s.Chain.Titles)

	if err := genQueries(r.db, tx).LinkListedTitles(ctx, sqlcgen.LinkListedTitlesParams{CategoryID: s.Chain.CategoryID, Linked: s.Complete, Kinds: kinds, ExternalIds: ids}); err != nil {
		return fmt.Errorf("link listed titles: %w", err)
	}

	return nil
}

func (r *listedDAO) RepointTitles(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RepointListedTitles(ctx, sqlcgen.RepointListedTitlesParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("repoint listed titles: %w", err)
	}

	return nil
}

func (r *listedDAO) AddWaiter(ctx context.Context, s spec.ExternalWaiter, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddListedTitleWaiter(ctx, sqlcgen.AddListedTitleWaiterParams{
		Kind:       string(s.Title.Kind),
		ExternalID: s.Title.ExternalID,
		UserID:     s.UserID,
	}); err != nil {
		return fmt.Errorf("add listed title waiter: %w", err)
	}

	return nil
}

func (r *listedDAO) ListWaiters(ctx context.Context, refs []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error) {
	kinds, ids := chainArrays(refs)

	users, err := genQueries(r.db, tx).ListListedTitleWaiters(ctx, sqlcgen.ListListedTitleWaitersParams{Kinds: kinds, ExternalIds: ids})
	if err != nil {
		return nil, fmt.Errorf("list listed title waiters: %w", err)
	}

	return users, nil
}

func (r *listedDAO) TakeWaiters(ctx context.Context, refs []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error) {
	kinds, ids := chainArrays(refs)

	users, err := genQueries(r.db, tx).TakeListedTitleWaiters(ctx, sqlcgen.TakeListedTitleWaitersParams{Kinds: kinds, ExternalIds: ids})
	if err != nil {
		return nil, fmt.Errorf("take listed title waiters: %w", err)
	}

	return users, nil
}

func (r *listedDAO) FindFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalFandomRow, error) {
	row, err := genQueries(r.db, tx).FindListedFandom(ctx, sqlcgen.FindListedFandomParams{MediaType: s.MediaType, Name: s.Name})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find listed fandom: %w", err)
	}

	return &model.ExternalFandomRow{ID: row.ID, FromExternal: row.FromExternal}, nil
}

func (r *listedDAO) InsertFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).InsertListedFandom(ctx, sqlcgen.InsertListedFandomParams{MediaType: s.MediaType, Name: s.Name})
	if isUniqueViolation(err) {
		return uuid.Nil, fmt.Errorf("insert listed fandom %q: %w", s.Name, daoerr.ErrConflict)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert listed fandom: %w", err)
	}

	return id, nil
}

func (r *listedDAO) ReviewFandom(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).ReviewListedFandom(ctx, id); err != nil {
		return fmt.Errorf("review listed fandom: %w", err)
	}

	return nil
}

func (r *listedDAO) AddFandomAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error {
	if len(s.Aliases) == 0 {
		return nil
	}

	if err := genQueries(r.db, tx).AddListedFandomAliases(ctx, sqlcgen.AddListedFandomAliasesParams{CategoryID: s.CategoryID, Aliases: s.Aliases}); err != nil {
		return fmt.Errorf("add listed fandom aliases: %w", err)
	}

	return nil
}

func (r *listedDAO) InsertCharacters(ctx context.Context, s spec.ExternalChain, tx ...*sql.Tx) error {
	kinds, ids := chainArrays(s.Titles)

	if err := genQueries(r.db, tx).InsertListedCharacters(ctx, sqlcgen.InsertListedCharactersParams{CategoryID: s.CategoryID, Kinds: kinds, ExternalIds: ids}); err != nil {
		return fmt.Errorf("insert listed characters: %w", err)
	}

	return nil
}

func (r *listedDAO) MapCharacters(ctx context.Context, s spec.ExternalChain, tx ...*sql.Tx) error {
	kinds, ids := chainArrays(s.Titles)

	if err := genQueries(r.db, tx).MapListedCharacters(ctx, sqlcgen.MapListedCharactersParams{CategoryID: s.CategoryID, Kinds: kinds, ExternalIds: ids}); err != nil {
		return fmt.Errorf("map listed characters: %w", err)
	}

	return nil
}

func (r *listedDAO) ReviewCharacters(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) error {
	kinds, ids := chainArrays(titles)

	if err := genQueries(r.db, tx).ReviewListedCharacters(ctx, sqlcgen.ReviewListedCharactersParams{Kinds: kinds, ExternalIds: ids}); err != nil {
		return fmt.Errorf("review listed characters: %w", err)
	}

	return nil
}

func (r *listedDAO) AddCharacterAliases(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) error {
	kinds, ids := chainArrays(titles)

	if err := genQueries(r.db, tx).AddListedCharacterAliases(ctx, sqlcgen.AddListedCharacterAliasesParams{Kinds: kinds, ExternalIds: ids}); err != nil {
		return fmt.Errorf("add listed character aliases: %w", err)
	}

	return nil
}
