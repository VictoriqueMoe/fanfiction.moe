package dao

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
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
		Update(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (model.FanficUpdated, error)
		UpdateCoverImage(ctx context.Context, s spec.FanficCoverUpdate, tx ...*sql.Tx) error
		UpdateWordCount(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) error
		Touch(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) error
		LockProfileOrder(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) error
		LockStoriesOfAuthor(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) error
		ProfilePositionAt(ctx context.Context, authorID uuid.UUID, skip int, tx ...*sql.Tx) (*int, error)
		LowestProfilePosition(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) (*int, error)
		MoveOnProfile(ctx context.Context, id uuid.UUID, position int, tx ...*sql.Tx) error
		AppendCharacter(ctx context.Context, s spec.FanficCharacterAdd, tx ...*sql.Tx) (bool, error)
		RepointCategories(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		DeleteCategoriesFor(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error
		RepointCharacters(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		DeleteCharactersFor(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error
		ListStoriesInCategory(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error)
		RefileByCharacters(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) ([]model.StoryAuthor, error)
		ListStoriesWithCharacter(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error)
		ListWranglingStories(ctx context.Context, s spec.WranglingStoryQuery, tx ...*sql.Tx) ([]model.WranglingStory, int, error)
		ListWranglingStoryIDs(ctx context.Context, s spec.StorySelection, tx ...*sql.Tx) ([]uuid.UUID, error)
		ListCharactersOfStories(ctx context.Context, s spec.StoryCharacters, tx ...*sql.Tx) ([]model.StoryCharacter, error)
		RefileStories(ctx context.Context, s spec.StoryRepoint, tx ...*sql.Tx) ([]model.StoryAuthor, error)
		RepointStoryCharacters(ctx context.Context, s spec.StoryRepoint, tx ...*sql.Tx) error
		CountStoriesWithCharacter(ctx context.Context, s spec.CharacterStories, tx ...*sql.Tx) (int, error)
		Delete(ctx context.Context, s spec.OwnedDeletion, tx ...*sql.Tx) error
		DeleteAsAdmin(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Fanfic, error)
		LoadWhole(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.FanficWhole, error)
		GetUploadFanficID(ctx context.Context, url string, tx ...*sql.Tx) (*model.UploadFanfic, error)
		GetCoverImagePaths(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]string, error)
		AddUnusedImage(ctx context.Context, s spec.FanficImageUpload, tx ...*sql.Tx) error
		SetChapterImages(ctx context.Context, s spec.ChapterImages, tx ...*sql.Tx) ([]string, error)
		ListOwnedImages(ctx context.Context, s spec.ImageOwnership, tx ...*sql.Tx) ([]string, error)
		ExpireUnusedImages(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) ([]string, error)
		ListImagesOnlyInFanfic(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]string, error)
		ListImagesOnlyInChapter(ctx context.Context, chapterID uuid.UUID, tx ...*sql.Tx) ([]string, error)
		ListImageUses(ctx context.Context, url string, tx ...*sql.Tx) ([]model.FanficImageUse, error)

		List(ctx context.Context, q spec.FanficListFilter, tx ...*sql.Tx) ([]model.FanficSummary, int, *model.FanficFacetCounts, error)
		CountHidden(ctx context.Context, q spec.FanficListFilter, tx ...*sql.Tx) (int, error)

		GetRelationsBatch(ctx context.Context, fanficIDs []uuid.UUID, tx ...*sql.Tx) (model.FanficRelationsBatch, error)
		ReplaceRelations(ctx context.Context, fanficID uuid.UUID, s spec.FanficRelations, tx ...*sql.Tx) error
		GetCountState(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) (*model.FanficCountState, error)
		LockTags(ctx context.Context, names []string, tx ...*sql.Tx) error
		LockTagsOf(ctx context.Context, fanficIDs []uuid.UUID, tx ...*sql.Tx) error
		LockStoryRows(ctx context.Context, s spec.CountLocks, tx ...*sql.Tx) error

		CreateChapter(ctx context.Context, s spec.NewChapter, tx ...*sql.Tx) (*model.FanficChapter, error)
		UpdateChapter(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) error
		DeleteChapter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		GetChapter(ctx context.Context, s spec.FanficChapterLookup, tx ...*sql.Tx) (*model.StoryChapter, error)
		GetNextChapterNumber(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) (int, error)
		GetChapterRef(ctx context.Context, chapterID uuid.UUID, tx ...*sql.Tx) (*model.ChapterRef, error)

		GetLanguages(ctx context.Context, tx ...*sql.Tx) ([]model.Language, error)
		ListIDsByAuthor(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		ListSitemapStarts(ctx context.Context, every int, tx ...*sql.Tx) ([]model.SitemapStart, error)
		ListSitemap(ctx context.Context, start model.SitemapStart, limit int, tx ...*sql.Tx) ([]model.SitemapStory, error)
		GetGenres(ctx context.Context, tx ...*sql.Tx) ([]string, error)
		CreateGenre(ctx context.Context, name string, tx ...*sql.Tx) error
		SuggestTags(ctx context.Context, s spec.TagSuggestionQuery, tx ...*sql.Tx) ([]model.TagUse, error)

		RecordView(ctx context.Context, s spec.ViewRecord, tx ...*sql.Tx) (bool, error)
		IncrementViewCount(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		AddViewCounts(ctx context.Context, s spec.ViewCounts, tx ...*sql.Tx) error
		DeleteViewsBefore(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) (int64, error)
		GetReadingProgress(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (*model.ReadingProgress, error)
		ListReadingProgress(ctx context.Context, s spec.ReadingProgressList, tx ...*sql.Tx) ([]model.ReadingProgress, error)
		ListReadingShelf(ctx context.Context, s spec.ReadingShelfPage, tx ...*sql.Tx) (shelf []model.ReadingProgress, total, hidden int, err error)
		SetReadingProgress(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) (model.ReadingProgress, error)
		MarkReadThrough(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) (model.ReadingProgress, error)
		MarkUnreadFrom(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) (*model.ReadingProgress, error)
		DeleteReadingProgress(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) error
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
		Anonymous:     row.Anonymous,
		Cover:         model.Image{URL: row.CoverImageUrl, ThumbnailURL: row.CoverThumbnailUrl},
		CoverCaption:  row.CoverCaption,
		WordCount:     int(row.WordCount),
		ChapterCount:  int(row.ChapterCount),
		ViewCount:     int(row.ViewCount),
		CommentCount:  int(row.CommentCount),
		KudosCount:    int(row.KudosCount),
		BookmarkCount: int(row.BookmarkCount),
		PublishedAt:   nullTimeToStringPtr(row.PublishedAt),
		CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     row.UpdatedAt.UTC().Format(time.RFC3339),
		EditedAt:      row.EditedAt.UTC().Format(time.RFC3339),
		AllowKudos:    row.AuthorAllowKudos,
		Relations:     model.FanficRelations{Warnings: row.Warnings, Genres: row.Genres, Tags: row.Tags},
	}

	if err := json.Unmarshal(row.Categories, &fanfic.Relations.Categories); err != nil {
		return nil, fmt.Errorf("read categories of fanfic %s: %w", row.ID, err)
	}

	if err := json.Unmarshal(row.Characters, &fanfic.Relations.Characters); err != nil {
		return nil, fmt.Errorf("read characters of fanfic %s: %w", row.ID, err)
	}

	if err := json.Unmarshal(row.Pairings, &fanfic.Relations.Pairings); err != nil {
		return nil, fmt.Errorf("read pairings of fanfic %s: %w", row.ID, err)
	}

	if err := json.Unmarshal(row.Chapters, &fanfic.Chapters); err != nil {
		return nil, fmt.Errorf("read chapters of fanfic %s: %w", row.ID, err)
	}

	return fanfic, nil
}

func toFanficChapterRow(row sqlcgen.FanficChapter) model.FanficChapter {
	return model.FanficChapter{
		ID:          row.ID,
		FanficID:    row.FanficID,
		ChapterNum:  int(row.ChapterNumber),
		Title:       row.Title,
		Body:        row.Body,
		NotesBefore: row.NotesBefore,
		NotesAfter:  row.NotesAfter,
		WordCount:   int(row.WordCount),
		CreatedAt:   row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   row.UpdatedAt.UTC().Format(time.RFC3339),
	}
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
		Anonymous:     s.Anonymous,
		CoverCaption:  s.CoverCaption,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create fanfic: %w", err)
	}

	return id, nil
}

func (r *fanficDAO) Update(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (model.FanficUpdated, error) {
	queries := genQueries(r.db, tx)

	var (
		updated model.FanficUpdated
		err     error
	)

	if s.AsAdmin {
		var row sqlcgen.UpdateFanficAsAdminRow
		row, err = queries.UpdateFanficAsAdmin(ctx, sqlcgen.UpdateFanficAsAdminParams{
			Title:         s.Title,
			Summary:       s.Summary,
			Notes:         s.Notes,
			Rating:        s.Rating,
			Language:      s.Language,
			Status:        s.Status,
			IsOneshot:     s.IsOneshot,
			Visibility:    s.Visibility,
			AllowDownload: s.AllowDownload,
			Anonymous:     s.Anonymous,
			CoverCaption:  s.CoverCaption,
			ID:            s.ID,
		})
		updated = model.FanficUpdated(row)
	} else {
		var row sqlcgen.UpdateFanficAsOwnerRow
		row, err = queries.UpdateFanficAsOwner(ctx, sqlcgen.UpdateFanficAsOwnerParams{
			Title:         s.Title,
			Summary:       s.Summary,
			Notes:         s.Notes,
			Rating:        s.Rating,
			Language:      s.Language,
			Status:        s.Status,
			IsOneshot:     s.IsOneshot,
			Visibility:    s.Visibility,
			AllowDownload: s.AllowDownload,
			Anonymous:     s.Anonymous,
			CoverCaption:  s.CoverCaption,
			ID:            s.ID,
			UserID:        s.UserID,
		})
		updated = model.FanficUpdated(row)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return model.FanficUpdated{}, fmt.Errorf("fanfic not found or not owned: %w", daoerr.ErrNotFound)
	}
	if err != nil {
		return model.FanficUpdated{}, fmt.Errorf("update fanfic: %w", err)
	}

	return updated, nil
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

func (r *fanficDAO) Touch(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).TouchFanfic(ctx, fanficID); err != nil {
		return fmt.Errorf("touch fanfic: %w", err)
	}

	return nil
}

func (r *fanficDAO) LockProfileOrder(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).LockProfileOrder(ctx, authorID); err != nil {
		return fmt.Errorf("lock profile order: %w", err)
	}

	return nil
}

func (r *fanficDAO) LockStoriesOfAuthor(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).LockFanficsOfAuthor(ctx, authorID); err != nil {
		return fmt.Errorf("lock fanfics of author: %w", err)
	}

	return nil
}

func (r *fanficDAO) ProfilePositionAt(ctx context.Context, authorID uuid.UUID, skip int, tx ...*sql.Tx) (*int, error) {
	position, err := genQueries(r.db, tx).GetProfilePositionAt(ctx, sqlcgen.GetProfilePositionAtParams{UserID: authorID, Skip: clampInt32(skip)})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get profile position: %w", err)
	}

	found := int(position)

	return &found, nil
}

func (r *fanficDAO) LowestProfilePosition(ctx context.Context, authorID uuid.UUID, tx ...*sql.Tx) (*int, error) {
	position, err := genQueries(r.db, tx).GetLowestProfilePosition(ctx, authorID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get lowest profile position: %w", err)
	}

	found := int(position)

	return &found, nil
}

func (r *fanficDAO) MoveOnProfile(ctx context.Context, id uuid.UUID, position int, tx ...*sql.Tx) error {
	moved, err := genQueries(r.db, tx).MoveFanficOnProfile(ctx, sqlcgen.MoveFanficOnProfileParams{ID: id, Position: int32(position)})
	if err != nil {
		return fmt.Errorf("move fanfic on profile: %w", err)
	}
	if moved == 0 {
		return fmt.Errorf("move fanfic on profile: %w", daoerr.ErrNotFound)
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

func (r *fanficDAO) AddUnusedImage(ctx context.Context, s spec.FanficImageUpload, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddFanficUnusedImage(ctx, sqlcgen.AddFanficUnusedImageParams{Url: s.URL, UserID: s.UserID}); err != nil {
		return fmt.Errorf("add unused story picture: %w", err)
	}

	return nil
}

func (r *fanficDAO) SetChapterImages(ctx context.Context, s spec.ChapterImages, tx ...*sql.Tx) ([]string, error) {
	removed, err := genQueries(r.db, tx).SetFanficChapterImages(ctx, sqlcgen.SetFanficChapterImagesParams{
		ChapterID: s.ChapterID,
		Urls:      s.URLs,
		OwnerIds:  []uuid.UUID{s.AuthorID, s.EditorID},
	})
	if err != nil {
		return nil, fmt.Errorf("set chapter pictures: %w", err)
	}

	return removed, nil
}

func (r *fanficDAO) ExpireUnusedImages(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) ([]string, error) {
	expired, err := genQueries(r.db, tx).ExpireFanficUnusedImages(ctx, cutoff)
	if err != nil {
		return nil, fmt.Errorf("expire unused story pictures: %w", err)
	}

	return expired, nil
}

func (r *fanficDAO) ListImagesOnlyInFanfic(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	urls, err := genQueries(r.db, tx).ListFanficImagesOnlyIn(ctx, fanficID)
	if err != nil {
		return nil, fmt.Errorf("list pictures only in story %s: %w", fanficID, err)
	}

	return urls, nil
}

func (r *fanficDAO) ListImagesOnlyInChapter(ctx context.Context, chapterID uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	urls, err := genQueries(r.db, tx).ListChapterImagesOnlyIn(ctx, chapterID)
	if err != nil {
		return nil, fmt.Errorf("list pictures only in chapter %s: %w", chapterID, err)
	}

	return urls, nil
}

func (r *fanficDAO) ListOwnedImages(ctx context.Context, s spec.ImageOwnership, tx ...*sql.Tx) ([]string, error) {
	owned, err := genQueries(r.db, tx).ListOwnedFanficImages(ctx, sqlcgen.ListOwnedFanficImagesParams{OwnerIds: s.OwnerIDs, Urls: s.URLs})
	if err != nil {
		return nil, fmt.Errorf("list owned story pictures: %w", err)
	}

	return owned, nil
}

func (r *fanficDAO) ListImageUses(ctx context.Context, url string, tx ...*sql.Tx) ([]model.FanficImageUse, error) {
	rows, err := genQueries(r.db, tx).ListFanficImageUses(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("list story picture uses: %w", err)
	}

	uses := make([]model.FanficImageUse, 0, len(rows))
	for _, row := range rows {
		uses = append(uses, model.FanficImageUse{AuthorID: row.UserID, Status: row.Status, Visibility: row.Visibility, Unused: row.Unused})
	}

	return uses, nil
}

func (r *fanficDAO) List(ctx context.Context, q spec.FanficListFilter, tx ...*sql.Tx) ([]model.FanficSummary, int, *model.FanficFacetCounts, error) {
	if q.CategoryID != nil {
		current, err := genQueries(r.db, tx).CurrentCategoryID(ctx, *q.CategoryID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, nil, nil
		}
		if err != nil {
			return nil, 0, nil, fmt.Errorf("find the current fandom: %w", err)
		}

		q.CategoryID = &current
	}

	list := dynamicsql.NewFanficList(r.db)

	fanfics, err := list.Page(ctx, q, tx...)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("list fanfics: %w", err)
	}

	if len(fanfics) == 0 {
		return nil, 0, nil, nil
	}

	total, err := list.Count(ctx, q, tx...)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("count fanfics: %w", err)
	}

	if !q.WithFacets {
		return fanfics, total, nil, nil
	}

	raw, err := list.Facets(ctx, q, tx...)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("fanfic facets: %w", err)
	}

	var facets model.FanficFacetCounts
	if err := json.Unmarshal(raw, &facets); err != nil {
		return nil, 0, nil, fmt.Errorf("decode fanfic facets: %w", err)
	}

	return fanfics, total, &facets, nil
}

