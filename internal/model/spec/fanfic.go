package spec

import (
	"fmt"
	"slices"
	"time"

	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
)

type (
	FanficFields struct {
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
		CoverCaption  string
	}

	FanficCharacterChoice struct {
		CharacterID uuid.UUID
		New         *NewCharacter
		NewFandom   *int
	}

	FanficPairingChoice struct {
		Kind    model.PairingKind
		Side    bool
		Members []int
	}

	FanficRelations struct {
		Warnings    []string
		Genres      []string
		Tags        []string
		CategoryIDs []uuid.UUID
		NewFandoms  []NewMediaCategory
		Characters  []FanficCharacterChoice
		Pairings    []FanficPairingChoice
	}

	NewFanfic struct {
		UserID uuid.UUID
		FanficFields
		Relations    FanficRelations
		FirstChapter *NewChapter
	}

	FanficUpdate struct {
		ID      uuid.UUID
		UserID  uuid.UUID
		AsAdmin bool
		FanficFields
		Relations FanficRelations
	}

	FanficDelete struct {
		ID       uuid.UUID
		UserID   uuid.UUID
		AuthorID uuid.UUID
		AsAdmin  bool
	}

	FanficProfileMove struct {
		ID       uuid.UUID
		AuthorID uuid.UUID
		Place    int
	}

	FanficCoverUpdate struct {
		ID           uuid.UUID
		ImageURL     string
		ThumbnailURL string
	}

	FanficImageUpload struct {
		URL    string
		UserID uuid.UUID
	}

	ChapterImages struct {
		ChapterID uuid.UUID
		AuthorID  uuid.UUID
		EditorID  uuid.UUID
		URLs      []string
	}

	ImageOwnership struct {
		OwnerIDs []uuid.UUID
		URLs     []string
	}

	FanficListFilter struct {
		Reader           Reader
		IncludeOwnDrafts bool
		KeepUnlisted     bool
		AuthorID         *uuid.UUID
		CategoryID       *uuid.UUID
		NoFandom         bool
		Search           string
		Ratings          []string
		Language         string
		Status           string
		GenreA           string
		GenreB           string
		WithoutGenre     string
		Tag              string
		Characters       [4]*uuid.UUID
		Pairing          bool
		PairingKind      model.PairingKind
		MainPairing      bool
		WithoutChars     [2]*uuid.UUID
		WithoutPairing   bool
		MinWords         int
		MaxWords         int
		UpdatedSince     *time.Time
		Sort             string
		Ascending        bool
		WithFacets       bool
		Hidden           bool
		CountCap         int
		ExcludeUserIDs   []uuid.UUID
		IDs              []uuid.UUID
		Limit            int
		Offset           int
	}

	NewChapter struct {
		FanficID        uuid.UUID
		AuthorID        uuid.UUID
		ChapterNum      int
		Title           string
		Body            string
		Images          []string
		WaitingPictures int
		NotesBefore     string
		NotesAfter      string
		WordCount       int
	}

	ChapterUpdate struct {
		ID              uuid.UUID
		FanficID        uuid.UUID
		AuthorID        uuid.UUID
		EditorID        uuid.UUID
		Title           string
		Body            string
		Images          []string
		WaitingPictures int
		NotesBefore     string
		NotesAfter      string
		WordCount       int
		ShowAsUpdate    bool
	}

	FanficChapterLookup struct {
		FanficID   uuid.UUID
		ChapterNum int
	}

	FanficUserRef struct {
		UserID   uuid.UUID
		FanficID uuid.UUID
	}

	FanficReadingProgress struct {
		UserID     uuid.UUID
		FanficID   uuid.UUID
		ChapterNum int
	}

	ReadingProgressList struct {
		UserID uuid.UUID
		Limit  int
	}

	ReadingShelfPage struct {
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		Finished       bool
		Search         string
		Limit          int
		Offset         int
	}

	TagSuggestionQuery struct {
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		Search         string
		Limit          int
	}

	FanficInspirations struct {
		FanficID      uuid.UUID
		InspiredByIDs []uuid.UUID
	}

	FanficInspiration struct {
		FanficID     uuid.UUID
		InspiredByID uuid.UUID
	}

	InspiredStoryPage struct {
		FanficID       uuid.UUID
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		Limit          int
		Offset         int
	}

	FanficCharacterAdd struct {
		FanficID    uuid.UUID
		CharacterID uuid.UUID
		Pairings    []int
	}
)

func PairingKey(kind model.PairingKind, members []int) string {
	return fmt.Sprint(kind, slices.Sorted(slices.Values(members)))
}
