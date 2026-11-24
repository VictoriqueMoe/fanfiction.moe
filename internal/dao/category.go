package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dao/dynamicsql"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	CategoryDAO interface {
		CountSitemap(ctx context.Context, tx ...*sql.Tx) (int, error)
		ListSitemap(ctx context.Context, limit, offset int, tx ...*sql.Tx) ([]model.SitemapCategory, error)
		ListMediaTypes(ctx context.Context, s spec.CatalogueCounts, tx ...*sql.Tx) ([]model.MediaType, error)
		CountUniverses(ctx context.Context, s spec.CatalogueCounts, tx ...*sql.Tx) (model.MediaType, error)
		CountWithoutFandom(ctx context.Context, s spec.CatalogueCounts, tx ...*sql.Tx) (model.MediaType, error)
		GetMediaType(ctx context.Context, slug string, tx ...*sql.Tx) (*model.MediaType, error)
		ListByMediaType(ctx context.Context, s spec.MediaCategoryListing, tx ...*sql.Tx) ([]model.CategorySummary, int, error)
		GetMediaTypeTotals(ctx context.Context, s spec.MediaTypeTotalsLookup, tx ...*sql.Tx) (*model.MediaType, error)
		LockForCounting(ctx context.Context, s spec.CountLocks, tx ...*sql.Tx) error
		GetStoryCounts(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CategoryStoryCounts, error)
		ListVisibleStoryCounts(ctx context.Context, s spec.VisibleStoriesLookup, tx ...*sql.Tx) (map[uuid.UUID]model.VisibleStories, error)
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Category, error)
		ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.Category, error)
		ListWrittenBy(ctx context.Context, s spec.CategoriesWrittenBy, tx ...*sql.Tx) ([]model.Category, error)
		Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error)
		MediaNameTaken(ctx context.Context, mediaType, name string, tx ...*sql.Tx) (bool, error)
		CreateMedia(ctx context.Context, s spec.NewMediaCategory, tx ...*sql.Tx) (uuid.UUID, error)
		CreateUniverse(ctx context.Context, s spec.NewUniverse, tx ...*sql.Tx) (uuid.UUID, error)
		ListUniversesByOwner(ctx context.Context, s spec.UniversesOfOwner, tx ...*sql.Tx) ([]model.FanficCategory, error)
		MarkUniverseDeleted(ctx context.Context, s spec.UniverseDelete, tx ...*sql.Tx) error
		DeleteUniversesOfOwner(ctx context.Context, ownerID uuid.UUID, tx ...*sql.Tx) error
		FindMediaByName(ctx context.Context, s spec.CategoryNameLookup, tx ...*sql.Tx) (uuid.UUID, error)
		FindListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalFandom, error)
		ListHandAddedFandoms(ctx context.Context, names []string, tx ...*sql.Tx) ([]uuid.UUID, error)
		ListFoldableFandoms(ctx context.Context, tx ...*sql.Tx) ([]spec.CategoryMerge, error)
		InsertListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (uuid.UUID, error)
		AddListedAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error
		MoveListedAliases(ctx context.Context, s spec.FandomAliasMove, tx ...*sql.Tx) error
		UpdateUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		UpdateUniverseCover(ctx context.Context, s spec.UniverseCoverUpdate, tx ...*sql.Tx) error
		RenameUniverse(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		ListUniverses(ctx context.Context, s spec.UniversePage, tx ...*sql.Tx) ([]model.UniverseSummary, int, error)
		AddAlias(ctx context.Context, categoryID uuid.UUID, alias string, tx ...*sql.Tx) error
		MoveAliases(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		ListMergedInto(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		MarkMerged(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		ListUnreviewedMedia(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategory, int, error)
		ListSimilarMedia(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarName, error)
		ApproveMedia(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		UpdateMediaName(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) (bool, error)
		SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error)
		Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
	}

	categoryDAO struct {
		db *sql.DB
	}

	categoryJoinRow = sqlcgen.GetCategoryRow
)

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	return new(value.String)
}

func categoryUniverse(row categoryJoinRow) *model.CategoryUniverse {
	if row.UniverseID == nil || row.UniverseOwnerID == nil {
		return nil
	}

	return &model.CategoryUniverse{
		ID:           *row.UniverseID,
		Owner:        model.UserSummary{ID: *row.UniverseOwnerID, Username: row.UniverseOwnerUsername},
		Overview:     row.UniverseOverview,
		Tagline:      row.UniverseTagline,
		Cover:        model.Image{URL: row.UniverseCoverImageUrl},
		CoverCaption: row.UniverseCoverCaption,
		IsOpen:       row.UniverseIsOpen,
		Deleted:      row.UniverseDeleted,
	}
}

func toCategoryRow(row categoryJoinRow) model.Category {
	return model.Category{
		ID:              row.ID,
		Kind:            row.Kind,
		MediaType:       nullString(row.MediaType),
		Name:            row.Name,
		Aliases:         row.Aliases,
		Status:          row.Status,
		MergedInto:      row.MergedInto,
		Universe:        categoryUniverse(row),
		FromExternal:    row.FromExternal,
		ExternalLoading: row.ExternalLoading,
	}
}

func (r *categoryDAO) ListMediaTypes(ctx context.Context, s spec.CatalogueCounts, tx ...*sql.Tx) ([]model.MediaType, error) {
	rows, err := genQueries(r.db, tx).ListMediaTypes(ctx, sqlcgen.ListMediaTypesParams{
		SignedIn:    s.Reader.SignedIn(),
		Reader:      s.Reader.ID,
		HidesMature: s.Reader.HidesMature,
		Languages:   orEmpty(s.Reader.Languages),
		Blocked:     orEmpty(s.ExcludeUserIDs),
	})
	if err != nil {
		return nil, fmt.Errorf("list media types: %w", err)
	}

	types := make([]model.MediaType, 0, len(rows))
	for _, row := range rows {
		types = append(types, model.MediaType{
			Slug:          row.Slug,
			Name:          row.Name,
			CategoryCount: int(row.CategoryCount),
			StoryCount:    int(row.StoryCount),
			HiddenCount:   int(row.HiddenCount),
		})
	}

	return types, nil
}

func (r *categoryDAO) countCatalogueScope(ctx context.Context, scope string, s spec.CatalogueCounts, tx []*sql.Tx) (model.MediaType, error) {
	row, err := genQueries(r.db, tx).CountCatalogueScope(ctx, sqlcgen.CountCatalogueScopeParams{
		SignedIn:    s.Reader.SignedIn(),
		Scope:       scope,
		Reader:      s.Reader.ID,
		HidesMature: s.Reader.HidesMature,
		Languages:   orEmpty(s.Reader.Languages),
		Blocked:     orEmpty(s.ExcludeUserIDs),
	})
	if err != nil {
		return model.MediaType{}, fmt.Errorf("count catalogue %s: %w", scope, err)
	}

	return model.MediaType{CategoryCount: int(row.CategoryCount), StoryCount: int(row.StoryCount), HiddenCount: int(row.HiddenCount)}, nil
}

func (r *categoryDAO) CountUniverses(ctx context.Context, s spec.CatalogueCounts, tx ...*sql.Tx) (model.MediaType, error) {
	return r.countCatalogueScope(ctx, model.CategoryKindUniverse, s, tx)
}

func (r *categoryDAO) CountWithoutFandom(ctx context.Context, s spec.CatalogueCounts, tx ...*sql.Tx) (model.MediaType, error) {
	return r.countCatalogueScope(ctx, model.NoFandomScope, s, tx)
}

func (r *categoryDAO) GetMediaType(ctx context.Context, slug string, tx ...*sql.Tx) (*model.MediaType, error) {
	row, err := genQueries(r.db, tx).GetMediaType(ctx, slug)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get media type: %w", err)
	}

	return &model.MediaType{Slug: row.Slug, Name: row.Name}, nil
}

