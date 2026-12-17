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

func NewReport(db *sql.DB) ReportDAO { return &reportDAO{db: db} }

func NewNotification(db *sql.DB) NotificationDAO { return &notificationDAO{db: db} }

func NewPushInstallation(db *sql.DB) PushInstallationDAO { return &pushInstallationDAO{db: db} }

func NewCategory(db *sql.DB) CategoryDAO { return &categoryDAO{db: db} }

func NewCharacter(db *sql.DB) CharacterDAO { return &characterDAO{db: db} }

func NewGiphyFavourite(db *sql.DB) GiphyFavouriteDAO {
	return &giphyFavouriteDAO{db: db}
}

func NewBannedGiphy(db *sql.DB) BannedGiphyDAO { return &bannedGiphyDAO{db: db} }

func NewKudos(db *sql.DB) KudosDAO { return &kudosDAO{db: db} }

func NewBookmark(db *sql.DB) BookmarkDAO { return &bookmarkDAO{db: db} }

func NewSeries(db *sql.DB) SeriesDAO { return &seriesDAO{db: db} }

func NewSubscription(db *sql.DB) SubscriptionDAO { return &subscriptionDAO{db: db} }

func NewLorePage(db *sql.DB) LorePageDAO { return &lorePageDAO{db: db} }

func NewAnnouncement(db *sql.DB) AnnouncementDAO { return &announcementDAO{db: db} }

func NewSuggestion(db *sql.DB) SuggestionDAO { return &suggestionDAO{db: db} }

func NewInspiration(db *sql.DB) InspirationDAO { return &inspirationDAO{db: db} }

func NewChat(db *sql.DB) ChatDAO { return &chatDAO{db: db} }

func NewListed(db *sql.DB) ListedDAO { return &listedDAO{db: db} }

func NewPendingCharacter(db *sql.DB) PendingCharacterDAO { return &pendingCharacterDAO{db: db} }

func NewComments(db *sql.DB) CommentDAO {
	return &commentDAO{
		sqlcSource: newSQLCSource(db),
		tables: map[spec.CommentKind]commentQuerier{
			spec.CommentKindFanfic:    fanficCommentQuerier{},
			spec.CommentKindChapter:   fanficChapterCommentQuerier{},
			spec.CommentKindUniverse:  universeCommentQuerier{},
			spec.CommentKindLorePage:  lorePageCommentQuerier{},
			spec.CommentKindCharacter: characterCommentQuerier{},

			spec.CommentKindAnnouncement: announcementCommentQuerier{},
			spec.CommentKindSuggestion:   suggestionCommentQuerier{},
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
