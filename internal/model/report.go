package model

import (
	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

type (
	Report struct {
		ID                 int64
		Reporter           UserSummary
		TargetType         string
		TargetID           string
		ContextID          string
		Subject            *UserSummary
		Excerpt            string
		Reason             string
		Status             string
		ResolvedByName     string
		ResolvedByUsername string
		ResolutionComment  string
		ResolvedAt         string
		CreatedAt          string
	}

	ReportRef struct {
		ID         int64
		ReporterID uuid.UUID
		TargetType string
		TargetID   string
		Status     string
	}
)

func (r Report) ToResponse() dto.ReportResponse {
	resp := dto.ReportResponse{
		ID:                 r.ID,
		Reporter:           dto.UserResponse{ID: r.Reporter.ID, Username: r.Reporter.Username, DisplayName: r.Reporter.DisplayName},
		TargetType:         r.TargetType,
		TargetID:           r.TargetID,
		ContextID:          r.ContextID,
		Excerpt:            r.Excerpt,
		Reason:             r.Reason,
		Status:             r.Status,
		ResolvedBy:         r.ResolvedByName,
		ResolvedByUsername: r.ResolvedByUsername,
		ResolutionComment:  r.ResolutionComment,
		ResolvedAt:         r.ResolvedAt,
		CreatedAt:          r.CreatedAt,
	}
	if r.Subject != nil {
		resp.Subject = &dto.UserResponse{ID: r.Subject.ID, Username: r.Subject.Username, DisplayName: r.Subject.DisplayName}
	}

	return resp
}
