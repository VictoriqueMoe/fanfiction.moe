package model

import (
	"time"

	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

type (
	WranglingCategoryRow struct {
		ID                uuid.UUID
		Name              string
		MediaType         string
		CreatedAt         time.Time
		CreatedByUsername string
		StoryCount        int
	}

	WranglingCharacterRow struct {
		ID                uuid.UUID
		Name              string
		CategoryID        uuid.UUID
		CategoryName      string
		CreatedAt         time.Time
		CreatedByUsername string
		StoryCount        int
	}

	SimilarNameRow struct {
		ID        uuid.UUID
		Name      string
		MediaType string
	}

	StoryAuthorRow struct {
		FanficID uuid.UUID
		AuthorID uuid.UUID
		Title    string
	}
)

func similarResponses(rows []SimilarNameRow) []dto.WranglingSimilarResponse {
	out := make([]dto.WranglingSimilarResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.WranglingSimilarResponse{ID: row.ID, Name: row.Name, MediaType: row.MediaType})
	}

	return out
}

func (r *WranglingCategoryRow) ToResponse(similar []SimilarNameRow) dto.WranglingCategoryResponse {
	return dto.WranglingCategoryResponse{
		ID:         r.ID,
		Name:       r.Name,
		MediaType:  r.MediaType,
		CreatedBy:  r.CreatedByUsername,
		CreatedAt:  r.CreatedAt.UTC().Format(time.RFC3339),
		StoryCount: r.StoryCount,
		Similar:    similarResponses(similar),
	}
}

func (r *WranglingCharacterRow) ToResponse(similar []SimilarNameRow) dto.WranglingCharacterResponse {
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