func (r *categoryDAO) GetStoryCounts(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CategoryStoryCounts, error) {
	row, err := genQueries(r.db, tx).GetCategoryStoryCounts(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get category story counts: %w", err)
	}

	return &model.CategoryStoryCounts{
		Stories:               int(row.StoryCount),
		PublicStories:         int(row.PublicStoryCount),
		MatureStories:         int(row.MatureStoryCount),
		MaturePublicStories:   int(row.MaturePublicStoryCount),
		NotRatedStories:       int(row.NotRatedStoryCount),
		NotRatedPublicStories: int(row.NotRatedPublicStoryCount),
	}, nil
}

func (r *categoryDAO) ListVisibleStoryCounts(ctx context.Context, s spec.VisibleStoriesLookup, tx ...*sql.Tx) (map[uuid.UUID]model.VisibleStories, error) {
	if len(s.CategoryIDs) == 0 {
		return map[uuid.UUID]model.VisibleStories{}, nil
	}

	languages := s.Languages
	if languages == nil {
		languages = []string{}
	}

	blocked := s.ExcludeUserIDs
	if blocked == nil {
		blocked = []uuid.UUID{}
	}

	rows, err := genQueries(r.db, tx).ListVisibleStoryCounts(ctx, sqlcgen.ListVisibleStoryCountsParams{Reader: s.ReaderID, Languages: languages, Blocked: blocked, Ids: s.CategoryIDs})
	if err != nil {
		return nil, fmt.Errorf("list visible story counts: %w", err)
	}

	counts := make(map[uuid.UUID]model.VisibleStories, len(rows))
	for _, row := range rows {
		counts[row.ID] = model.VisibleStories{StoryCount: int(row.StoryCount), HiddenCount: int(row.HiddenCount)}
	}

	return counts, nil
}

