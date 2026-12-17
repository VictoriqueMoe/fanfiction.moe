package repository

import (
	"database/sql"
)

type (
	Repositories struct {
		db                *sql.DB
		User              UserRepository
		Session           SessionRepository
		Role              RoleRepository
		AuditLog          AuditLogRepository
		Invite            InviteRepository
		PasswordReset     PasswordResetRepository
		EmailVerification EmailVerificationRepository
		Settings          SettingsRepository
		Permission        PermissionRepository
		TwoFactor         TwoFactorRepository
		StoredFile        StoredFileRepository
		Upload            UploadRepository
		Search            SearchRepository
		Block             BlockRepository
		Notification      NotificationRepository
		PushInstallation  PushInstallationRepository
		Comment           CommentRepository
		Category          CategoryRepository
		Character         CharacterRepository
		Wrangling         WranglingRepository
		Fanfic            FanficRepository
		GiphyFavourite    GiphyFavouriteRepository
		BannedGiphy       BannedGiphyRepository
		Kudos             KudosRepository
		Bookmark          BookmarkRepository
		Series            SeriesRepository
		Subscription      SubscriptionRepository
		LorePage          LorePageRepository
		Universe          UniverseRepository
		Announcement      AnnouncementRepository
		Suggestion        SuggestionRepository
		Inspiration       InspirationRepository
		Chat              ChatRepository
		Report            ReportRepository
		Listed            ListedRepository
		PendingCharacter  PendingCharacterRepository
	}
)

func (r *Repositories) DB() *sql.DB {
	return r.db
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{db: db}
}
