package moe.fanfiction.app.staff

import androidx.annotation.StringRes
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.net.dto.AuditEntryDto
import moe.fanfiction.app.net.dto.StaffReportDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.people.ProfileTab
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val VIEW_ADMIN_PANEL = "view_admin_panel"
const val VIEW_USERS = "view_users"
const val MANAGE_REPORTS = "manage_reports"
const val WRANGLE = "wrangle_categories"
const val VIEW_AUDIT_LOG = "view_audit_log"
const val MANAGE_ROLES = "manage_roles"
const val MANAGE_SETTINGS = "manage_settings"
const val BAN_USER = "ban_user"
const val MANAGE_USER_EMAIL = "manage_user_email"
const val SET_EMAIL_VERIFIED = "set_email_verified"
const val MANAGE_USER_ACCOUNT = "manage_user_account"
const val RESET_PASSWORD = "reset_password"
const val DELETE_ANY_USER = "delete_any_user"
const val SUPER_ADMIN = "super_admin"

enum class StaffSection(val address: String, @StringRes val label: Int, val permission: String) {
    Members("users", R.string.staff_section_members, VIEW_USERS),
    Reports("reports", R.string.staff_section_reports, MANAGE_REPORTS),
    Wrangling("wrangling", R.string.staff_section_wrangling, WRANGLE),
    AuditLog("audit-log", R.string.staff_section_audit_log, VIEW_AUDIT_LOG),
    Invites("invites", R.string.staff_invites, MANAGE_ROLES),
    Roles("roles", R.string.staff_section_roles, MANAGE_ROLES),
    Announcements("announcements", R.string.staff_section_announcements, MANAGE_SETTINGS),
    Genres("genres", R.string.staff_section_genres, MANAGE_SETTINGS),
    BannedGifs("banned-gifs", R.string.staff_section_banned_gifs, MANAGE_SETTINGS),
    Settings("settings", R.string.staff_section_settings, MANAGE_SETTINGS),
}

private val roles = mapOf(
    "super_admin" to R.string.staff_role_super_admin,
    "admin" to R.string.staff_role_admin,
    "moderator" to R.string.staff_role_moderator,
    "wrangler" to R.string.staff_role_wrangler,
)

val roleChoices = listOf(
    "" to R.string.staff_role_member,
    "moderator" to R.string.staff_role_moderator,
    "wrangler" to R.string.staff_role_wrangler,
    "admin" to R.string.staff_role_admin,
)

val auditLabels = mapOf(
    "user_created" to R.string.staff_audit_user_created,
    "password_reset" to R.string.staff_audit_password_reset,
    "set_role" to R.string.staff_audit_set_role,
    "remove_role" to R.string.staff_audit_remove_role,
    "ban_user" to R.string.staff_audit_ban_user,
    "unban_user" to R.string.staff_audit_unban_user,
    "lock_user" to R.string.staff_audit_lock_user,
    "unlock_user" to R.string.staff_audit_unlock_user,
    "delete_user" to R.string.staff_audit_delete_user,
    "reset_password" to R.string.staff_audit_reset_password,
    "set_user_email" to R.string.staff_audit_set_user_email,
    "verify_user_email" to R.string.staff_audit_verify_user_email,
    "unverify_user_email" to R.string.staff_audit_unverify_user_email,
    "set_display_name" to R.string.staff_audit_set_display_name,
    "lock_display_name" to R.string.staff_audit_lock_display_name,
    "unlock_display_name" to R.string.staff_audit_unlock_display_name,
    "force_logout" to R.string.staff_audit_force_logout,
    "update_settings" to R.string.staff_audit_update_settings,
    "send_test_email" to R.string.staff_audit_send_test_email,
    "create_invite" to R.string.staff_audit_create_invite,
    "delete_invite" to R.string.staff_audit_delete_invite,
    "update_role_permissions" to R.string.staff_audit_update_role_permissions,
    "genre_create" to R.string.staff_audit_genre_create,
    "category_merge" to R.string.staff_audit_category_merge,
    "category_approve" to R.string.staff_audit_category_approve,
    "category_rename" to R.string.staff_audit_category_rename,
    "category_media_type" to R.string.staff_audit_category_media_type,
    "category_reject" to R.string.staff_audit_category_reject,
    "stories_move" to R.string.staff_audit_stories_move,
    "universe_delete" to R.string.staff_audit_universe_delete,
    "character_merge" to R.string.staff_audit_character_merge,
    "character_approve" to R.string.staff_audit_character_approve,
    "character_rename" to R.string.staff_audit_character_rename,
    "character_move" to R.string.staff_audit_character_move,
    "character_reject" to R.string.staff_audit_character_reject,
    "character_fan_made" to R.string.staff_audit_character_fan_made,
    "character_make_original" to R.string.staff_audit_character_make_original,
    "character_update_admin" to R.string.staff_audit_character_update_admin,
    "character_delete_admin" to R.string.staff_audit_character_delete_admin,
    "banned_gif_create" to R.string.staff_audit_banned_gif_create,
    "banned_gif_delete" to R.string.staff_audit_banned_gif_delete,
    "two_factor_enabled" to R.string.staff_audit_two_factor_enabled,
    "two_factor_disabled" to R.string.staff_audit_two_factor_disabled,
    "change_password" to R.string.staff_audit_change_password,
    "change_email" to R.string.staff_audit_change_email,
    "delete_account" to R.string.staff_audit_delete_account,
    "login_banned" to R.string.staff_audit_login_banned,
    "report_resolve" to R.string.staff_audit_report_resolve,
    "announcement_create" to R.string.staff_audit_announcement_create,
    "announcement_update" to R.string.staff_audit_announcement_update,
    "announcement_delete" to R.string.staff_audit_announcement_delete,
    "announcement_pin" to R.string.staff_audit_announcement_pin,
    "suggestion_status" to R.string.staff_audit_suggestion_status,
)