func (r *categoryDAO) LockForCounting(ctx context.Context, s spec.CountLocks, tx ...*sql.Tx) error {
	queries := genQueries(r.db, tx)

	if err := queries.LockCategoriesForCounting(ctx, sqlcgen.LockCategoriesForCountingParams{Ids: s.IDs, StoryIds: s.StoryIDs, FollowedBy: s.FollowedBy}); err != nil {
		return fmt.Errorf("lock categories for counting: %w", err)
	}

	if err := queries.LockCategoryTotals(ctx, sqlcgen.LockCategoryTotalsParams{Scopes: s.Scopes, Ids: s.IDs, StoryIds: s.StoryIDs, FiledIn: s.FiledIn}); err != nil {
		return fmt.Errorf("lock category totals: %w", err)
	}

	return nil
}

func (r *categoryDAO) GetMediaTypeTotals(ctx context.Context, s spec.MediaTypeTotalsLookup, tx ...*sql.Tx) (*model.MediaType, error) {
	row, err := genQueries(r.db, tx).GetMediaTypeTotals(ctx, sqlcgen.GetMediaTypeTotalsParams{
		SignedIn:    s.Reader.SignedIn(),
		Reader:      s.Reader.ID,
		HidesMature: s.Reader.HidesMature,
		Languages:   orEmpty(s.Reader.Languages),
		Blocked:     orEmpty(s.ExcludeUserIDs),
		Slug:        s.Slug,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get media type totals: %w", err)
	}

	return &model.MediaType{
		Slug:          row.Slug,
		Name:          row.Name,
		CategoryCount: int(row.CategoryCount),
		StoryCount:    int(row.StoryCount),
		HiddenCount:   int(row.HiddenCount),
	}, nil
}

func (r *categoryDAO) ListByMediaType(ctx context.Context, s spec.MediaCategoryListing, tx ...*sql.Tx) ([]model.CategorySummary, int, error) {
	categories, err := dynamicsql.NewCategoryList(r.db).Page(ctx, s, tx...)
	if err != nil {
		return nil, 0, err
	}

	mediaType := sql.NullString{String: s.MediaType, Valid: true}

	if s.Search != "" {
		total, err := genQueries(r.db, tx).CountSearchedCategoriesByMediaType(ctx, sqlcgen.CountSearchedCategoriesByMediaTypeParams{
			MediaType:    mediaType,
			SignedIn:     s.Reader.SignedIn(),
			Letter:       s.Letter,
			Reader:       s.Reader.ID,
			Blocked:      orEmpty(s.ExcludeUserIDs),
			Search:       s.Search,
			SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		})
		if err != nil {
			return nil, 0, fmt.Errorf("count searched categories by media type: %w", err)
		}

		return categories, int(total), nil
	}

	total, err := genQueries(r.db, tx).CountCategoriesByMediaType(ctx, sqlcgen.CountCategoriesByMediaTypeParams{
		MediaType: s.MediaType,
		SignedIn:  s.Reader.SignedIn(),
		Letter:    s.Letter,
		Reader:    s.Reader.ID,
		Blocked:   orEmpty(s.ExcludeUserIDs),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count categories by media type: %w", err)
	}

	return categories, int(total), nil
}

func (r *categoryDAO) CountSitemap(ctx context.Context, tx ...*sql.Tx) (int, error) {
	count, err := genQueries(r.db, tx).CountSitemapCategories(ctx)
	if err != nil {
		return 0, fmt.Errorf("count sitemap categories: %w", err)
	}

	return int(count), nil
}

func (r *categoryDAO) ListSitemap(ctx context.Context, limit, offset int, tx ...*sql.Tx) ([]model.SitemapCategory, error) {
	rows, err := genQueries(r.db, tx).ListSitemapCategories(ctx, sqlcgen.ListSitemapCategoriesParams{RowLimit: int32(limit), RowOffset: int32(offset)})
	if err != nil {
		return nil, fmt.Errorf("list sitemap categories: %w", err)
	}

	categories := make([]model.SitemapCategory, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, model.SitemapCategory{ID: row.ID, Kind: row.Kind})
	}

	return categories, nil
}

func (r *categoryDAO) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Category, error) {
	row, err := genQueries(r.db, tx).GetCategory(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}

	return new(toCategoryRow(row)), nil
}

