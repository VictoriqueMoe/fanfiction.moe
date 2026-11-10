package admin

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

func (s *service) GetAuditLog(ctx context.Context, action audit.Action, page bounds.Page) (*dto.AuditLogListResponse, error) {
	entries, total, err := s.auditRepo.List(ctx, spec.AuditLogListing{Action: action, Page: page})
	if err != nil {
		return nil, fmt.Errorf("get audit log: %w", err)
	}

	return &dto.AuditLogListResponse{
		Entries: toAuditLogEntries(entries),
		Total:   total,
		Limit:   page.Limit(),
		Offset:  page.Offset(),
	}, nil
}

func (s *service) GetUserAuditLog(ctx context.Context, targetID uuid.UUID, page bounds.Page) (*dto.AuditLogListResponse, error) {
	entries, total, err := s.auditRepo.ListForUser(ctx, spec.AuditLogUserListing{UserID: targetID, Page: page})
	if err != nil {
		return nil, fmt.Errorf("get user audit log: %w", err)
	}

	return &dto.AuditLogListResponse{
		Entries: toAuditLogEntries(entries),
		Total:   total,
		Limit:   page.Limit(),
		Offset:  page.Offset(),
	}, nil
}

func toAuditLogEntries(entries []audit.Entry) []dto.AuditLogEntryResponse {
	items := make([]dto.AuditLogEntryResponse, len(entries))
	for i, e := range entries {
		items[i] = dto.AuditLogEntryResponse{
			ID:              e.ID,
			ActorID:         e.ActorID,
			ActorName:       e.ActorName,
			ActorUsername:   e.ActorUsername,
			Action:          string(e.Action),
			TargetType:      string(e.TargetType),
			TargetID:        e.TargetID,
			Details:         e.Details,
			CreatedAt:       e.CreatedAt,
			SubjectID:       e.SubjectID,
			SubjectName:     e.SubjectName,
			SubjectUsername: e.SubjectUsername,
		}
	}
	return items
}
