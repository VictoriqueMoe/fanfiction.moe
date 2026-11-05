package model

import (
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	FanficRow struct {
		ID                uuid.UUID
		UserID            uuid.UUID
		Title             string
		Summary           string
		Notes             string
		Rating            string
		Language          string
		Status            string
		IsOneshot         bool
		Visibility        string
		AllowDownload     bool
		CoverImageURL     string
		CoverThumbnailURL string
		WordCount         int
		ChapterCount      int
		ViewCount         int
		CommentCount      int
		KudosCount        int
		BookmarkCount     int
		PublishedAt       *string
		CreatedAt         string
		UpdatedAt         string
		AuthorUsername    string
		AuthorDisplayName string
		AuthorAvatarURL   string
		AuthorRole        string
	}

	FanficChapterRow struct {
		ID         uuid.UUID
		FanficID   uuid.UUID
		ChapterNum int
		Title      string
		Body       string
		WordCount  int
		CreatedAt  string
		UpdatedAt  string
	}

	FanficChapterSummaryRow struct {
		ID           uuid.UUID
		ChapterNum   int
		Title        string
		WordCount    int
		CommentCount int
	}

	ChapterPlace struct {
		FanficID   uuid.UUID
		ChapterNum int
	}

	FanficCategoryRow struct {
		ID   uuid.UUID
		Name string
		Kind string
	}

	FanficCharacterRow struct {
		ID           uuid.UUID
		Name         string
		IsOriginal   bool
		PairingGroup *int
	}

	FanficRelations struct {
		Warnings   []string
		Genres     []string
		Tags       []string
		Categories []FanficCategoryRow
		Characters []FanficCharacterRow
	}

	FanficWhole struct {
		Row       *FanficRow
		Relations FanficRelationsBatch
		Chapters  []FanficChapterRow
	}

	FanficRelationsBatch struct {
		Warnings   map[uuid.UUID][]string
		Genres     map[uuid.UUID][]string
		Tags       map[uuid.UUID][]string
		Categories map[uuid.UUID][]FanficCategoryRow
		Characters map[uuid.UUID][]FanficCharacterRow
	}

	LanguageRow struct {
		Code string
		Name string
	}

	ReadingProgressRow struct {
		FanficID      uuid.UUID
		ChapterNumber int
		UpdatedAt     string
	}

	FanficFacetCounts struct {
		Language      map[string]int
		Rating        map[string]int
		Status        map[string]int
		Genre         map[string]int
		Category      map[string]int
		CategoryNames map[string]string `json:"category_names"`
		Length        map[string]int
	}
)

func (b FanficRelationsBatch) For(fanficID uuid.UUID) FanficRelations {
	return FanficRelations{
		Warnings:   b.Warnings[fanficID],
		Genres:     b.Genres[fanficID],
		Tags:       b.Tags[fanficID],
		Categories: b.Categories[fanficID],
		Characters: b.Characters[fanficID],
	}
}

func (r *FanficRow) ToResponse(rel FanficRelations) dto.FanficResponse {
	categories := make([]dto.FanficCategory, len(rel.Categories))
	for i, c := range rel.Categories {
		categories[i] = dto.FanficCategory{ID: c.ID, Name: c.Name, Kind: c.Kind}
	}

	characters := make([]dto.FanficCharacter, len(rel.Characters))
	for i, c := range rel.Characters {
		characters[i] = dto.FanficCharacter{ID: c.ID, Name: c.Name, IsOriginal: c.IsOriginal, PairingGroup: c.PairingGroup}
	}

	return dto.FanficResponse{
		ID: r.ID,
		Author: dto.UserResponse{
			ID:          r.UserID,
			Username:    r.AuthorUsername,
			DisplayName: r.AuthorDisplayName,
			AvatarURL:   r.AuthorAvatarURL,
			Role:        role.Role(r.AuthorRole),
		},
		Title:             r.Title,
		Summary:           r.Summary,
		Rating:            r.Rating,
		Warnings:          orEmpty(rel.Warnings),
		Language:          r.Language,
		Status:            r.Status,
		IsOneshot:         r.IsOneshot,
		Visibility:        r.Visibility,
		CoverImageURL:     r.CoverImageURL,
		CoverThumbnailURL: r.CoverThumbnailURL,
		Categories:        categories,
		Characters:        characters,
		Genres:            orEmpty(rel.Genres),
		Tags:              orEmpty(rel.Tags),
		WordCount:         r.WordCount,
		ChapterCount:      r.ChapterCount,
		ViewCount:         r.ViewCount,
		CommentCount:      r.CommentCount,
		KudosCount:        r.KudosCount,
		BookmarkCount:     r.BookmarkCount,
		PublishedAt:       r.PublishedAt,
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}

func (r *FanficChapterSummaryRow) ToResponse() dto.FanficChapterSummary {
	return dto.FanficChapterSummary{
		ID:           r.ID,
		ChapterNum:   r.ChapterNum,
		Title:        r.Title,
		WordCount:    r.WordCount,
		CommentCount: r.CommentCount,
	}
}

func (c FanficFacetCounts) ToResponse() *dto.FanficFacets {
	return &dto.FanficFacets{
		Language:      c.Language,
		Rating:        c.Rating,
		Status:        c.Status,
		Genre:         c.Genre,
		Category:      c.Category,
		CategoryNames: c.CategoryNames,
		Length:        c.Length,
	}
}

func orEmpty(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}
