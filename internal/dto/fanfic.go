package dto

import "github.com/google/uuid"

type (
	FanficCategory struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
		Kind string    `json:"kind"`
	}

	FanficCharacter struct {
		ID         uuid.UUID  `json:"id"`
		CategoryID *uuid.UUID `json:"category_id"`
		Name       string     `json:"name"`
		IsOriginal bool       `json:"is_original"`
		FanMade    bool       `json:"fan_made"`
	}

	FanficPairing struct {
		Kind         string      `json:"kind"`
		Side         bool        `json:"side"`
		CharacterIDs []uuid.UUID `json:"character_ids"`
	}

	FanficResponse struct {
		ID                uuid.UUID             `json:"id"`
		Author            *UserResponse         `json:"author,omitempty"`
		Anonymous         bool                  `json:"anonymous"`
		Title             string                `json:"title"`
		Summary           string                `json:"summary"`
		Rating            string                `json:"rating"`
		Warnings          []string              `json:"warnings"`
		Language          string                `json:"language"`
		Status            string                `json:"status"`
		IsOneshot         bool                  `json:"is_oneshot"`
		Visibility        string                `json:"visibility"`
		CoverImageURL     string                `json:"cover_image_url,omitempty"`
		CoverThumbnailURL string                `json:"cover_thumbnail_url,omitempty"`
		CoverCaption      string                `json:"cover_caption,omitempty"`
		Categories        []FanficCategory      `json:"categories"`
		Characters        []FanficCharacter     `json:"characters"`
		Pairings          []FanficPairing       `json:"pairings"`
		Genres            []string              `json:"genres"`
		Tags              []string              `json:"tags"`
		WordCount         int                   `json:"word_count"`
		ChapterCount      int                   `json:"chapter_count"`
		ViewCount         int                   `json:"view_count"`
		CommentCount      int                   `json:"comment_count"`
		KudosCount        int                   `json:"kudos_count"`
		BookmarkCount     int                   `json:"bookmark_count"`
		PublishedAt       *string               `json:"published_at,omitempty"`
		CreatedAt         string                `json:"created_at"`
		UpdatedAt         string                `json:"updated_at"`
		EditedAt          string                `json:"edited_at"`
		ViewerReading     *ReadingStateResponse `json:"viewer_reading,omitempty"`
	}

	ReadingStateResponse struct {
		ChapterNumber int `json:"chapter_number"`
		ReadThrough   int `json:"read_through"`
	}

	FanficDetailResponse struct {
		FanficResponse
		Notes            string                 `json:"notes"`
		AllowDownload    bool                   `json:"allow_download"`
		AllowKudos       bool                   `json:"allow_kudos"`
		Chapters         []FanficChapterSummary `json:"chapters"`
		ReadingProgress  int                    `json:"reading_progress"`
		ReadThrough      int                    `json:"read_through"`
		ViewerBlocked    bool                   `json:"viewer_blocked"`
		ViewerKudos      bool                   `json:"viewer_kudos"`
		ViewerBookmark   *BookmarkResponse      `json:"viewer_bookmark,omitempty"`
		ViewerSubscribed bool                   `json:"viewer_subscribed"`
		Series           []FanficSeriesResponse `json:"series"`
		InspiredBy       []InspirationResponse  `json:"inspired_by"`
		CanEdit          bool                   `json:"can_edit"`
		CanAddChapter    bool                   `json:"can_add_chapter"`
	}

	InspirationResponse struct {
		ID        uuid.UUID     `json:"id"`
		Title     string        `json:"title"`
		Author    *UserResponse `json:"author,omitempty"`
		Anonymous bool          `json:"anonymous"`
	}

	InspirationListResponse struct {
		Stories     []InspirationResponse `json:"stories"`
		Total       int                   `json:"total"`
		HiddenCount int                   `json:"hidden_count"`
		Limit       int                   `json:"limit"`
		Offset      int                   `json:"offset"`
	}

	FanficChapterResponse struct {
		ID          uuid.UUID `json:"id"`
		ChapterNum  int       `json:"chapter_number"`
		Title       string    `json:"title"`
		Body        string    `json:"body"`
		NotesBefore string    `json:"notes_before"`
		NotesAfter  string    `json:"notes_after"`
		WordCount   int       `json:"word_count"`
		HasPrev     bool      `json:"has_prev"`
		HasNext     bool      `json:"has_next"`
		CreatedAt   string    `json:"created_at"`
		UpdatedAt   string    `json:"updated_at"`
	}

	FanficChapterSummary struct {
		ID              uuid.UUID `json:"id"`
		ChapterNum      int       `json:"chapter_number"`
		Title           string    `json:"title"`
		WordCount       int       `json:"word_count"`
		CommentCount    int       `json:"comment_count"`
		WaitingPictures int       `json:"waiting_pictures"`
	}

	ChapterRefResponse struct {
		FanficID   uuid.UUID `json:"fanfic_id"`
		ChapterNum int       `json:"chapter_number"`
	}

	FanficFacets struct {
		Language      map[string]int    `json:"language"`
		Rating        map[string]int    `json:"rating"`
		Status        map[string]int    `json:"status"`
		Genre         map[string]int    `json:"genre"`
		Category      map[string]int    `json:"category"`
		CategoryNames map[string]string `json:"category_names"`
		Length        map[string]int    `json:"length"`
	}

	FanficListResponse struct {
		Fanfics      []FanficResponse `json:"fanfics"`
		Total        int              `json:"total"`
		TotalCapped  bool             `json:"total_capped,omitempty"`
		HiddenCount  int              `json:"hidden_count,omitempty"`
		HiddenCapped bool             `json:"hidden_capped,omitempty"`
		Limit        int              `json:"limit"`
		Offset       int              `json:"offset"`
		Facets       *FanficFacets    `json:"facets,omitempty"`
	}

	ReadingListResponse struct {
		Items []ReadingItemResponse `json:"items"`
	}

	ReadingItemResponse struct {
		Fanfic        FanficResponse `json:"fanfic"`
		ChapterNumber int            `json:"chapter_number"`
		ReadThrough   int            `json:"read_through"`
		UpdatedAt     string         `json:"updated_at"`
	}

	FanficCharacterChoice struct {
		ID  uuid.UUID           `json:"id"`
		New *NewFanficCharacter `json:"new"`
	}

	FanficPairingChoice struct {
		Kind    string `json:"kind"`
		Side    bool   `json:"side"`
		Members []int  `json:"members"`
	}

	NewFanficCharacter struct {
		CreateCharacterRequest
		CategoryID *uuid.UUID `json:"category_id"`
		NewFandom  *int       `json:"new_fandom"`
	}

	CreateFanficRequest struct {
		Title         string                  `json:"title"`
		Summary       string                  `json:"summary"`
		Notes         string                  `json:"notes"`
		Rating        string                  `json:"rating"`
		Warnings      []string                `json:"warnings"`
		Language      string                  `json:"language"`
		Status        string                  `json:"status"`
		IsOneshot     bool                    `json:"is_oneshot"`
		Visibility    string                  `json:"visibility"`
		AllowDownload bool                    `json:"allow_download"`
		Anonymous     bool                    `json:"anonymous"`
		CoverCaption  string                  `json:"cover_caption"`
		CategoryIDs   []uuid.UUID             `json:"category_ids"`
		NewFandoms    []CreateCategoryRequest `json:"new_fandoms"`
		Characters    []FanficCharacterChoice `json:"characters"`
		Pairings      []FanficPairingChoice   `json:"pairings"`
		Genres        []string                `json:"genres"`
		Tags          []string                `json:"tags"`
		InspiredByIDs []uuid.UUID             `json:"inspired_by_ids"`
		Body          string                  `json:"body,omitempty"`
		ChapterTitle  string                  `json:"chapter_title,omitempty"`
		NotesBefore   string                  `json:"chapter_notes_before,omitempty"`
		NotesAfter    string                  `json:"chapter_notes_after,omitempty"`
	}

	UpdateFanficRequest struct {
		Title         string                  `json:"title"`
		Summary       string                  `json:"summary"`
		Notes         string                  `json:"notes"`
		Rating        string                  `json:"rating"`
		Warnings      []string                `json:"warnings"`
		Language      string                  `json:"language"`
		Status        string                  `json:"status"`
		IsOneshot     bool                    `json:"is_oneshot"`
		Visibility    string                  `json:"visibility"`
		AllowDownload bool                    `json:"allow_download"`
		Anonymous     bool                    `json:"anonymous"`
		CoverCaption  string                  `json:"cover_caption"`
		CategoryIDs   []uuid.UUID             `json:"category_ids"`
		NewFandoms    []CreateCategoryRequest `json:"new_fandoms"`
		Characters    []FanficCharacterChoice `json:"characters"`
		Pairings      []FanficPairingChoice   `json:"pairings"`
		Genres        []string                `json:"genres"`
		Tags          []string                `json:"tags"`
		InspiredByIDs []uuid.UUID             `json:"inspired_by_ids"`
	}

	StoryImagesRequest struct {
		URLs []string `json:"urls"`
	}

	StoryImagesResponse struct {
		URLs []string `json:"urls"`
	}

	CreateChapterRequest struct {
		Title       string `json:"title"`
		Body        string `json:"body"`
		NotesBefore string `json:"notes_before"`
		NotesAfter  string `json:"notes_after"`
	}

	UpdateChapterRequest struct {
		Title        string `json:"title"`
		Body         string `json:"body"`
		NotesBefore  string `json:"notes_before"`
		NotesAfter   string `json:"notes_after"`
		ShowAsUpdate bool   `json:"show_as_update"`
	}

	ReadingProgressRequest struct {
		ChapterNumber int `json:"chapter_number"`
	}

	AuthorFanficsQuery struct {
		Search    string
		Sort      string
		Ascending bool
	}

	ProfilePositionRequest struct {
		Position int `json:"position"`
	}

	LanguageResponse struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}

	GenreListResponse struct {
		Genres []string `json:"genres"`
	}

	TagSuggestionResponse struct {
		Tag         string `json:"tag"`
		StoryCount  int    `json:"story_count"`
		HiddenCount int    `json:"hidden_count"`
	}

	TagSuggestionListResponse struct {
		Tags []TagSuggestionResponse `json:"tags"`
	}

	CreateGenreRequest struct {
		Name string `json:"name"`
	}
)
