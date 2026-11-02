package model

import (
	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

type (
	MediaRow struct {
		ID           int
		TargetID     uuid.UUID
		MediaURL     string
		MediaType    string
		ThumbnailURL string
		Filename     string
		SortOrder    int
		IsSpoiler    bool
	}
)

func (m *MediaRow) ToResponse() dto.MediaResponse {
	return dto.MediaResponse{
		ID:           m.ID,
		MediaURL:     m.MediaURL,
		MediaType:    m.MediaType,
		ThumbnailURL: m.ThumbnailURL,
		Filename:     m.Filename,
		SortOrder:    m.SortOrder,
		IsSpoiler:    m.IsSpoiler,
	}
}

func MediaRowsToResponse(rows []MediaRow) []dto.MediaResponse {
	list := make([]dto.MediaResponse, len(rows))
	for i, row := range rows {
		list[i] = row.ToResponse()
	}
	return list
}