func (r *fanficDAO) CountHidden(ctx context.Context, q spec.FanficListFilter, tx ...*sql.Tx) (int, error) {
	if q.CategoryID != nil {
		current, err := genQueries(r.db, tx).CurrentCategoryID(ctx, *q.CategoryID)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		if err != nil {
			return 0, fmt.Errorf("find the current fandom: %w", err)
		}

		q.CategoryID = &current
	}

	q.Hidden = true

	hidden, err := dynamicsql.NewFanficList(r.db).Count(ctx, q, tx...)
	if err != nil {
		return 0, fmt.Errorf("count hidden fanfics: %w", err)
	}

	return hidden, nil
}

func (r *fanficDAO) GetRelationsBatch(ctx context.Context, fanficIDs []uuid.UUID, tx ...*sql.Tx) (model.FanficRelationsBatch, error) {
	batch := model.FanficRelationsBatch{
		Warnings:   map[uuid.UUID][]string{},
		Genres:     map[uuid.UUID][]string{},
		Tags:       map[uuid.UUID][]string{},
		Categories: map[uuid.UUID][]model.FanficCategory{},
		Characters: map[uuid.UUID][]model.FanficCharacter{},
		Pairings:   map[uuid.UUID][]model.FanficPairing{},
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
			ID:         row.ID,
			CategoryID: row.CategoryID,
			Name:       row.Name,
			IsOriginal: row.IsOriginal,
			FanMade:    row.FanMade,
		})
	}

	pairings, err := queries.GetFanficPairingsBatch(ctx, fanficIDs)
	if err != nil {
		return batch, fmt.Errorf("get fanfic pairings: %w", err)
	}
	for i, row := range pairings {
		if i == 0 || pairings[i-1].FanficID != row.FanficID || pairings[i-1].Position != row.Position {
			batch.Pairings[row.FanficID] = append(batch.Pairings[row.FanficID], model.FanficPairing{Kind: model.PairingKind(row.Kind), Side: row.Side})
		}

		story := batch.Pairings[row.FanficID]
		last := &story[len(story)-1]
		last.CharacterIDs = append(last.CharacterIDs, row.CharacterID)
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

		tags := s.Tags
		if tags == nil {
			tags = []string{}
		}
		if err := queries.RemoveFanficTags(ctx, sqlcgen.RemoveFanficTagsParams{FanficID: fanficID, Names: tags}); err != nil {
			return fmt.Errorf("remove fanfic tags: %w", err)
		}
		if err := queries.OrderFanficTags(ctx, sqlcgen.OrderFanficTagsParams{FanficID: fanficID, Names: tags}); err != nil {
			return fmt.Errorf("order fanfic tags: %w", err)
		}
		if err := queries.AddFanficTags(ctx, sqlcgen.AddFanficTagsParams{FanficID: fanficID, Names: tags}); err != nil {
			return fmt.Errorf("add fanfic tags: %w", err)
		}

		filed, err := queries.ListFanficCategoryIDs(ctx, fanficID)
		if err != nil {
			return fmt.Errorf("list fanfic categories: %w", err)
		}

		if !slices.Equal(filed, s.CategoryIDs) {
			if err := queries.DeleteFanficCategories(ctx, fanficID); err != nil {
				return fmt.Errorf("delete fanfic categories: %w", err)
			}
			filingOrder := make([]int, len(s.CategoryIDs))
			for position := range filingOrder {
				filingOrder[position] = position
			}

			slices.SortFunc(filingOrder, func(a, b int) int {
				return bytes.Compare(s.CategoryIDs[a][:], s.CategoryIDs[b][:])
			})

			for _, i := range filingOrder {
				categoryID := s.CategoryIDs[i]
				err := queries.AddFanficCategory(ctx, sqlcgen.AddFanficCategoryParams{FanficID: fanficID, CategoryID: categoryID, Position: int16(i)})
				if isForeignKeyViolation(err) {
					return fmt.Errorf("add fanfic category %s: %w", categoryID, daoerr.ErrNotFound)
				}
				if err != nil {
					return fmt.Errorf("add fanfic category: %w", err)
				}
			}
		}

		if err := queries.RefreshFanficCatalogueScopes(ctx, fanficID); err != nil {
			return fmt.Errorf("refresh fanfic catalogue scopes: %w", err)
		}

		if err := queries.DeleteFanficPairings(ctx, fanficID); err != nil {
			return fmt.Errorf("delete fanfic pairings: %w", err)
		}
		if err := queries.DeleteFanficCharacters(ctx, fanficID); err != nil {
			return fmt.Errorf("delete fanfic characters: %w", err)
		}
		for i, character := range s.Characters {
			err := queries.AddFanficCharacter(ctx, sqlcgen.AddFanficCharacterParams{FanficID: fanficID, CharacterID: character.CharacterID, Position: int16(i)})
			if isForeignKeyViolation(err) {
				return fmt.Errorf("add fanfic character %s: %w", character.CharacterID, daoerr.ErrNotFound)
			}
			if err != nil {
				return fmt.Errorf("add fanfic character: %w", err)
			}
		}

		for position, pairing := range s.Pairings {
			err := queries.AddFanficPairing(ctx, sqlcgen.AddFanficPairingParams{FanficID: fanficID, Position: int16(position), Kind: string(pairing.Kind), Side: pairing.Side})
			if err != nil {
				return fmt.Errorf("add fanfic pairing: %w", err)
			}

			for _, member := range pairing.Members {
				err := queries.AddFanficPairingCharacter(ctx, sqlcgen.AddFanficPairingCharacterParams{FanficID: fanficID, Position: int16(position), CharacterID: s.Characters[member].CharacterID})
				if err != nil {
					return fmt.Errorf("add fanfic pairing character: %w", err)
				}
			}
		}

		return nil
	})
}

