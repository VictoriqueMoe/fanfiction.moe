package model

import (
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

const (
	FanficStatusDraft        = "draft"
	FanficStatusComplete     = "complete"
	FanficVisibilityUnlisted = "unlisted"
)

type (
	FanficSummary struct {
		ID            uuid.UUID
		Author        UserSummary
		Title         string
		Summary       string
		Notes         string
		Rating        string
		Language      string
		Status        string
		IsOneshot     bool
		Visibility    string
		AllowDownload bool
		Anonymous     bool
		Cover         Image
		CoverCaption  string
		WordCount     int
		ChapterCount  int
		ViewCount     int
		CommentCount  int
		KudosCount    int
		BookmarkCount int
		PublishedAt   *string
		CreatedAt     string
		UpdatedAt     string
		EditedAt      string
		Reading       *ReadingProgress
	}

	Fanfic struct {
		FanficSummary

		AllowKudos bool
		Relations  FanficRelations
		Chapters   []FanficChapterSummary
	}

	FanficChapter struct {
		ID          uuid.UUID
		FanficID    uuid.UUID
		ChapterNum  int
		Title       string
		Body        string
		NotesBefore string
		NotesAfter  string
		WordCount   int
		CreatedAt   string
		UpdatedAt   string
	}

	FanficChapterSummary struct {
		ID              uuid.UUID
		ChapterNum      int
		Title           string
		WordCount       int
		CommentCount    int
		WaitingPictures int
	}

	StoryChapter struct {
		AuthorID     uuid.UUID
		Status       string
		Visibility   string
		ChapterCount int
		Chapter      *FanficChapter
	}

	ChapterRef struct {
		FanficID   uuid.UUID
		ChapterNum int
		Title      string
		AuthorID   uuid.UUID
		Status     string
		Visibility string
	}

	UploadFanfic struct {
		ID         uuid.UUID
		AuthorID   uuid.UUID
		Status     string
		Visibility string
	}

	FanficImageUse struct {
		AuthorID   uuid.UUID
		Status     string
		Visibility string
		Unused     bool
	}

	FanficCategory struct {
		ID        uuid.UUID
		Name      string
		Kind      string
		MediaType string
	}

	FanficCharacter struct {
		ID         uuid.UUID
		CategoryID *uuid.UUID
		Name       string
		IsOriginal bool
		FanMade    bool
	}

	FanficPairing struct {
		Kind         PairingKind
		Side         bool
		CharacterIDs []uuid.UUID
	}

	FanficRelations struct {
		Warnings   []string
		Genres     []string
		Tags       []string
		Categories []FanficCategory
		Characters []FanficCharacter
		Pairings   []FanficPairing
	}

	FanficWhole struct {
		Fanfic

		Chapters []FanficChapter
	}

	InspirationLink struct {
		ID         uuid.UUID
		Title      string
		Author     UserSummary
		Status     string
		Visibility string
		Anonymous  bool
		Direction  string
	}

	FanficRelationsBatch struct {
		Warnings   map[uuid.UUID][]string
		Genres     map[uuid.UUID][]string
		Tags       map[uuid.UUID][]string
		Categories map[uuid.UUID][]FanficCategory
		Characters map[uuid.UUID][]FanficCharacter
		Pairings   map[uuid.UUID][]FanficPairing
	}

	Language struct {
		Code string
		Name string
	}

	ReadingProgress struct {
		FanficID      uuid.UUID
		ChapterNumber int
		ReadThrough   int
		UpdatedAt     string
	}

	TagUse struct {
		Tag         string
		StoryCount  int
		HiddenCount int
	}

	FanficUpdated struct {
		FirstPublished bool
		Returned       bool
	}

	FanficCountState struct {
		AuthorID    uuid.UUID
		Status      string
		Rating      string
		Visibility  string
		Tags        []string
		CategoryIDs []uuid.UUID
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
		Pairings:   b.Pairings[fanficID],
	}
}

func (r *FanficSummary) ToResponse(rel FanficRelations) dto.FanficResponse {
	categories := make([]dto.FanficCategory, len(rel.Categories))
	for i, c := range rel.Categories {
		categories[i] = dto.FanficCategory{ID: c.ID, Name: c.Name, Kind: c.Kind}
	}

	characters := make([]dto.FanficCharacter, len(rel.Characters))
	for i, c := range rel.Characters {
		characters[i] = dto.FanficCharacter{ID: c.ID, CategoryID: c.CategoryID, Name: c.Name, IsOriginal: c.IsOriginal, FanMade: c.FanMade}
	}

	pairings := make([]dto.FanficPairing, len(rel.Pairings))
	for i, p := range rel.Pairings {
		pairings[i] = dto.FanficPairing{Kind: string(p.Kind), Side: p.Side, CharacterIDs: p.CharacterIDs}
	}

	var reading *dto.ReadingStateResponse
	if r.Reading != nil {
		state := r.Reading.ToResponse()
		reading = &state
	}

	var author *dto.UserResponse
	if !r.Anonymous {
		author = r.AuthorResponse()
	}

	return dto.FanficResponse{
		ID:                r.ID,
		Author:            author,
		Anonymous:         r.Anonymous,
		Title:             r.Title,
		Summary:           r.Summary,
		Rating:            r.Rating,
		Warnings:          orEmpty(rel.Warnings),
		Language:          r.Language,
		Status:            r.Status,
		IsOneshot:         r.IsOneshot,
		Visibility:        r.Visibility,
		CoverImageURL:     r.Cover.URL,
		CoverThumbnailURL: r.Cover.ThumbnailURL,
		CoverCaption:      r.CoverCaption,
		Categories:        categories,
		Characters:        characters,
		Pairings:          pairings,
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
		EditedAt:          r.EditedAt,
		ViewerReading:     reading,
	}
}

func (r *FanficSummary) AuthorResponse() *dto.UserResponse {
	return &dto.UserResponse{
		ID:          r.Author.ID,
		Username:    r.Author.Username,
		DisplayName: r.Author.DisplayName,
		AvatarURL:   r.Author.AvatarURL,
		Role:        role.Role(r.Author.Role),
	}
}

func (p ReadingProgress) ToResponse() dto.ReadingStateResponse {
	return dto.ReadingStateResponse{ChapterNumber: p.ChapterNumber, ReadThrough: p.ReadThrough}
}

func (t TagUse) ToResponse() dto.TagSuggestionResponse {
	return dto.TagSuggestionResponse{Tag: t.Tag, StoryCount: t.StoryCount, HiddenCount: t.HiddenCount}
}

func (l InspirationLink) ToResponse() dto.InspirationResponse {
	var author *dto.UserResponse
	if !l.Anonymous {
		author = l.AuthorResponse()
	}

	return dto.InspirationResponse{
		ID:        l.ID,
		Title:     l.Title,
		Author:    author,
		Anonymous: l.Anonymous,
	}
}

func (l InspirationLink) AuthorResponse() *dto.UserResponse {
	return &dto.UserResponse{ID: l.Author.ID, Username: l.Author.Username, DisplayName: l.Author.DisplayName}
}

func (r *FanficChapterSummary) ToResponse() dto.FanficChapterSummary {
	return dto.FanficChapterSummary{
		ID:              r.ID,
		ChapterNum:      r.ChapterNum,
		Title:           r.Title,
		WordCount:       r.WordCount,
		CommentCount:    r.CommentCount,
		WaitingPictures: r.WaitingPictures,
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
