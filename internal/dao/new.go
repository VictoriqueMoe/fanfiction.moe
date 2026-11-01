package dao

import (
	"database/sql"
)

func NewUser(db *sql.DB) UserDAO { return &userDAO{db: db} }

func NewSession(db *sql.DB) SessionDAO { return &sessionDAO{db: db} }

func NewSettings(db *sql.DB) SettingsDAO { return &settingsDAO{db: db} }

func NewRole(db *sql.DB) RoleDAO { return &roleDAO{db: db} }

func NewAuditLog(db *sql.DB) AuditLogDAO { return &auditLogDAO{db: db} }

func NewInvite(db *sql.DB) InviteDAO { return &inviteDAO{db: db} }

func NewPasswordReset(db *sql.DB) PasswordResetDAO {
	return &passwordResetDAO{db: db}
}

func NewEmailVerification(db *sql.DB) EmailVerificationDAO {
	return &emailVerificationDAO{db: db}
}

func NewPermission(db *sql.DB) PermissionDAO { return &permissionDAO{db: db} }