func (r *fanficDAO) GetCountState(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) (*model.FanficCountState, error) {
	row, err := genQueries(r.db, tx).GetFanficCountState(ctx, fanficID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get fanfic count state: %w", err)
	}

	return &model.FanficCountState{
		AuthorID:    row.UserID,
		Status:      row.Status,
		Rating:      row.Rating,
		Visibility:  row.Visibility,
		Tags:        row.Tags,
		CategoryIDs: row.CategoryIds,
	}, nil
}

func (r *fanficDAO) LockTags(ctx context.Context, names []string, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).LockTags(ctx, names); err != nil {
		return fmt.Errorf("lock tags: %w", err)
	}

	return nil
}

func (r *fanficDAO) LockTagsOf(ctx context.Context, fanficIDs []uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).LockTagsOfFanfics(ctx, fanficIDs); err != nil {
		return fmt.Errorf("lock tags of fanfics: %w", err)
	}

	return nil
}

func (r *fanficDAO) AddViewCounts(ctx context.Context, s spec.ViewCounts, tx ...*sql.Tx) error {
	queries := genQueries(r.db, tx)

	if err := queries.LockFanficsForViews(ctx, s.FanficIDs); err != nil {
		return fmt.Errorf("lock fanfics for views: %w", err)
	}

	if err := queries.AddFanficViewCounts(ctx, sqlcgen.AddFanficViewCountsParams{FanficIds: s.FanficIDs, Views: s.Views}); err != nil {
		return fmt.Errorf("add fanfic view counts: %w", err)
	}

	return nil
}

