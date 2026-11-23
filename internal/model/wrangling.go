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
