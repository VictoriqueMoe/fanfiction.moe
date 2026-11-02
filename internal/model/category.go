package model

import (
	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

const (
	CategoryKindMedia    = "media"
	CategoryKindUniverse = "universe"

	ReviewStatusUnreviewed = "unreviewed"
	ReviewStatusReviewed   = "reviewed"
)

type (
	MediaTypeRow struct {
		Slug          string
		Name          string
		CategoryCount int
		StoryCount    int
	}

	CategorySummaryRow struct {
		ID         uuid.UUID
		Name       string
		Status     string
		StoryCount int
	}

	CategoryRow struct {
		ID                    uuid.UUID
		Kind                  string
		MediaType             *string
		UniverseID            *uuid.UUID
		Name                  string
		Status                string
		MergedInto            *uuid.UUID
		UniverseOwnerID       *uuid.UUID
		UniverseOwnerUsername string
		UniverseOverview      string
	}

	CategoryMatchRow struct {
		ID        uuid.UUID
		Kind      string
		MediaType *string
		Name      string
		Status    string
		Rank      int
	}

	CharacterRow struct {
		ID            uuid.UUID
		CategoryID    uuid.UUID
		Name          string
		IsOriginal    bool
		OwnerID       *uuid.UUID
		OwnerUsername string
		Status        string
		MergedInto    *uuid.UUID
	}

	CharacterMatchRow struct {
		ID         uuid.UUID
		CategoryID uuid.UUID
		Name       string
		IsOriginal bool
		Status     string
		Rank       int
	}
)

func (m *MediaTypeRow) ToResponse() dto.MediaTypeResponse {
	return dto.MediaTypeResponse{
		Slug:          m.Slug,
		Name:          m.Name,
		CategoryCount: m.CategoryCount,
		StoryCount:    m.StoryCount,
	}
}

func (c *CategorySummaryRow) ToResponse(aliases []string) dto.CategorySummaryResponse {
	return dto.CategorySummaryResponse{
		ID:         c.ID,
		Name:       c.Name,
		Status:     c.Status,
		Aliases:    orEmpty(aliases),
		StoryCount: c.StoryCount,
	}
}

func (c *CategoryRow) ToResponse(aliases []string) dto.CategoryResponse {
	resp := dto.CategoryResponse{
		ID:         c.ID,
		Name:       c.Name,
		Kind:       c.Kind,
		MediaType:  c.MediaType,
		UniverseID: c.UniverseID,
		Aliases:    orEmpty(aliases),
		Status:     c.Status,
		MergedInto: c.MergedInto,
		Overview:   c.UniverseOverview,
	}

	if c.UniverseOwnerID != nil {
		resp.Owner = &dto.UserResponse{ID: *c.UniverseOwnerID, Username: c.UniverseOwnerUsername}
	}

	return resp
}

func (c *CategoryMatchRow) ToResponse() dto.CategoryMatchResponse {
	return dto.CategoryMatchResponse{
		ID:        c.ID,
		Name:      c.Name,
		Kind:      c.Kind,
		MediaType: c.MediaType,
		Status:    c.Status,
		Exact:     c.Rank == 0,
	}
}

func (c *CharacterRow) ToResponse(aliases []string) dto.CharacterResponse {
	resp := dto.CharacterResponse{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		IsOriginal: c.IsOriginal,
		Aliases:    orEmpty(aliases),
		Status:     c.Status,
	}

	if c.OwnerID != nil {
		resp.Owner = &dto.UserResponse{ID: *c.OwnerID, Username: c.OwnerUsername}
	}

	return resp
}

func (c *CharacterMatchRow) ToResponse() dto.CharacterMatchResponse {
	return dto.CharacterMatchResponse{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		IsOriginal: c.IsOriginal,
		Status:     c.Status,
		Exact:      c.Rank == 0,
	}
}
