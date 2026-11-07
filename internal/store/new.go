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
	repos.User = repository.NewUserRepo(db, dao.NewUser(db), c, repos.Role, repos.AuditLog, repos.EmailVerification, repos.Invite, repos.Session, repos.PasswordReset, repos.TwoFactor)
	repos.Settings = repository.NewSettingsRepo(db, dao.NewSettings(db), c)
	repos.Permission = repository.NewPermissionRepo(dao.NewPermission(db), c)

	comments := dao.NewComments(db)
	repos.StoredFile = repository.NewStoredFileRepo(dao.NewStoredFile(db))
	repos.Upload = repository.NewUploadRepo(dynamicsql.NewUpload(db))
	repos.Search = repository.NewSearchRepo(dynamicsql.NewSearch(db))
	repos.Block = repository.NewBlockRepo(db, dao.NewBlock(db), dao.NewSubscription(db), c)
	repos.Notification = repository.NewNotificationRepo(dao.NewNotification(db))
	repos.Comment = repository.NewCommentRepo(db, comments, repos.AuditLog)
	repos.Category = repository.NewCategoryRepo(dao.NewCategory(db))
	repos.Character = repository.NewCharacterRepo(dao.NewCharacter(db))
	repos.Wrangling = repository.NewWranglingRepo(dao.NewWrangling(db))
	repos.Fanfic = repository.NewFanficRepo(db, dao.NewFanfic(db), comments)
	repos.GiphyFavourite = repository.NewGiphyFavouriteRepo(dao.NewGiphyFavourite(db))
	repos.BannedGiphy = repository.NewBannedGiphyRepo(dao.NewBannedGiphy(db))
	repos.Kudos = repository.NewKudosRepo(dao.NewKudos(db))
	repos.Bookmark = repository.NewBookmarkRepo(dao.NewBookmark(db))
	repos.Series = repository.NewSeriesRepo(db, dao.NewSeries(db))
	repos.Subscription = repository.NewSubscriptionRepo(dao.NewSubscription(db))
	repos.Universe = repository.NewUniverseRepo(db, dao.NewUniverse(db))
	repos.Inspiration = repository.NewInspirationRepo(db, dao.NewInspiration(db))
	repos.Chat = repository.NewChatRepo(db, dao.NewChat(db))
	repos.Report = repository.NewReportRepo(dao.NewReport(db))
	repos.External = repository.NewExternalRepo(dao.NewExternal(db))
	repos.PendingCharacter = repository.NewPendingCharacterRepo(db, dao.NewPendingCharacter(db), dao.NewCharacter(db))
	repos.Listed = repository.NewListedRepo(db, dao.NewListed(db), dao.NewWrangling(db), repos.PendingCharacter)

	return repos
}