private val reportLabels = mapOf(
    "fanfic" to R.string.staff_report_fanfic,
    "chapter" to R.string.staff_report_chapter,
    "fanfic_comment" to R.string.staff_report_fanfic_comment,
    "chapter_comment" to R.string.staff_report_chapter_comment,
    "universe_comment" to R.string.staff_report_universe_comment,
    "lore_page_comment" to R.string.staff_report_lore_page_comment,
    "character_comment" to R.string.staff_report_character_comment,
    "announcement_comment" to R.string.staff_report_announcement_comment,
    "suggestion_comment" to R.string.staff_report_suggestion_comment,
    "bookmark" to R.string.staff_report_bookmark,
    "universe" to R.string.staff_report_universe,
    "lore_page" to R.string.staff_report_lore_page,
    "character" to R.string.staff_report_character,
    "user" to R.string.staff_report_user,
    "chat_message" to R.string.staff_report_chat_message,
)

fun sectionsFor(permissions: List<String>): List<StaffSection> =
    if (VIEW_ADMIN_PANEL in permissions) StaffSection.entries.filter { it.permission in permissions } else emptyList()

fun roleLabel(role: String): Words = words(roles[role] ?: R.string.staff_role_member)

fun auditLabel(action: String): Words = auditLabels[action]?.let { words(it) } ?: Said(action.replace('_', ' '))

fun auditBy(entry: AuditEntryDto): Words = if (entry.actorName.isEmpty()) words(R.string.staff_a_deleted_account) else Said(entry.actorName)

fun reportLabel(report: StaffReportDto): Words =
    reportLabels[report.targetType]?.let { words(it) } ?: words(R.string.staff_report_other, report.targetType.replace('_', ' '))

fun reportedPlace(report: StaffReportDto): Destination? {
    (val subject, val targetType, val targetId, val contextId) = report
    val comments = CommentKind.entries.firstOrNull { it.report == targetType }

    return when {
        comments != null -> Destination.Comments(comments, contextId, targetId).takeIf { contextId.isNotEmpty() }
        targetType == "fanfic" -> Destination.Story(targetId)
        targetType == "chapter" -> Destination.ChapterLink(targetId)
        targetType == "universe" -> Destination.Universe(targetId)
        targetType == "lore_page" -> Destination.Lore(targetId)
        targetType == "character" -> Destination.Character(targetId)
        targetType == "bookmark" && subject != null -> Destination.Profile(subject.username, ProfileTab.Bookmarks.address)
        targetType == "user" && subject != null -> Destination.Profile(subject.username)
        else -> null
    }
}

fun dealtWithBy(report: StaffReportDto): Words =
    words(R.string.staff_by, if (report.resolvedBy.isEmpty()) words(R.string.staff_moderator_who_left) else Said(report.resolvedBy))

fun nameOf(user: UserDto): String = user.displayName.ifEmpty { user.username }
