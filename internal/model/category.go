package model

import (
	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

const (
	CategoryKindMedia    = "media"
	CategoryKindUniverse = "universe"

	NoFandomScope = "no-fandom"

	ReviewStatusUnreviewed = "unreviewed"
	ReviewStatusReviewed   = "reviewed"
)

type (
	CategoryStoryCounts struct {
		Stories               int
		PublicStories         int
		MatureStories         int
		MaturePublicStories   int
		NotRatedStories       int
		NotRatedPublicStories int
	}

	MediaType struct {
		Slug          string
		Name          string
		CategoryCount int
		StoryCount    int
		HiddenCount   int
	}

	VisibleStories struct {
		StoryCount  int
		HiddenCount int
	}

	CategorySummary struct {
		ID            uuid.UUID
		Name          string
		Status        string
		StoryCount    int
		HiddenCount   int
		FollowerCount int
	}

	Category struct {
		ID              uuid.UUID
		Kind            string
		MediaType       *string
		Name            string
		Aliases         []string
		Status          string
		MergedInto      *uuid.UUID
		Universe        *CategoryUniverse
		FromExternal    bool
		ExternalLoading bool
	}

	CategoryUniverse struct {
		ID           uuid.UUID
		Owner        UserSummary
		Overview     string
		Tagline      string
		Cover        Image
		CoverCaption string
		IsOpen       bool
		Deleted      bool
	}
)

func (m *MediaType) ToResponse() dto.MediaTypeResponse {
	return dto.MediaTypeResponse{
		Slug:          m.Slug,
		Name:          m.Name,
		CategoryCount: m.CategoryCount,
		StoryCount:    m.StoryCount,
		HiddenCount:   m.HiddenCount,
	}
}

func (c *CategorySummary) ToResponse(aliases []string) dto.CategorySummaryResponse {
	return dto.CategorySummaryResponse{
		ID:            c.ID,
		Name:          c.Name,
		Status:        c.Status,
		Aliases:       orEmpty(aliases),
		StoryCount:    c.StoryCount,
		HiddenCount:   c.HiddenCount,
		FollowerCount: c.FollowerCount,
	}
}

func (c *Category) ToResponse() dto.CategoryResponse {
	resp := dto.CategoryResponse{
		ID:         c.ID,
		Name:       c.Name,
		Kind:       c.Kind,
		MediaType:  c.MediaType,
		Aliases:    orEmpty(c.Aliases),
		Status:     c.Status,
		MergedInto: c.MergedInto,
		IsOpen:     c.Kind == CategoryKindMedia,
	}

	if c.Universe != nil {
		resp.UniverseID = &c.Universe.ID
		resp.Owner = &dto.UserResponse{ID: c.Universe.Owner.ID, Username: c.Universe.Owner.Username}
		resp.Overview = c.Universe.Overview
		resp.Tagline = c.Universe.Tagline
		resp.CoverImageURL = c.Universe.Cover.URL
		resp.CoverCaption = c.Universe.CoverCaption
		resp.IsOpen = resp.IsOpen || c.Universe.IsOpen
		resp.Deleted = c.Universe.Deleted
	}

	switch {
	case c.ExternalLoading:
		resp.External = dto.ExternalLoading
	case c.FromExternal:
		resp.External = dto.ExternalReady
	}

	return resp
}