func (r *categoryDAO) ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.Category, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).ListCategoriesByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list categories by id: %w", err)
	}

	categories := make([]model.Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, toCategoryRow(categoryJoinRow(row)))
	}

	return categories, nil
}

func (r *categoryDAO) ListWrittenBy(ctx context.Context, s spec.CategoriesWrittenBy, tx ...*sql.Tx) ([]model.Category, error) {
	rows, err := genQueries(r.db, tx).ListCategoriesWrittenBy(ctx, sqlcgen.ListCategoriesWrittenByParams{UserID: s.UserID, RowLimit: int32(s.Limit)})
	if err != nil {
		return nil, fmt.Errorf("list categories written by user: %w", err)
	}

	categories := make([]model.Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, toCategoryRow(categoryJoinRow(row)))
	}

	return categories, nil
}

func (r *categoryDAO) Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error) {
	aliases := map[uuid.UUID][]string{}
	if len(ids) == 0 {
		return aliases, nil
	}

	rows, err := genQueries(r.db, tx).ListCategoryAliases(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list category aliases: %w", err)
	}

	for _, row := range rows {
		aliases[row.CategoryID] = append(aliases[row.CategoryID], row.Alias)
	}

	return aliases, nil
}

func (r *categoryDAO) MediaNameTaken(ctx context.Context, mediaType, name string, tx ...*sql.Tx) (bool, error) {
	taken, err := genQueries(r.db, tx).MediaCategoryNameTaken(ctx, sqlcgen.MediaCategoryNameTakenParams{MediaType: mediaType, Name: name})
	if err != nil {
		return false, fmt.Errorf("media category name taken: %w", err)
	}

	return taken, nil
}

