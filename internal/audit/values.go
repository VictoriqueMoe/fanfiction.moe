package audit

type (
	Action     string
	TargetType string
)

const (
	ActionUserCreated   Action = "user_created"
	ActionPasswordReset Action = "password_reset"

	ActionSetRole           Action = "set_role"
	ActionRemoveRole        Action = "remove_role"
	ActionBanUser           Action = "ban_user"
	ActionUnbanUser         Action = "unban_user"
	ActionLockUser          Action = "lock_user"
	ActionUnlockUser        Action = "unlock_user"
	ActionDeleteUser        Action = "delete_user"
	ActionResetPassword     Action = "reset_password"
	ActionSetUserEmail      Action = "set_user_email"
	ActionVerifyUserEmail   Action = "verify_user_email"
	ActionUnverifyUserEmail Action = "unverify_user_email"
	ActionSetDisplayName    Action = "set_display_name"
	ActionLockDisplayName   Action = "lock_display_name"
	ActionUnlockDisplayName Action = "unlock_display_name"
	ActionForceLogout       Action = "force_logout"
	ActionUpdateSettings    Action = "update_settings"
	ActionSendTestEmail     Action = "send_test_email"
	ActionCreateInvite      Action = "create_invite"
	ActionDeleteInvite      Action = "delete_invite"

	ActionUpdateRolePermissions Action = "update_role_permissions"

	ActionFanficCommentDelete      Action = "fanfic_comment_delete"
	ActionFanficCommentDeleteAdmin Action = "fanfic_comment_delete_admin"
	ActionFanficCommentUpdateAdmin Action = "fanfic_comment_update_admin"

	ActionFanficDelete             Action = "fanfic_delete"
	ActionFanficDeleteAdmin        Action = "fanfic_delete_admin"
	ActionFanficUpdateAdmin        Action = "fanfic_update_admin"
	ActionFanficChapterDelete      Action = "fanfic_chapter_delete"
	ActionFanficChapterDeleteAdmin Action = "fanfic_chapter_delete_admin"
	ActionFanficChapterUpdateAdmin Action = "fanfic_chapter_update_admin"

	ActionCategoryMerge     Action = "category_merge"
	ActionCategoryApprove   Action = "category_approve"
	ActionCategoryRename    Action = "category_rename"
	ActionCategoryMediaType Action = "category_media_type"
	ActionCategoryReject    Action = "category_reject"
	ActionStoriesMove       Action = "stories_move"
	ActionUniverseDelete    Action = "universe_delete"
	ActionCharacterMerge    Action = "character_merge"
	ActionCharacterApprove  Action = "character_approve"
	ActionCharacterRename   Action = "character_rename"
	ActionCharacterMove     Action = "character_move"
	ActionCharacterReject   Action = "character_reject"
	ActionCharacterFanMade  Action = "character_fan_made"
	ActionCharacterOriginal Action = "character_make_original"

	ActionCharacterUpdateAdmin Action = "character_update_admin"
	ActionCharacterDeleteAdmin Action = "character_delete_admin"
	ActionGenreCreate          Action = "genre_create"

	ActionTwoFactorEnabled  Action = "two_factor_enabled"
	ActionTwoFactorDisabled Action = "two_factor_disabled"

	ActionChangePassword  Action = "change_password"
	ActionChangeEmail     Action = "change_email"
	ActionDeleteAccount   Action = "delete_account"
	ActionLoginBanned     Action = "login_banned"
	ActionBannedGifCreate Action = "banned_gif_create"
	ActionBannedGifDelete Action = "banned_gif_delete"
	ActionReportResolve   Action = "report_resolve"

	ActionAnnouncementCreate Action = "announcement_create"
	ActionAnnouncementUpdate Action = "announcement_update"
	ActionAnnouncementDelete Action = "announcement_delete"
	ActionAnnouncementPin    Action = "announcement_pin"

	ActionSuggestionStatus Action = "suggestion_status"
)

const (
	TargetUser     TargetType = "user"
	TargetSettings TargetType = "settings"
	TargetInvite   TargetType = "invite"
	TargetRole     TargetType = "role"

	TargetFanfic        TargetType = "fanfic"
	TargetFanficChapter TargetType = "fanfic_chapter"
	TargetBannedGif     TargetType = "banned_gif"

	TargetFanficComment TargetType = "fanfic_comment"

	TargetCategory  TargetType = "category"
	TargetCharacter TargetType = "character"
	TargetGenre     TargetType = "genre"
	TargetReport    TargetType = "report"

	TargetAnnouncement TargetType = "announcement"
	TargetSuggestion   TargetType = "suggestion"
)