func (r *fanficDAO) LockStoryRows(ctx context.Context, s spec.CountLocks, tx ...*sql.Tx) error {
	queries := genQueries(r.db, tx)

	if err := queries.LockFanficChaptersForCounting(ctx, sqlcgen.LockFanficChaptersForCountingParams{FanficIds: s.StoryIDs, ReactedBy: s.ReactedBy}); err != nil {
		return fmt.Errorf("lock fanfic chapters for counting: %w", err)
	}

	if err := queries.LockFanficsForCounting(ctx, sqlcgen.LockFanficsForCountingParams{FanficIds: s.StoryIDs, ReactedBy: s.ReactedBy}); err != nil {
		return fmt.Errorf("lock fanfics for counting: %w", err)
	}

	return nil
}

func (r *fanficDAO) CreateChapter(ctx context.Context, s spec.NewChapter, tx ...*sql.Tx) (*model.FanficChapter, error) {
	row, err := genQueries(r.db, tx).CreateFanficChapter(ctx, sqlcgen.CreateFanficChapterParams{
		FanficID:        s.FanficID,
		ChapterNumber:   clampInt32(s.ChapterNum),
		Title:           s.Title,
		Body:            s.Body,
		WordCount:       clampInt32(s.WordCount),
		NotesBefore:     s.NotesBefore,
		NotesAfter:      s.NotesAfter,
		WaitingPictures: clampInt32(s.WaitingPictures),
	})
	if err != nil {
		return nil, fmt.Errorf("create fanfic chapter: %w", err)
	}

	return new(toFanficChapterRow(row)), nil
}

