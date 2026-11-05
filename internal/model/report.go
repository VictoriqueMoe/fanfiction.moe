package model

import (
	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

type (
	ReportRow struct {
		ID                  int64
		ReporterID          uuid.UUID
		ReporterUsername    string
		ReporterDisplayName string
		TargetType          string
		TargetID            string
		ContextID           string
		SubjectID           *uuid.UUID
		SubjectUsername     string
		SubjectDisplayName  string
		Excerpt             string
		Reason              string
		Status              string
		ResolvedByName      string
		ResolutionComment   string
		ResolvedAt          string
		CreatedAt           string
	}

	ReportRef struct {
		ID         int64
		ReporterID uuid.UUID
		TargetType string
		TargetID   string
		Status     string
	}
)

func (r ReportRow) ToResponse() dto.ReportResponse {
	resp := dto.ReportResponse{
		ID:                r.ID,
		Reporter:          dto.UserResponse{ID: r.ReporterID, Username: r.ReporterUsername, DisplayName: r.ReporterDisplayName},
		TargetType:        r.TargetType,
		TargetID:          r.TargetID,
		ContextID:         r.ContextID,
		Excerpt:           r.Excerpt,
		Reason:            r.Reason,
		Status:            r.Status,
		ResolvedBy:        r.ResolvedByName,
		ResolutionComment: r.ResolutionComment,
		ResolvedAt:        r.ResolvedAt,
		CreatedAt:         r.CreatedAt,
	}
	if r.SubjectID != nil {
		resp.Subject = &dto.UserResponse{ID: *r.SubjectID, Username: r.SubjectUsername, DisplayName: r.SubjectDisplayName}
	}

	return resp
}
