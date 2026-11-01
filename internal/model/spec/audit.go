package spec

import (
	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"

	"github.com/google/uuid"
)

type (
	AuditLogListing struct {
		Action audit.Action
		Page   bounds.Page
	}

	AuditLogUserListing struct {
		UserID uuid.UUID
		Page   bounds.Page
	}
)