func (r *categoryDAO) ListMergedInto(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListCategoriesMergedInto(ctx, &id)
	if err != nil {
		return nil, fmt.Errorf("list categories merged into %s: %w", id, err)
	}

	return ids, nil
}

func (r *categoryDAO) ListHandAddedFandoms(ctx context.Context, names []string, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListHandAddedFandoms(ctx, names)
	if err != nil {
		return nil, fmt.Errorf("list hand-added fandoms by name: %w", err)
	}

	return ids, nil
}

func (r *categoryDAO) ListFoldableFandoms(ctx context.Context, tx ...*sql.Tx) ([]spec.CategoryMerge, error) {
	rows, err := genQueries(r.db, tx).ListFoldableFandoms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list foldable fandoms: %w", err)
	}

	folds := make([]spec.CategoryMerge, 0, len(rows))
	for _, row := range rows {
		folds = append(folds, spec.CategoryMerge{SourceID: row.SourceID, TargetID: row.TargetID})
	}

	return folds, nil
}

func (r *categoryDAO) CreateMedia(ctx context.Context, s spec.NewMediaCategory, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateMediaCategory(ctx, sqlcgen.CreateMediaCategoryParams{
		MediaType:     sql.NullString{String: s.MediaType, Valid: true},
		Name:          s.Name,
		CreatedBy:     &s.CreatedBy,
		DifferentWork: s.DifferentWork,
	})
	if isUniqueViolation(err) {
		return uuid.Nil, fmt.Errorf("create category %q: %w", s.Name, daoerr.ErrConflict)
	}
	if isForeignKeyViolation(err) {
		return uuid.Nil, fmt.Errorf("create category in media type %q: %w", s.MediaType, daoerr.ErrNotFound)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("create category: %w", err)
	}

	return id, nil
}

func (r *categoryDAO) CreateUniverse(ctx context.Context, s spec.NewUniverse, tx ...*sql.Tx) (uuid.UUID, error) {
	var categoryID uuid.UUID

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		universeID, err := queries.CreateUniverse(ctx, sqlcgen.CreateUniverseParams{
			OwnerID:      s.OwnerID,
			Overview:     s.Overview,
			CoverCaption: s.CoverCaption,
		})
		if err != nil {
			return fmt.Errorf("create universe: %w", err)
		}

		categoryID, err = queries.CreateUniverseCategory(ctx, sqlcgen.CreateUniverseCategoryParams{
			UniverseID: &universeID,
			Name:       s.Name,
			CreatedBy:  &s.OwnerID,
		})
		if err != nil {
			return fmt.Errorf("create universe category: %w", err)
		}

		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	return categoryID, nil
}

func (r *categoryDAO) ListUniversesByOwner(ctx context.Context, s spec.UniversesOfOwner, tx ...*sql.Tx) ([]model.FanficCategory, error) {
	rows, err := genQueries(r.db, tx).ListUniverseCategoriesByOwner(ctx, sqlcgen.ListUniverseCategoriesByOwnerParams{OwnerID: s.OwnerID, IncludeDeleted: s.IncludeDeleted})
	if err != nil {
		return nil, fmt.Errorf("list universes by owner: %w", err)
	}

	universes := make([]model.FanficCategory, 0, len(rows))
	for _, row := range rows {
		universes = append(universes, model.FanficCategory{ID: row.ID, Name: row.Name, Kind: model.CategoryKindUniverse})
	}

	return universes, nil
}

func (r *categoryDAO) MarkUniverseDeleted(ctx context.Context, s spec.UniverseDelete, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkUniverseDeleted(ctx, s.UniverseID); err != nil {
		return fmt.Errorf("mark universe %s deleted: %w", s.UniverseID, err)
	}

	return nil
}

func (r *categoryDAO) DeleteUniversesOfOwner(ctx context.Context, ownerID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteUniverseCategoriesOfOwner(ctx, ownerID); err != nil {
		return fmt.Errorf("delete universes of user %s: %w", ownerID, err)
	}

	return nil
}

