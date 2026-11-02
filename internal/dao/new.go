package dao

import (
	"database/sql"

	"fanfiction.moe/internal/model/spec"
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

func NewTwoFactor(db *sql.DB) TwoFactorDAO { return &twoFactorDAO{db: db} }

func NewStoredFile(db *sql.DB) StoredFileDAO { return &storedFileDAO{db: db} }

func NewBlock(db *sql.DB) BlockDAO { return &blockDAO{db: db} }

func NewNotification(db *sql.DB) NotificationDAO { return &notificationDAO{db: db} }

func NewCategory(db *sql.DB) CategoryDAO { return &categoryDAO{db: db} }

func NewComments(db *sql.DB) CommentDAO {
	return &commentDAO{
		sqlcSource: newSQLCSource(db),
		tables: map[spec.CommentKind]commentQuerier{
			spec.CommentKindFanfic:  fanficCommentQuerier{},
			spec.CommentKindChapter: fanficChapterCommentQuerier{},
		},
	}
}

func NewFanfic(db *sql.DB) FanficDAO {
	return &fanficDAO{
		db:       db,
		ownedDAO: newOwnedDAO(db, fanficOwnedQuerier{}, "fanfic"),
		viewDAO:  newViewDAO(db, fanficViewQuerier{}),
	}
}
