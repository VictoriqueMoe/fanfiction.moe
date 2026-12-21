package store

import (
	"database/sql"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/dao/dynamicsql"
	"fanfiction.moe/internal/repository"
)

func New(db *sql.DB, c *cache.Manager) *repository.Repositories {
	repos := repository.NewRepositories(db)

	repos.Session = repository.NewSessionRepo(dao.NewSession(db))
	repos.Role = repository.NewRoleRepo(dao.NewRole(db), c)
	repos.AuditLog = repository.NewAuditLogRepo(dao.NewAuditLog(db))
	repos.Invite = repository.NewInviteRepo(dao.NewInvite(db))
	repos.PasswordReset = repository.NewPasswordResetRepo(db, dao.NewPasswordReset(db))
	repos.EmailVerification = repository.NewEmailVerificationRepo(db, dao.NewEmailVerification(db))
	repos.TwoFactor = repository.NewTwoFactorRepo(db, dao.NewTwoFactor(db), repos.Session, repos.EmailVerification)
	repos.Category = repository.NewCategoryRepo(db, dao.NewCategory(db), c)
	repos.Settings = repository.NewSettingsRepo(db, dao.NewSettings(db), c)
	repos.Permission = repository.NewPermissionRepo(dao.NewPermission(db), repos.Role, c)

	repos.StoredFile = repository.NewStoredFileRepo(dao.NewStoredFile(db))
	repos.Upload = repository.NewUploadRepo(dynamicsql.NewUpload(db))
	repos.Search = repository.NewSearchRepo(dynamicsql.NewSearch(db))
	repos.Subscription = repository.NewSubscriptionRepo(dao.NewSubscription(db))
	repos.Block = repository.NewBlockRepo(db, dao.NewBlock(db), repos.Subscription, c)
	repos.Notification = repository.NewNotificationRepo(dao.NewNotification(db))
	repos.PushInstallation = repository.NewPushInstallationRepo(db, dao.NewPushInstallation(db))
	repos.Comment = repository.NewCommentRepo(db, dao.NewComments(db), repos.AuditLog)
	repos.Character = repository.NewCharacterRepo(db, dao.NewCharacter(db), c, repos.Comment, repos.Subscription)
	repos.Fanfic = repository.NewFanficRepo(db, dao.NewFanfic(db), repos.Comment, repos.Category, repos.Character, c)
	repos.User = repository.NewUserRepo(db, dao.NewUser(db), c, repos.Role, repos.AuditLog, repos.EmailVerification, repos.Invite, repos.Session, repos.PasswordReset, repos.TwoFactor, repos.Character, repos.Category, repos.Fanfic)
	repos.Wrangling = repository.NewWranglingRepo(db, repos.Category, repos.Character, repos.Fanfic, repos.Subscription)
	repos.GiphyFavourite = repository.NewGiphyFavouriteRepo(dao.NewGiphyFavourite(db))
	repos.BannedGiphy = repository.NewBannedGiphyRepo(dao.NewBannedGiphy(db))
	repos.Kudos = repository.NewKudosRepo(dao.NewKudos(db))
	repos.Bookmark = repository.NewBookmarkRepo(dao.NewBookmark(db))
	repos.Series = repository.NewSeriesRepo(db, dao.NewSeries(db))
	repos.LorePage = repository.NewLorePageRepo(db, dao.NewLorePage(db))
	repos.Universe = repository.NewUniverseRepo(db, repos.Category, repos.Character, repos.Fanfic, repos.LorePage, repos.Comment, repos.Subscription)
	repos.Announcement = repository.NewAnnouncementRepo(dao.NewAnnouncement(db))
	repos.Suggestion = repository.NewSuggestionRepo(dao.NewSuggestion(db))
	repos.Inspiration = repository.NewInspirationRepo(db, dao.NewInspiration(db))
	repos.Chat = repository.NewChatRepo(db, dao.NewChat(db))
	repos.Report = repository.NewReportRepo(dao.NewReport(db))
	repos.PendingCharacter = repository.NewPendingCharacterRepo(db, dao.NewPendingCharacter(db), repos.Character, repos.Fanfic)
	repos.Listed = repository.NewListedRepo(db, dao.NewListed(db), c, repos.Category, repos.Character, repos.Fanfic, repos.Wrangling, repos.PendingCharacter)

	return repos
}