func (r *categoryDAO) FindMediaByName(ctx context.Context, s spec.CategoryNameLookup, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).FindMediaCategoryByName(ctx, sqlcgen.FindMediaCategoryByNameParams{Name: s.Name, MediaType: s.MediaType})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("find category by name: %w", err)
	}

	return id, nil
}

func (r *categoryDAO) FindListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalFandom, error) {
	row, err := genQueries(r.db, tx).FindListedFandom(ctx, sqlcgen.FindListedFandomParams{MediaType: s.MediaType, Name: s.Name})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find listed fandom: %w", err)
	}

	return &model.ExternalFandom{ID: row.ID, FromExternal: row.FromExternal}, nil
}

func (r *categoryDAO) InsertListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).InsertListedFandom(ctx, sqlcgen.InsertListedFandomParams{MediaType: s.MediaType, Name: s.Name})
	if isUniqueViolation(err) {
		return uuid.Nil, fmt.Errorf("insert listed fandom %q: %w", s.Name, daoerr.ErrConflict)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert listed fandom: %w", err)
	}

	return id, nil
}

func (r *categoryDAO) MoveListedAliases(ctx context.Context, s spec.FandomAliasMove, tx ...*sql.Tx) error {
	if len(s.Aliases) == 0 {
		return nil
	}

	if err := genQueries(r.db, tx).MoveListedFandomAliases(ctx, sqlcgen.MoveListedFandomAliasesParams{SourceID: s.SourceID, TargetID: s.TargetID, Aliases: s.Aliases}); err != nil {
		return fmt.Errorf("move listed fandom aliases: %w", err)
	}

	return nil
}

func (r *categoryDAO) AddListedAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error {
	if len(s.Aliases) == 0 {
		return nil
	}

	if err := genQueries(r.db, tx).AddListedFandomAliases(ctx, sqlcgen.AddListedFandomAliasesParams{CategoryID: s.CategoryID, Aliases: s.Aliases}); err != nil {
		return fmt.Errorf("add listed fandom aliases: %w", err)
	}

	return nil
}