func (r *fanficDAO) UpdateChapter(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpdateFanficChapter(ctx, sqlcgen.UpdateFanficChapterParams{
		Title:           s.Title,
		Body:            s.Body,
		WordCount:       clampInt32(s.WordCount),
		NotesBefore:     s.NotesBefore,
		NotesAfter:      s.NotesAfter,
		WaitingPictures: clampInt32(s.WaitingPictures),
		ID:              s.ID,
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
			ID:          *row.ID,
			FanficID:    *row.FanficID,
			ChapterNum:  int(row.ChapterNumber.Int32),
			Title:       row.Title.String,
			Body:        row.Body.String,
			NotesBefore: row.NotesBefore.String,
			NotesAfter:  row.NotesAfter.String,
			WordCount:   int(row.WordCount.Int32),
			CreatedAt:   row.CreatedAt.Time.UTC().Format(time.RFC3339),
			UpdatedAt:   row.UpdatedAt.Time.UTC().Format(time.RFC3339),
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

func (r *fanficDAO) ListSitemapStarts(ctx context.Context, every int, tx ...*sql.Tx) ([]model.SitemapStart, error) {
	rows, err := genQueries(r.db, tx).ListSitemapFanficStarts(ctx, int64(every))
	if err != nil {
		return nil, fmt.Errorf("list sitemap file starts: %w", err)
	}

	starts := make([]model.SitemapStart, 0, len(rows))
	for _, row := range rows {
		starts = append(starts, model.SitemapStart{CreatedAt: row.CreatedAt, ID: row.ID})
	}

	return starts, nil
}

func (r *fanficDAO) ListSitemap(ctx context.Context, start model.SitemapStart, limit int, tx ...*sql.Tx) ([]model.SitemapStory, error) {
	rows, err := genQueries(r.db, tx).ListSitemapFanfics(ctx, sqlcgen.ListSitemapFanficsParams{StartCreatedAt: start.CreatedAt, StartID: start.ID, RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("list sitemap stories: %w", err)
	}

	stories := make([]model.SitemapStory, 0, len(rows))
	for _, row := range rows {
		stories = append(stories, model.SitemapStory{ID: row.ID, EditedAt: row.EditedAt})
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

func (r *fanficDAO) SuggestTags(ctx context.Context, s spec.TagSuggestionQuery, tx ...*sql.Tx) ([]model.TagUse, error) {
	rows, err := genQueries(r.db, tx).SuggestFanficTags(ctx, sqlcgen.SuggestFanficTagsParams{
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		Reader:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		RowLimit:     clampInt32(s.Limit),
	})
	if err != nil {
		return nil, fmt.Errorf("suggest tags: %w", err)
	}

	tags := make([]model.TagUse, 0, len(rows))
	for _, row := range rows {
		tags = append(tags, model.TagUse{Tag: row.Tag, StoryCount: int(row.StoryCount), HiddenCount: int(row.HiddenCount)})
	}

	return tags, nil
}

func (r *fanficDAO) DeleteViewsBefore(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) (int64, error) {
	deleted, err := genQueries(r.db, tx).DeleteFanficViewsBefore(ctx, cutoff)
	if err != nil {
		return 0, fmt.Errorf("prune fanfic views: %w", err)
	}

	return deleted, nil
}

func readingProgress(fanficID uuid.UUID, chapter, readThrough int32, updated time.Time) model.ReadingProgress {
	return model.ReadingProgress{
		FanficID:      fanficID,
		ChapterNumber: int(chapter),
		ReadThrough:   int(readThrough),
		UpdatedAt:     updated.UTC().Format(time.RFC3339),
	}
}

func (r *fanficDAO) GetReadingProgress(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (*model.ReadingProgress, error) {
	row, err := genQueries(r.db, tx).GetFanficReadingProgress(ctx, sqlcgen.GetFanficReadingProgressParams{
		UserID:   s.UserID,
		FanficID: s.FanficID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get reading progress: %w", err)
	}

	progress := readingProgress(s.FanficID, row.ChapterNumber, row.ReadThrough, row.UpdatedAt)

	return &progress, nil
}

func (r *fanficDAO) ListReadingShelf(ctx context.Context, s spec.ReadingShelfPage, tx ...*sql.Tx) ([]model.ReadingProgress, int, int, error) {
	queries := genQueries(r.db, tx)

	counted, err := queries.CountReadingShelf(ctx, sqlcgen.CountReadingShelfParams{
		UserID:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		Finished:     s.Finished,
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("count reading shelf: %w", err)
	}

	rows, err := queries.ListReadingShelf(ctx, sqlcgen.ListReadingShelfParams{
		UserID:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		Finished:     s.Finished,
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		RowLimit:     clampInt32(s.Limit),
		RowOffset:    clampInt32(s.Offset),
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("list reading shelf: %w", err)
	}

	shelf := make([]model.ReadingProgress, 0, len(rows))
	for _, row := range rows {
		shelf = append(shelf, readingProgress(row.FanficID, row.ChapterNumber, row.ReadThrough, row.UpdatedAt))
	}

	return shelf, int(counted.Shown), int(counted.Hidden), nil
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
		result[i] = readingProgress(row.FanficID, row.ChapterNumber, row.ReadThrough, row.UpdatedAt)
	}

	return result, nil
}

func (r *fanficDAO) SetReadingProgress(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) (model.ReadingProgress, error) {
	row, err := genQueries(r.db, tx).SetFanficReadingProgress(ctx, sqlcgen.SetFanficReadingProgressParams{
		UserID:        s.UserID,
		FanficID:      s.FanficID,
		ChapterNumber: clampInt32(s.ChapterNum),
	})
	if err != nil {
		return model.ReadingProgress{}, fmt.Errorf("set reading progress: %w", err)
	}

	return readingProgress(s.FanficID, row.ChapterNumber, row.ReadThrough, row.UpdatedAt), nil
}

func (r *fanficDAO) MarkReadThrough(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) (model.ReadingProgress, error) {
	row, err := genQueries(r.db, tx).MarkFanficReadThrough(ctx, sqlcgen.MarkFanficReadThroughParams{
		UserID:      s.UserID,
		FanficID:    s.FanficID,
		ReadThrough: clampInt32(s.ChapterNum),
	})
	if err != nil {
		return model.ReadingProgress{}, fmt.Errorf("mark read through: %w", err)
	}

	return readingProgress(s.FanficID, row.ChapterNumber, row.ReadThrough, row.UpdatedAt), nil
}

func (r *fanficDAO) MarkUnreadFrom(ctx context.Context, s spec.FanficReadingProgress, tx ...*sql.Tx) (*model.ReadingProgress, error) {
	row, err := genQueries(r.db, tx).MarkFanficUnreadFrom(ctx, sqlcgen.MarkFanficUnreadFromParams{
		UserID:      s.UserID,
		FanficID:    s.FanficID,
		FromChapter: clampInt32(s.ChapterNum),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("mark unread from: %w", err)
	}

	progress := readingProgress(s.FanficID, row.ChapterNumber, row.ReadThrough, row.UpdatedAt)

	return &progress, nil
}

func (r *fanficDAO) DeleteReadingProgress(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).DeleteFanficReadingProgress(ctx, sqlcgen.DeleteFanficReadingProgressParams{
		UserID:   s.UserID,
		FanficID: s.FanficID,
	})
	if err != nil {
		return fmt.Errorf("delete reading progress: %w", err)
	}

	return nil
}

func (r *fanficDAO) AppendCharacter(ctx context.Context, s spec.FanficCharacterAdd, tx ...*sql.Tx) (bool, error) {
	queries := genQueries(r.db, tx)

	added, err := queries.AppendFanficCharacter(ctx, sqlcgen.AppendFanficCharacterParams{FanficID: s.FanficID, CharacterID: s.CharacterID})
	if err != nil {
		return false, fmt.Errorf("add character to story %s: %w", s.FanficID, err)
	}

	if added == 0 || len(s.Pairings) == 0 {
		return added > 0, nil
	}

	if err := queries.JoinFanficPairings(ctx, sqlcgen.JoinFanficPairingsParams{FanficID: s.FanficID, CharacterID: s.CharacterID, Positions: smallInts(s.Pairings)}); err != nil {
		return false, fmt.Errorf("add character to the pairings of story %s: %w", s.FanficID, err)
	}

	return true, nil
}

func toStoryAuthors[T sqlcgen.ListStoriesInCategoryRow | sqlcgen.ListStoriesWithCharacterRow | sqlcgen.RefileStoriesByCharactersRow | sqlcgen.RefileFanficsToCategoryRow](rows []T) []model.StoryAuthor {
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
	queries := genQueries(r.db, tx)

	if err := queries.RepointFanficCharacters(ctx, sqlcgen.RepointFanficCharactersParams{SourceID: s.SourceID, TargetID: s.TargetID}); err != nil {
		return fmt.Errorf("repoint fanfic characters: %w", err)
	}

	if err := queries.RepointFanficPairingCharacters(ctx, sqlcgen.RepointFanficPairingCharactersParams{SourceID: s.SourceID, TargetID: s.TargetID}); err != nil {
		return fmt.Errorf("repoint fanfic pairing characters: %w", err)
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

func (r *fanficDAO) RefileByCharacters(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) ([]model.StoryAuthor, error) {
	rows, err := genQueries(r.db, tx).RefileStoriesByCharacters(ctx, sqlcgen.RefileStoriesByCharactersParams{SourceID: s.SourceID, TargetID: s.TargetID})
	if err != nil {
		return nil, fmt.Errorf("refile stories from %s by their characters: %w", s.SourceID, err)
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

func (r *fanficDAO) ListWranglingStories(ctx context.Context, s spec.WranglingStoryQuery, tx ...*sql.Tx) ([]model.WranglingStory, int, error) {
	queries := genQueries(r.db, tx)

	prefix := dynamicsql.PrefixQuery(s.Search)

	total, err := queries.CountWranglingStories(ctx, sqlcgen.CountWranglingStoriesParams{CategoryID: s.CategoryID, Author: s.Author, Search: s.Search, SearchPrefix: prefix})
	if err != nil {
		return nil, 0, fmt.Errorf("count stories in category %s: %w", s.CategoryID, err)
	}

	rows, err := queries.ListWranglingStories(ctx, sqlcgen.ListWranglingStoriesParams{
		CategoryID:   s.CategoryID,
		Author:       s.Author,
		Search:       s.Search,
		SearchPrefix: prefix,
		RowLimit:     int32(s.Limit),
		RowOffset:    int32(s.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list stories in category %s: %w", s.CategoryID, err)
	}

	out := make([]model.WranglingStory, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.WranglingStory{
			ID:                row.ID,
			Title:             row.Title,
			Status:            row.Status,
			CreatedAt:         row.CreatedAt,
			AuthorUsername:    row.AuthorUsername,
			AuthorDisplayName: row.AuthorDisplayName,
			CharacterNames:    row.CharacterNames,
		})
	}

	return out, int(total), nil
}

func (r *fanficDAO) ListWranglingStoryIDs(ctx context.Context, s spec.StorySelection, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListWranglingStoryIDs(ctx, sqlcgen.ListWranglingStoryIDsParams{
		CategoryID:   s.CategoryID,
		FanficIds:    s.FanficIDs,
		Author:       s.Author,
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
	})
	if err != nil {
		return nil, fmt.Errorf("list chosen stories in category %s: %w", s.CategoryID, err)
	}

	return ids, nil
}

func (r *fanficDAO) ListCharactersOfStories(ctx context.Context, s spec.StoryCharacters, tx ...*sql.Tx) ([]model.StoryCharacter, error) {
	rows, err := genQueries(r.db, tx).ListCharactersOfStories(ctx, sqlcgen.ListCharactersOfStoriesParams{CategoryID: s.CategoryID, FanficIds: s.FanficIDs})
	if err != nil {
		return nil, fmt.Errorf("list characters of stories in category %s: %w", s.CategoryID, err)
	}

	out := make([]model.StoryCharacter, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.StoryCharacter{ID: row.ID, Name: row.Name, Status: row.Status, Official: row.Official, StoryCount: int(row.StoryCount)})
	}

	return out, nil
}

func (r *fanficDAO) RefileStories(ctx context.Context, s spec.StoryRepoint, tx ...*sql.Tx) ([]model.StoryAuthor, error) {
	rows, err := genQueries(r.db, tx).RefileFanficsToCategory(ctx, sqlcgen.RefileFanficsToCategoryParams{SourceID: s.SourceID, TargetID: s.TargetID, FanficIds: s.FanficIDs})
	if err != nil {
		return nil, fmt.Errorf("refile stories from %s to %s: %w", s.SourceID, s.TargetID, err)
	}

	return toStoryAuthors(rows), nil
}

func (r *fanficDAO) RepointStoryCharacters(ctx context.Context, s spec.StoryRepoint, tx ...*sql.Tx) error {
	queries := genQueries(r.db, tx)

	if err := queries.JoinStoryPairingsAs(ctx, sqlcgen.JoinStoryPairingsAsParams{SourceID: s.SourceID, TargetID: s.TargetID, FanficIds: s.FanficIDs}); err != nil {
		return fmt.Errorf("join story pairings as %s: %w", s.TargetID, err)
	}

	if err := queries.RepointStoryCharacters(ctx, sqlcgen.RepointStoryCharactersParams{SourceID: s.SourceID, TargetID: s.TargetID, FanficIds: s.FanficIDs}); err != nil {
		return fmt.Errorf("repoint story characters to %s: %w", s.TargetID, err)
	}

	if err := queries.DeleteStoryCharacters(ctx, sqlcgen.DeleteStoryCharactersParams{CharacterID: s.SourceID, FanficIds: s.FanficIDs}); err != nil {
		return fmt.Errorf("remove character %s from moved stories: %w", s.SourceID, err)
	}

	return nil
}

func (r *fanficDAO) CountStoriesWithCharacter(ctx context.Context, s spec.CharacterStories, tx ...*sql.Tx) (int, error) {
	count, err := genQueries(r.db, tx).CountStoriesWithCharacter(ctx, sqlcgen.CountStoriesWithCharacterParams{CharacterID: s.CharacterID, ExceptIds: s.ExceptIDs})
	if err != nil {
		return 0, fmt.Errorf("count stories with character %s: %w", s.CharacterID, err)
	}

	return int(count), nil
}
