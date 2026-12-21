package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class StaffMemberDto(
    val id: String = "",
    val username: String = "",
    @SerialName("display_name") val displayName: String = "",
    val role: String = "",
    val banned: Boolean = false,
    val locked: Boolean = false,
    @SerialName("created_at") val createdAt: String = "",
    val email: String = "",
    @SerialName("email_verified") val emailVerified: Boolean = false,
    @SerialName("display_name_locked") val displayNameLocked: Boolean = false,
    @SerialName("ban_reason") val banReason: String = "",
    @SerialName("banned_at") val bannedAt: String = "",
    @SerialName("banned_by") val bannedBy: UserDto? = null,
    @SerialName("lock_reason") val lockReason: String = "",
    @SerialName("locked_at") val lockedAt: String = "",
)

@Serializable
data class StaffMembersDto(
    val users: List<StaffMemberDto> = emptyList(),
    val total: Int = 0,
    @SerialName("total_capped") val totalCapped: Boolean = false,
)

@Serializable
data class RoleDto(val role: String)

@Serializable
data class ReasonDto(val reason: String)

@Serializable
data class NewPasswordDto(val password: String = "")

@Serializable
data class EmailDto(val email: String)

@Serializable
data class DisplayNameDto(@SerialName("display_name") val displayName: String)

@Serializable
data class LockedDto(val locked: Boolean)

@Serializable
data class AuditEntryDto(
    val id: Long = 0,
    @SerialName("actor_name") val actorName: String = "",
    @SerialName("actor_username") val actorUsername: String = "",
    val action: String = "",
    val details: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("subject_id") val subjectId: String = "",
    @SerialName("subject_name") val subjectName: String = "",
    @SerialName("subject_username") val subjectUsername: String = "",
)

@Serializable
data class AuditLogDto(val entries: List<AuditEntryDto> = emptyList(), val total: Int = 0)

@Serializable
data class StaffReportDto(
    val id: Long = 0,
    val reporter: UserDto = UserDto(),
    val subject: UserDto? = null,
    @SerialName("target_type") val targetType: String = "",
    @SerialName("target_id") val targetId: String = "",
    @SerialName("context_id") val contextId: String = "",
    val excerpt: String = "",
    val reason: String = "",
    val status: String = "",
    @SerialName("resolved_by") val resolvedBy: String = "",
    @SerialName("resolved_by_username") val resolvedByUsername: String = "",
    @SerialName("resolution_comment") val resolutionComment: String = "",
    @SerialName("resolved_at") val resolvedAt: String = "",
    @SerialName("created_at") val createdAt: String = "",
)

@Serializable
data class ReportsDto(val reports: List<StaffReportDto> = emptyList(), val total: Int = 0)

@Serializable
data class ResolveDto(val comment: String)

@Serializable
data class InviteDto(
    val code: String = "",
    @SerialName("used_at") val usedAt: String = "",
    @SerialName("created_at") val createdAt: String = "",
)

@Serializable
data class InvitesDto(val invites: List<InviteDto> = emptyList(), val total: Int = 0)

@Serializable
data class PermissionDto(val permission: String = "", val label: String = "")

@Serializable
data class RolePermissionsDto(val role: String = "", val label: String = "", val permissions: List<String> = emptyList())

@Serializable
data class PermissionsDto(val permissions: List<PermissionDto> = emptyList(), val roles: List<RolePermissionsDto> = emptyList())

@Serializable
data class PermissionSetDto(val permissions: List<String>)

@Serializable
data class SiteSettingsDto(val settings: Map<String, String> = emptyMap())

@Serializable
data class BannedGifDto(
    val kind: String = "",
    val value: String = "",
    val reason: String = "",
    @SerialName("created_at") val createdAt: String = "",
)

@Serializable
data class BannedGifsDto(val entries: List<BannedGifDto> = emptyList())

@Serializable
data class BanGifDto(val input: String, val reason: String)

@Serializable
data class AnnouncementSaveDto(val title: String, val body: String)

@Serializable
data class PinnedDto(val pinned: Boolean)

@Serializable
data class GenreDto(val name: String)