func (r *categoryDAO) UpdateUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateUniverseDetails(ctx, sqlcgen.UpdateUniverseDetailsParams{
		CategoryID:   s.CategoryID,
		Tagline:      s.Tagline,
		Overview:     s.Overview,
		IsOpen:       s.IsOpen,
		CoverCaption: s.CoverCaption,
	})
	if err != nil {
		return fmt.Errorf("update universe: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update universe %s: %w", s.CategoryID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *categoryDAO) UpdateUniverseCover(ctx context.Context, s spec.UniverseCoverUpdate, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateUniverseCover(ctx, sqlcgen.UpdateUniverseCoverParams{
		CategoryID:    s.CategoryID,
		CoverImageUrl: s.ImageURL,
	})
	if err != nil {
		return fmt.Errorf("update universe cover: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update universe cover %s: %w", s.CategoryID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *categoryDAO) RenameUniverse(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RenameUniverseCategory(ctx, sqlcgen.RenameUniverseCategoryParams{CategoryID: s.CategoryID, Name: s.Name}); err != nil {
		return fmt.Errorf("rename universe: %w", err)
	}

	return nil
}

func (r *categoryDAO) ListUniverses(ctx context.Context, s spec.UniversePage, tx ...*sql.Tx) ([]model.UniverseSummary, int, error) {
	page := bounds.NewPage(s.Limit, s.Offset)
	rows, err := genQueries(r.db, tx).ListUniverses(ctx, sqlcgen.ListUniversesParams{
		OwnerID:      s.OwnerID,
		Reader:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		RowLimit:     int32(page.Limit()),
		RowOffset:    int32(page.Offset()),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list universes: %w", err)
	}

	total, err := genQueries(r.db, tx).CountUniverses(ctx, sqlcgen.CountUniversesParams{
		OwnerID:      s.OwnerID,
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count universes: %w", err)
	}

	universes := make([]model.UniverseSummary, 0, len(rows))
	for _, row := range rows {
		universes = append(universes, model.UniverseSummary{
			ID:             row.ID,
			Name:           row.Name,
			Tagline:        row.Tagline,
			Cover:          model.Image{URL: row.CoverImageUrl},
			Owner:          model.UserSummary{ID: row.OwnerID, Username: row.OwnerUsername, DisplayName: row.OwnerDisplayName},
			StoryCount:     int(row.StoryCount),
			HiddenCount:    int(row.HiddenCount),
			CharacterCount: int(row.CharacterCount),
		})
	}

	return universes, int(total), nil
}

func (r *categoryDAO) AddAlias(ctx context.Context, categoryID uuid.UUID, alias string, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddCategoryAlias(ctx, sqlcgen.AddCategoryAliasParams{CategoryID: categoryID, Alias: alias}); err != nil {
		return fmt.Errorf("add alias to category %s: %w", categoryID, err)
	}

	return nil
}

func (r *categoryDAO) MoveAliases(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MoveCategoryAliases(ctx, sqlcgen.MoveCategoryAliasesParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("move category aliases: %w", err)
	}

	return nil
}

func (r *categoryDAO) MarkMerged(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkCategoryMerged(ctx, sqlcgen.MarkCategoryMergedParams{TargetID: &s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("mark category merged: %w", err)
	}

	return nil
}

func (r *categoryDAO) ListUnreviewedMedia(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategory, int, error) {
	queries := genQueries(r.db, tx)

	prefix := dynamicsql.PrefixQuery(s.Search)

	total, err := queries.CountUnreviewedMediaCategories(ctx, sqlcgen.CountUnreviewedMediaCategoriesParams{Search: s.Search, SearchPrefix: prefix})
	if err != nil {
		return nil, 0, fmt.Errorf("count unreviewed categories: %w", err)
	}

	rows, err := queries.ListUnreviewedMediaCategories(ctx, sqlcgen.ListUnreviewedMediaCategoriesParams{Search: s.Search, SearchPrefix: prefix, RowLimit: int32(s.Limit), RowOffset: int32(s.Offset)})
	if err != nil {
		return nil, 0, fmt.Errorf("list unreviewed categories: %w", err)
	}

	out := make([]model.WranglingCategory, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.WranglingCategory{
			ID:                row.ID,
			Name:              row.Name,
			MediaType:         row.MediaType,
			Status:            row.Status,
			CreatedAt:         row.CreatedAt,
			CreatedByUsername: row.CreatedByUsername,
			StoryCount:        int(row.StoryCount),
		})
	}

	return out, int(total), nil
}

func (r *categoryDAO) ListSimilarMedia(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarName, error) {
	if len(ids) == 0 {
		return map[uuid.UUID][]model.SimilarName{}, nil
	}

	rows, err := genQueries(r.db, tx).ListSimilarMediaCategories(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list similar categories: %w", err)
	}

	similar := make(map[uuid.UUID][]model.SimilarName, len(ids))
	for _, row := range rows {
		similar[row.SourceID] = append(similar[row.SourceID], model.SimilarName{ID: row.ID, Name: row.Name, MediaType: row.MediaType})
	}

	return similar, nil
}

func (r *categoryDAO) ApproveMedia(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).ApproveMediaCategory(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approve category: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) UpdateMediaName(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).RenameMediaCategory(ctx, sqlcgen.RenameMediaCategoryParams{Name: s.Name, ID: s.ID})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("rename category: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("rename category: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).SetCategoryMediaType(ctx, sqlcgen.SetCategoryMediaTypeParams{
		MediaType: sql.NullString{String: s.MediaType, Valid: true},
		ID:        s.ID,
	})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("set media type: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("set media type: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteCategory(ctx, id); err != nil {
		return fmt.Errorf("delete category %s: %w", id, err)
	}

	return nil
}
