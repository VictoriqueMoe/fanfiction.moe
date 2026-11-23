package model

import (
	"time"

	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

type (
	WranglingCategory struct {
		ID                uuid.UUID
		Name              string
		MediaType         string
		Status            string
		CreatedAt         time.Time
		CreatedByUsername string
		StoryCount        int
	}

	WranglingCharacter struct {
		ID                uuid.UUID
		Name              string
		CategoryID        uuid.UUID
		CategoryName      string
		CreatedAt         time.Time
		CreatedByUsername string
		StoryCount        int
	}

	SimilarName struct {
		ID        uuid.UUID
		Name      string
		MediaType string
	}

	StoryAuthor struct {
		FanficID uuid.UUID
		AuthorID uuid.UUID
		Title    string
	}

	SplitOffFandom struct {
		CategoryID uuid.UUID
		Stories    []StoryAuthor
	}

	WranglingStory struct {
		ID                uuid.UUID
		Title             string
		Status            string
		CreatedAt         time.Time
		AuthorUsername    string
		AuthorDisplayName string
		CharacterNames    []string
	}

	StoryCharacter struct {
		ID         uuid.UUID
		Name       string
		Status     string
		Official   bool
		StoryCount int
	}
)

func similarResponses(rows []SimilarName) []dto.WranglingSimilarResponse {
	out := make([]dto.WranglingSimilarResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.WranglingSimilarResponse{ID: row.ID, Name: row.Name, MediaType: row.MediaType})
	}

	return out
}

func (r *WranglingCategory) ToResponse(similar []SimilarName) dto.WranglingCategoryResponse {
	return dto.WranglingCategoryResponse{
		ID:         r.ID,
		Name:       r.Name,
		MediaType:  r.MediaType,
		Status:     r.Status,
		CreatedBy:  r.CreatedByUsername,
		CreatedAt:  r.CreatedAt.UTC().Format(time.RFC3339),
		StoryCount: r.StoryCount,
		Similar:    similarResponses(similar),
	}
}

func (r *WranglingCharacter) ToResponse(similar []SimilarName) dto.WranglingCharacterResponse {
	return dto.WranglingCharacterResponse{
		ID:           r.ID,
		Name:         r.Name,
		CategoryID:   r.CategoryID,
		CategoryName: r.CategoryName,
		CreatedBy:    r.CreatedByUsername,
		CreatedAt:    r.CreatedAt.UTC().Format(time.RFC3339),
		StoryCount:   r.StoryCount,
		Similar:      similarResponses(similar),
	}
}

func (r *WranglingStory) ToResponse() dto.WranglingStoryResponse {
	return dto.WranglingStoryResponse{
		ID:                r.ID,
		Title:             r.Title,
		Status:            r.Status,
		CreatedAt:         r.CreatedAt.UTC().Format(time.RFC3339),
		AuthorUsername:    r.AuthorUsername,
		AuthorDisplayName: r.AuthorDisplayName,
		Characters:        r.CharacterNames,
	}
}

func (r *StoryCharacter) ToResponse(likely []uuid.UUID) dto.StoryCharacterResponse {
	if likely == nil {
		likely = []uuid.UUID{}
	}

	return dto.StoryCharacterResponse{
		ID:         r.ID,
		Name:       r.Name,
		Status:     r.Status,
		Official:   r.Official,
		StoryCount: r.StoryCount,
		Likely:     likely,
	}
}
