package spec

import (
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	UserRoleSpec struct {
		UserID uuid.UUID
		Role   role.Role
	}
)
