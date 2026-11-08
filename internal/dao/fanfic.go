package dao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/dynamicsql"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	FanficDAO interface {
		Create(ctx context.Context, s spec.NewFanfic, tx ...*sql.Tx) (uuid.UUID, error)
		Update(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (firstPublished bool, err error)
		UpdateCoverImage(ctx context.Context, s spec.FanficCoverUpdate, tx ...*sql.Tx) error
		UpdateWordCount(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) error
		AppendCharacter(ctx context.Context, s spec.FanficCharacterAdd, tx ...*sql.Tx) (bool, error)
		RepointCategories(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		DeleteCategoriesFor(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error
		RepointCharacters(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		DeleteCharactersFor(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error
		ListStoriesInCategory(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error)
		ListStoriesWithCharacter(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error)
		Delete(ctx context.Context, s spec.OwnedDeletion, tx ...*sql.Tx) error
		DeleteAsAdmin(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Fanfic, error)
		LoadWhole(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.FanficWhole, error)
		GetUploadFanficID(ctx context.Context, url string, tx ...*sql.Tx) (*model.UploadFanfic, error)
		GetCoverImagePaths(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]string, error)

		List(ctx context.Context, q spec.FanficListFilter, tx ...*sql.Tx) ([]model.FanficSummary, int, *model.FanficFacetCounts, error)

		GetRelationsBatch(ctx context.Context, fanficIDs []uuid.UUID, tx ...*sql.Tx) (model.FanficRelationsBatch, error)
		ReplaceRelations(ctx context.Context, fanficID uuid.UUID, s spec.FanficRelations, tx ...*sql.Tx) error

		CreateChapter(ctx context.Context, s spec.NewChapter, tx ...*sql.Tx) (*model.FanficChapter, error)
		UpdateChapter(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) error
		DeleteChapter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		GetChapter(ctx context.Context, s spec.FanficChapterLookup, tx ...*sql.Tx) (*model.StoryChapter, error)
		GetNextChapterNumber(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) (int, error)
		GetChapterRef(ctx context.Context, chapterID uuid.UUID, tx ...*sql.Tx) (*model.ChapterRef, error)

		GetLanguages(ctx context.Context, tx ...*sql.Tx) ([]model.Language, error)
		ListIDsByAuthor(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		CountSitemap(ctx context.Context, tx ...*sql.Tx) (int, error)
		ListSitemap(ctx context.Context, limit, offset int, tx ...*sql.Tx) ([]model.SitemapStory, error)
		GetGenres(ctx context.Context, tx ...*sql.Tx) ([]string, error)
		CreateGenre(ctx context.Context, name string, tx ...*sql.Tx) error

		RecordView(ctx context.Context, s spec.ViewRecord, tx ...*sql.Tx) (bool, error)
		IncrementViewCount(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		DeleteViewsBefore(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) (int64, error)
		GetReadingProgress(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (int, error)
		ListReadingProgress(ctx context.Context, s spec.ReadingProgressList, tx ...*sql.Tx) ([]model.ReadingProgress, error)
		SetReadingProgress(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) error
	}

	fanficDAO struct {
		db *sql.DB
		*ownedDAO
		*viewDAO
	}

	fanficJoinRow = sqlcgen.GetFanficByIDRow
)

func toFanfic(row fanficJoinRow) (*model.Fanfic, error) {
	fanfic := &model.Fanfic{
		FanficSummary: model.FanficSummary{
			ID: row.ID,
			Author: model.UserSummary{
				ID:          row.UserID,
				Username:    row.AuthorUsername,
				DisplayName: row.AuthorDisplayName,
				AvatarURL:   row.AuthorAvatarUrl,
				Role:        row.AuthorRole,
			},
			Title:         row.Title,
			Summary:       row.Summary,
			Notes:         row.Notes,
			Rating:        row.Rating,
			Language:      row.Language,
			Status:        row.Status,
			IsOneshot:     row.IsOneshot,
			Visibility:    row.Visibility,
			AllowDownload: row.AllowDownload,
			Cover:         model.Image{URL: row.CoverImageUrl, ThumbnailURL: row.CoverThumbnailUrl},
			WordCount:     int(row.WordCount),
			ChapterCount:  int(row.ChapterCount),
			ViewCount:     int(row.ViewCount),
			CommentCount:  int(row.CommentCount),
			KudosCount:    int(row.KudosCount),
			BookmarkCount: int(row.BookmarkCount),
			PublishedAt:   nullTimeToStringPtr(row.PublishedAt),
			CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt:     row.UpdatedAt.UTC().Format(time.RFC3339),
		},
		Relations: model.FanficRelations{Warnings: row.Warnings, Genres: row.Genres, Tags: row.Tags},
	}

	if err := json.Unmarshal(row.Categories, &fanfic.Relations.Categories); err != nil {
		return nil, fmt.Errorf("read categories of fanfic %s: %w", row.ID, err)
	}

	if err := json.Unmarshal(row.Characters, &fanfic.Relations.Characters); err != nil {
		return nil, fmt.Errorf("read characters of fanfic %s: %w", row.ID, err)
	}

	if err := json.Unmarshal(row.Chapters, &fanfic.Chapters); err != nil {
		return nil, fmt.Errorf("read chapters of fanfic %s: %w", row.ID, err)
	}

	return fanfic, nil
}

func toFanficListRow(row sqlcgen.ListFanficsRow) model.FanficSummary {
	return model.FanficSummary{
		ID: row.ID,
		Author: model.UserSummary{
			ID:          row.UserID,
			Username:    row.AuthorUsername,
			DisplayName: row.AuthorDisplayName,
			AvatarURL:   row.AuthorAvatarUrl,
			Role:        row.AuthorRole,
		},
		Title:         row.Title,
		Summary:       row.Summary,
		Rating:        row.Rating,
		Language:      row.Language,
		Status:        row.Status,
		IsOneshot:     row.IsOneshot,
		Visibility:    row.Visibility,
		Cover:         model.Image{URL: row.CoverImageUrl, ThumbnailURL: row.CoverThumbnailUrl},
		WordCount:     int(row.WordCount),
		ChapterCount:  int(row.ChapterCount),
		ViewCount:     int(row.ViewCount),
		CommentCount:  int(row.CommentCount),
		KudosCount:    int(row.KudosCount),
		BookmarkCount: int(row.BookmarkCount),
		PublishedAt:   nullTimeToStringPtr(row.PublishedAt),
		CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toFanficChapterRow(row sqlcgen.FanficChapter) model.FanficChapter {
	return model.FanficChapter{
		ID:         row.ID,
		FanficID:   row.FanficID,
		ChapterNum: int(row.ChapterNumber),
		Title:      row.Title,
		Body:       row.Body,
		WordCount:  int(row.WordCount),
		CreatedAt:  row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:  row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func nullablePairingGroup(group sql.NullInt16) *int {
	if !group.Valid {
		return nil
	}

	return new(int(group.Int16))
}

func (r *fanficDAO) Create(ctx context.Context, s spec.NewFanfic, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateFanfic(ctx, sqlcgen.CreateFanficParams{
		UserID:        s.UserID,
		Title:         s.Title,
		Summary:       s.Summary,
		Notes:         s.Notes,
		Rating:        s.Rating,
		Language:      s.Language,
		Status:        s.Status,
		IsOneshot:     s.IsOneshot,
		Visibility:    s.Visibility,
		AllowDownload: s.AllowDownload,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create fanfic: %w", err)
	}

	return id, nil
}

func (r *fanficDAO) Update(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (bool, error) {
	queries := genQueries(r.db, tx)

	var (
		firstPublished bool
		err            error
	)

	if s.AsAdmin {
		firstPublished, err = queries.UpdateFanficAsAdmin(ctx, sqlcgen.UpdateFanficAsAdminParams{
			Title:         s.Title,
			Summary:       s.Summary,
			Notes:         s.Notes,
			Rating:        s.Rating,
			Language:      s.Language,
			Status:        s.Status,
			IsOneshot:     s.IsOneshot,
			Visibility:    s.Visibility,
			AllowDownload: s.AllowDownload,
			ID:            s.ID,
		})
	} else {
		firstPublished, err = queries.UpdateFanficAsOwner(ctx, sqlcgen.UpdateFanficAsOwnerParams{
			Title:         s.Title,
			Summary:       s.Summary,
			Notes:         s.Notes,
			Rating:        s.Rating,
			Language:      s.Language,
			Status:        s.Status,
			IsOneshot:     s.IsOneshot,
			Visibility:    s.Visibility,
			AllowDownload: s.AllowDownload,
			ID:            s.ID,
			UserID:        s.UserID,
		})
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("fanfic not found or not owned: %w", daoerr.ErrNotFound)
	}
	if err != nil {
		return false, fmt.Errorf("update fanfic: %w", err)
	}

	return firstPublished, nil
}

func (r *fanficDAO) UpdateCoverImage(ctx context.Context, s spec.FanficCoverUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpdateFanficCoverImage(ctx, sqlcgen.UpdateFanficCoverImageParams{
		CoverImageUrl:     s.ImageURL,
		CoverThumbnailUrl: s.ThumbnailURL,
		ID:                s.ID,
	})
	if err != nil {
		return fmt.Errorf("update fanfic cover image: %w", err)
	}

	return nil
}

func (r *fanficDAO) UpdateWordCount(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).UpdateFanficWordCount(ctx, fanficID); err != nil {
		return fmt.Errorf("update fanfic word count: %w", err)
	}

	return nil
}

func (r *fanficDAO) GetCoverImagePaths(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	row, err := genQueries(r.db, tx).GetFanficCoverPaths(ctx, fanficID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get fanfic cover paths: %w", err)
	}

	var paths []string
	if row.CoverImageUrl != "" {
		paths = append(paths, row.CoverImageUrl)
	}

	if row.CoverThumbnailUrl != "" {
		paths = append(paths, row.CoverThumbnailUrl)
	}

	return paths, nil
}

func (r *fanficDAO) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Fanfic, error) {
	row, err := genQueries(r.db, tx).GetFanficByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get fanfic: %w", err)
	}

	return toFanfic(row)
}

func (r *fanficDAO) LoadWhole(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.FanficWhole, error) {
	row, err := genQueries(r.db, tx).GetFanficWhole(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get whole fanfic: %w", err)
	}

	fanfic, err := toFanfic(fanficJoinRow(row))
	if err != nil {
		return nil, err
	}

	whole := &model.FanficWhole{Fanfic: *fanfic}
	if err := json.Unmarshal(row.Chapters, &whole.Chapters); err != nil {
		return nil, fmt.Errorf("read chapter bodies of fanfic %s: %w", id, err)
	}

	return whole, nil
}

func (r *fanficDAO) GetUploadFanficID(ctx context.Context, url string, tx ...*sql.Tx) (*model.UploadFanfic, error) {
	row, err := genQueries(r.db, tx).GetUploadFanficID(ctx, url)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get upload story: %w", daoerr.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("get upload story: %w", err)
	}

	return &model.UploadFanfic{ID: row.ID, AuthorID: row.UserID, Status: row.Status, Visibility: row.Visibility}, nil
}

func (r *fanficDAO) List(ctx context.Context, q spec.FanficListFilter, tx ...*sql.Tx) ([]model.FanficSummary, int, *model.FanficFacetCounts, error) {
	params := sqlcgen.ListFanficsParams{
		WithFacets:       q.WithFacets,
		Sort:             q.Sort,
		RowOffset:        clampInt32(q.Offset),
		RowLimit:         clampInt32(q.Limit),
		Language:         q.Language,
		IncludeOwnDrafts: q.IncludeOwnDrafts,
		ViewerID:         q.ViewerID,
		SignedIn:         q.SignedIn,
		AuthorID:         q.AuthorID,
		Search:           q.Search,
		SearchPrefix:     dynamicsql.PrefixQuery(q.Search),
		CategoryID:       q.CategoryID,
		Ratings:          q.Ratings,
		Status:           q.Status,
		GenreA:           q.GenreA,
		GenreB:           q.GenreB,
		WithoutGenre:     q.WithoutGenre,
		Tag:              q.Tag,
		CharacterA:       q.Characters[0],
		CharacterB:       q.Characters[1],
		CharacterC:       q.Characters[2],
		CharacterD:       q.Characters[3],
		Pairing:          q.Pairing,
		WithoutPairing:   q.WithoutPairing,
		WithoutA:         q.WithoutChars[0],
		WithoutB:         q.WithoutChars[1],
		MinWords:         clampInt32(q.MinWords),
		MaxWords:         clampInt32(q.MaxWords),
		ExcludeUserIds:   joinUUIDs(q.ExcludeUserIDs),
		Ids:              q.IDs,
	}

	if q.UpdatedSince != nil {
		params.UpdatedSince = sql.NullTime{Time: *q.UpdatedSince, Valid: true}
	}

	rows, err := genQueries(r.db, tx).ListFanfics(ctx, params)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("list fanfics: %w", err)
	}

	if len(rows) == 0 {
		return nil, 0, nil, nil
	}

	fanfics := make([]model.FanficSummary, 0, len(rows))
	for _, row := range rows {
		fanfics = append(fanfics, toFanficListRow(row))
	}

	if !q.WithFacets {
		return fanfics, int(rows[0].Total), nil, nil
	}

	var facets model.FanficFacetCounts
	if err := json.Unmarshal(rows[0].Facets, &facets); err != nil {
		return nil, 0, nil, fmt.Errorf("decode fanfic facets: %w", err)
	}

	return fanfics, int(rows[0].Total), &facets, nil
}

func (r *fanficDAO) GetRelationsBatch(ctx context.Context, fanficIDs []uuid.UUID, tx ...*sql.Tx) (model.FanficRelationsBatch, error) {
	batch := model.FanficRelationsBatch{
		Warnings:   map[uuid.UUID][]string{},
		Genres:     map[uuid.UUID][]string{},
		Tags:       map[uuid.UUID][]string{},
		Categories: map[uuid.UUID][]model.FanficCategory{},
		Characters: map[uuid.UUID][]model.FanficCharacter{},
	}

	if len(fanficIDs) == 0 {
		return batch, nil
	}

	queries := genQueries(r.db, tx)

	warnings, err := queries.GetFanficWarningsBatch(ctx, fanficIDs)
	if err != nil {
		return batch, fmt.Errorf("get fanfic warnings: %w", err)
	}
	for _, row := range warnings {
		batch.Warnings[row.FanficID] = append(batch.Warnings[row.FanficID], row.Warning)
	}

	genres, err := queries.GetFanficGenresBatch(ctx, fanficIDs)
	if err != nil {
		return batch, fmt.Errorf("get fanfic genres: %w", err)
	}
	for _, row := range genres {
		batch.Genres[row.FanficID] = append(batch.Genres[row.FanficID], row.Genre)
	}

	tags, err := queries.GetFanficTagsBatch(ctx, fanficIDs)
	if err != nil {
		return batch, fmt.Errorf("get fanfic tags: %w", err)
	}
	for _, row := range tags {
		batch.Tags[row.FanficID] = append(batch.Tags[row.FanficID], row.Tag)
	}

	categories, err := queries.GetFanficCategoriesBatch(ctx, fanficIDs)
	if err != nil {
		return batch, fmt.Errorf("get fanfic categories: %w", err)
	}
	for _, row := range categories {
		batch.Categories[row.FanficID] = append(batch.Categories[row.FanficID], model.FanficCategory{ID: row.ID, Name: row.Name, Kind: row.Kind, MediaType: row.MediaType})
	}

	characters, err := queries.GetFanficCharactersBatch(ctx, fanficIDs)
	if err != nil {
		return batch, fmt.Errorf("get fanfic characters: %w", err)
	}
	for _, row := range characters {
		batch.Characters[row.FanficID] = append(batch.Characters[row.FanficID], model.FanficCharacter{
			ID:           row.ID,
			CategoryID:   row.CategoryID,
			Name:         row.Name,
			IsOriginal:   row.IsOriginal,
			PairingGroup: nullablePairingGroup(row.PairingGroup),
		})
	}

	return batch, nil
}

func (r *fanficDAO) ReplaceRelations(ctx context.Context, fanficID uuid.UUID, s spec.FanficRelations, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		if err := queries.DeleteFanficWarnings(ctx, fanficID); err != nil {
			return fmt.Errorf("delete fanfic warnings: %w", err)
		}
		for _, warning := range s.Warnings {
			if err := queries.AddFanficWarning(ctx, sqlcgen.AddFanficWarningParams{FanficID: fanficID, Warning: warning}); err != nil {
				return fmt.Errorf("add fanfic warning: %w", err)
			}
		}

		if err := queries.DeleteFanficGenres(ctx, fanficID); err != nil {
			return fmt.Errorf("delete fanfic genres: %w", err)
		}
		for i, genre := range s.Genres {
			if err := queries.AddFanficGenre(ctx, sqlcgen.AddFanficGenreParams{FanficID: fanficID, Genre: genre, SortOrder: int16(i)}); err != nil {
				return fmt.Errorf("add fanfic genre: %w", err)
			}
		}

		if err := queries.DeleteFanficTags(ctx, fanficID); err != nil {
			return fmt.Errorf("delete fanfic tags: %w", err)
		}
		for _, tag := range s.Tags {
			if err := queries.AddFanficTag(ctx, sqlcgen.AddFanficTagParams{FanficID: fanficID, Tag: tag}); err != nil {
				return fmt.Errorf("add fanfic tag: %w", err)
			}
		}

		if err := queries.DeleteFanficCategories(ctx, fanficID); err != nil {
			return fmt.Errorf("delete fanfic categories: %w", err)
		}
		for i, categoryID := range s.CategoryIDs {
			err := queries.AddFanficCategory(ctx, sqlcgen.AddFanficCategoryParams{FanficID: fanficID, CategoryID: categoryID, Position: int16(i)})
			if isForeignKeyViolation(err) {
				return fmt.Errorf("add fanfic category %s: %w", categoryID, daoerr.ErrNotFound)
			}
			if err != nil {
				return fmt.Errorf("add fanfic category: %w", err)
			}
		}

		if err := queries.DeleteFanficCharacters(ctx, fanficID); err != nil {
			return fmt.Errorf("delete fanfic characters: %w", err)
		}
		for i, character := range s.Characters {
			err := queries.AddFanficCharacter(ctx, sqlcgen.AddFanficCharacterParams{
				FanficID:     fanficID,
				CharacterID:  character.CharacterID,
				Position:     int16(i),
				PairingGroup: nullSmallInt(character.PairingGroup),
			})
			if isForeignKeyViolation(err) {
				return fmt.Errorf("add fanfic character %s: %w", character.CharacterID, daoerr.ErrNotFound)
			}
			if err != nil {
				return fmt.Errorf("add fanfic character: %w", err)
			}
		}

		return nil
	})
}

func (r *fanficDAO) CreateChapter(ctx context.Context, s spec.NewChapter, tx ...*sql.Tx) (*model.FanficChapter, error) {
	row, err := genQueries(r.db, tx).CreateFanficChapter(ctx, sqlcgen.CreateFanficChapterParams{
		FanficID:      s.FanficID,
		ChapterNumber: clampInt32(s.ChapterNum),
		Title:         s.Title,
		Body:          s.Body,
		WordCount:     clampInt32(s.WordCount),
	})
	if err != nil {
		return nil, fmt.Errorf("create fanfic chapter: %w", err)
	}

	return new(toFanficChapterRow(row)), nil
}

func (r *fanficDAO) UpdateChapter(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpdateFanficChapter(ctx, sqlcgen.UpdateFanficChapterParams{
		Title:     s.Title,
		Body:      s.Body,
		WordCount: clampInt32(s.WordCount),
		ID:        s.ID,
	})
	if err != nil {
		return fmt.Errorf("update fanfic chapter: %w", err)
	}

	return nil
}

func (r *fanficDAO) DeleteChapter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		deleted, err := queries.DeleteFanficChapter(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("delete fanfic chapter: %w", daoerr.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("delete fanfic chapter: %w", err)
		}

		if err := queries.RenumberFanficChaptersAfter(ctx, sqlcgen.RenumberFanficChaptersAfterParams(deleted)); err != nil {
			return fmt.Errorf("renumber fanfic chapters: %w", err)
		}

		return nil
	})
}

func (r *fanficDAO) GetChapter(ctx context.Context, s spec.FanficChapterLookup, tx ...*sql.Tx) (*model.StoryChapter, error) {
	row, err := genQueries(r.db, tx).GetFanficChapter(ctx, sqlcgen.GetFanficChapterParams{
		FanficID:      s.FanficID,
		ChapterNumber: clampInt32(s.ChapterNum),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get fanfic chapter: %w", err)
	}

	story := &model.StoryChapter{
		AuthorID:     row.UserID,
		Status:       row.Status,
		Visibility:   row.Visibility,
		ChapterCount: int(row.ChapterCount),
	}

	if row.ID != nil {
		story.Chapter = &model.FanficChapter{
			ID:         *row.ID,
			FanficID:   *row.FanficID,
			ChapterNum: int(row.ChapterNumber.Int32),
			Title:      row.Title.String,
			Body:       row.Body.String,
			WordCount:  int(row.WordCount.Int32),
			CreatedAt:  row.CreatedAt.Time.UTC().Format(time.RFC3339),
			UpdatedAt:  row.UpdatedAt.Time.UTC().Format(time.RFC3339),
		}
	}

	return story, nil
}

func (r *fanficDAO) GetNextChapterNumber(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) (int, error) {
	next, err := genQueries(r.db, tx).GetNextFanficChapterNumber(ctx, fanficID)
	if err != nil {
		return 0, fmt.Errorf("get next chapter number: %w", err)
	}

	return int(next), nil
}

func (r *fanficDAO) GetChapterRef(ctx context.Context, chapterID uuid.UUID, tx ...*sql.Tx) (*model.ChapterRef, error) {
	row, err := genQueries(r.db, tx).GetFanficChapterRef(ctx, chapterID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get chapter ref: %w", daoerr.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("get chapter ref: %w", err)
	}

	return &model.ChapterRef{
		FanficID:   row.FanficID,
		ChapterNum: int(row.ChapterNumber),
		Title:      row.Title,
		AuthorID:   row.UserID,
		Status:     row.Status,
		Visibility: row.Visibility,
	}, nil
}

func (r *fanficDAO) CountSitemap(ctx context.Context, tx ...*sql.Tx) (int, error) {
	count, err := genQueries(r.db, tx).CountSitemapFanfics(ctx)
	if err != nil {
		return 0, fmt.Errorf("count sitemap stories: %w", err)
	}

	return int(count), nil
}

func (r *fanficDAO) ListSitemap(ctx context.Context, limit, offset int, tx ...*sql.Tx) ([]model.SitemapStory, error) {
	rows, err := genQueries(r.db, tx).ListSitemapFanfics(ctx, sqlcgen.ListSitemapFanficsParams{RowLimit: int32(limit), RowOffset: int32(offset)})
	if err != nil {
		return nil, fmt.Errorf("list sitemap stories: %w", err)
	}

	stories := make([]model.SitemapStory, 0, len(rows))
	for _, row := range rows {
		stories = append(stories, model.SitemapStory{ID: row.ID, UpdatedAt: row.UpdatedAt})
	}

	return stories, nil
}

func (r *fanficDAO) ListIDsByAuthor(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListFanficIDsByAuthor(ctx, authorID)
	if err != nil {
		return nil, fmt.Errorf("list author's fanfics: %w", err)
	}

	return ids, nil
}

func (r *fanficDAO) GetLanguages(ctx context.Context, tx ...*sql.Tx) ([]model.Language, error) {
	rows, err := genQueries(r.db, tx).ListLanguages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list languages: %w", err)
	}

	languages := make([]model.Language, 0, len(rows))
	for _, row := range rows {
		languages = append(languages, model.Language{Code: row.Code, Name: row.Name})
	}

	return languages, nil
}

func (r *fanficDAO) GetGenres(ctx context.Context, tx ...*sql.Tx) ([]string, error) {
	genres, err := genQueries(r.db, tx).ListGenres(ctx)
	if err != nil {
		return nil, fmt.Errorf("list genres: %w", err)
	}

	return genres, nil
}

func (r *fanficDAO) CreateGenre(ctx context.Context, name string, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).CreateGenre(ctx, name)
	if isUniqueViolation(err) {
		return fmt.Errorf("create genre %q: %w", name, daoerr.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("create genre %q: %w", name, err)
	}

	return nil
}

func (r *fanficDAO) DeleteViewsBefore(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) (int64, error) {
	deleted, err := genQueries(r.db, tx).DeleteFanficViewsBefore(ctx, cutoff)
	if err != nil {
		return 0, fmt.Errorf("prune fanfic views: %w", err)
	}

	return deleted, nil
}

func (r *fanficDAO) GetReadingProgress(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (int, error) {
	chapter, err := genQueries(r.db, tx).GetFanficReadingProgress(ctx, sqlcgen.GetFanficReadingProgressParams{
		UserID:   s.UserID,
		FanficID: s.FanficID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("get reading progress: %w", err)
	}

	return int(chapter), nil
}

func (r *fanficDAO) ListReadingProgress(ctx context.Context, s spec.ReadingProgressList, tx ...*sql.Tx) ([]model.ReadingProgress, error) {
	rows, err := genQueries(r.db, tx).ListFanficReadingProgress(ctx, sqlcgen.ListFanficReadingProgressParams{
		UserID:   s.UserID,
		RowLimit: clampInt32(s.Limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list reading progress: %w", err)
	}

	result := make([]model.ReadingProgress, len(rows))
	for i, row := range rows {
		result[i] = model.ReadingProgress{FanficID: row.FanficID, ChapterNumber: int(row.ChapterNumber), UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339)}
	}

	return result, nil
}

func (r *fanficDAO) SetReadingProgress(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetFanficReadingProgress(ctx, sqlcgen.SetFanficReadingProgressParams{
		UserID:        s.UserID,
		FanficID:      s.FanficID,
		ChapterNumber: clampInt32(s.ChapterNum),
	})
	if err != nil {
		return fmt.Errorf("set reading progress: %w", err)
	}

	return nil
}

func (r *fanficDAO) AppendCharacter(ctx context.Context, s spec.FanficCharacterAdd, tx ...*sql.Tx) (bool, error) {
	added, err := genQueries(r.db, tx).AppendFanficCharacter(ctx, sqlcgen.AppendFanficCharacterParams{
		FanficID:     s.FanficID,
		CharacterID:  s.CharacterID,
		PairingGroup: nullSmallInt(s.PairingGroup),
	})
	if err != nil {
		return false, fmt.Errorf("add character to story %s: %w", s.FanficID, err)
	}

	return added > 0, nil
}

func toStoryAuthors[T sqlcgen.ListStoriesInCategoryRow | sqlcgen.ListStoriesWithCharacterRow](rows []T) []model.StoryAuthor {
	out := make([]model.StoryAuthor, 0, len(rows))
	for _, row := range rows {
		story := sqlcgen.ListStoriesInCategoryRow(row)
		out = append(out, model.StoryAuthor{FanficID: story.ID, AuthorID: story.UserID, Title: story.Title})
	}

	return out
}

func (r *fanficDAO) RepointCategories(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RepointFanficCategories(ctx, sqlcgen.RepointFanficCategoriesParams{SourceID: s.SourceID, TargetID: s.TargetID}); err != nil {
		return fmt.Errorf("repoint fanfic categories: %w", err)
	}

	return nil
}

func (r *fanficDAO) DeleteCategoriesFor(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteFanficCategoriesFor(ctx, categoryID); err != nil {
		return fmt.Errorf("drop fanfic categories of %s: %w", categoryID, err)
	}

	return nil
}

func (r *fanficDAO) RepointCharacters(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RepointFanficCharacters(ctx, sqlcgen.RepointFanficCharactersParams{SourceID: s.SourceID, TargetID: s.TargetID}); err != nil {
		return fmt.Errorf("repoint fanfic characters: %w", err)
	}

	return nil
}

func (r *fanficDAO) DeleteCharactersFor(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteFanficCharactersFor(ctx, characterID); err != nil {
		return fmt.Errorf("remove character %s from stories: %w", characterID, err)
	}

	return nil
}

func (r *fanficDAO) ListStoriesInCategory(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error) {
	rows, err := genQueries(r.db, tx).ListStoriesInCategory(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("list stories in category %s: %w", categoryID, err)
	}

	return toStoryAuthors(rows), nil
}

func (r *fanficDAO) ListStoriesWithCharacter(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error) {
	rows, err := genQueries(r.db, tx).ListStoriesWithCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("list stories with character %s: %w", characterID, err)
	}

	return toStoryAuthors(rows), nil
}
