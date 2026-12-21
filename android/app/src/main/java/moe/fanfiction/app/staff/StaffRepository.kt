package moe.fanfiction.app.staff

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StaffApi
import moe.fanfiction.app.net.dto.AnnouncementSaveDto
import moe.fanfiction.app.net.dto.AuditEntryDto
import moe.fanfiction.app.net.dto.BanGifDto
import moe.fanfiction.app.net.dto.BannedGifDto
import moe.fanfiction.app.net.dto.DisplayNameDto
import moe.fanfiction.app.net.dto.EmailDto
import moe.fanfiction.app.net.dto.GenreDto
import moe.fanfiction.app.net.dto.InviteDto
import moe.fanfiction.app.net.dto.LockedDto
import moe.fanfiction.app.net.dto.PermissionSetDto
import moe.fanfiction.app.net.dto.PermissionsDto
import moe.fanfiction.app.net.dto.PinnedDto
import moe.fanfiction.app.net.dto.ReasonDto
import moe.fanfiction.app.net.dto.StaffReportDto
import moe.fanfiction.app.net.dto.ResolveDto
import moe.fanfiction.app.net.dto.RoleDto
import moe.fanfiction.app.net.dto.SiteSettingsDto
import moe.fanfiction.app.net.dto.StaffMemberDto
import moe.fanfiction.app.paging.Page
import okhttp3.MultipartBody

@Singleton
class StaffRepository @Inject constructor(
    private val api: StaffApi,
    private val calls: SiteCalls,
    private val site: SiteRepository,
    private val pictures: PictureFiles,
) {
    private val _deleted = MutableSharedFlow<StaffMemberDto>()

    val deleted: SharedFlow<StaffMemberDto> = _deleted

    suspend fun members(search: String, limit: Int, offset: Int): Result<Page<StaffMemberDto>> =
        calls.call { api.members(search.ifEmpty { null }, limit, offset) }.map { (val users, val total, val totalCapped) -> Page(users, total, totalCapped = totalCapped) }

    suspend fun member(id: String): Result<StaffMemberDto> = calls.call { api.member(id) }

    suspend fun setRole(id: String, role: String, current: String): Result<Unit> = calls.call {
        if (role.isEmpty()) {
            api.removeRole(id, RoleDto(current))
        } else {
            api.giveRole(id, RoleDto(role))
        }
    }

    suspend fun ban(id: String, reason: String): Result<Unit> = calls.call { api.ban(id, ReasonDto(reason)) }

    suspend fun unban(id: String): Result<Unit> = calls.call { api.unban(id) }

    suspend fun lock(id: String, reason: String): Result<Unit> = calls.call { api.lock(id, ReasonDto(reason)) }

    suspend fun unlock(id: String): Result<Unit> = calls.call { api.unlock(id) }

    suspend fun logOutEverywhere(id: String): Result<Unit> = calls.call { api.logOutEverywhere(id) }

    suspend fun delete(member: StaffMemberDto): Result<Unit> = calls.call { api.deleteMember(member.id) }.onSuccess { _deleted.emit(member) }

    suspend fun resetPassword(id: String): Result<String> = calls.call { api.resetPassword(id).password }

    suspend fun changeEmail(id: String, email: String): Result<Unit> = calls.call { api.changeEmail(id, EmailDto(email)) }

    suspend fun setVerified(id: String, verified: Boolean): Result<Unit> = calls.call {
        if (verified) {
            api.verifyEmail(id)
        } else {
            api.unverifyEmail(id)
        }
    }

    suspend fun changeDisplayName(id: String, name: String): Result<Unit> = calls.call { api.changeDisplayName(id, DisplayNameDto(name)) }

    suspend fun lockDisplayName(id: String, locked: Boolean): Result<Unit> = calls.call { api.lockDisplayName(id, LockedDto(locked)) }

    suspend fun history(id: String, limit: Int, offset: Int): Result<Page<AuditEntryDto>> =
        calls.call { api.memberHistory(id, limit, offset) }.map { (val entries, val total) -> Page(entries, total) }

    suspend fun reports(status: String, limit: Int, offset: Int): Result<Page<StaffReportDto>> =
        calls.call { api.reports(status, limit, offset) }.map { (val reports, val total) -> Page(reports, total) }

    suspend fun resolve(id: Long, note: String): Result<Unit> = calls.call { api.resolveReport(id, ResolveDto(note)) }

    suspend fun auditLog(action: String, limit: Int, offset: Int): Result<Page<AuditEntryDto>> =
        calls.call { api.auditLog(action.ifEmpty { null }, limit, offset) }.map { (val entries, val total) -> Page(entries, total) }

    suspend fun invites(limit: Int, offset: Int): Result<Page<InviteDto>> =
        calls.call { api.invites(limit, offset) }.map { (val invites, val total) -> Page(invites, total) }

    suspend fun createInvite(): Result<String> = calls.call { api.createInvite().code }

    suspend fun deleteInvite(code: String): Result<Unit> = calls.call { api.deleteInvite(code) }

    suspend fun permissions(): Result<PermissionsDto> = calls.call { api.permissions() }

    suspend fun savePermissions(role: String, permissions: Set<String>): Result<Unit> =
        calls.call { api.savePermissions(role, PermissionSetDto(permissions.sorted())) }

    suspend fun settings(): Result<Map<String, String>> = calls.call { api.settings().settings }

    suspend fun saveSettings(changed: Map<String, String>): Result<Unit> = calls.call { api.saveSettings(SiteSettingsDto(changed)) }.onSuccess { site.refresh() }

    suspend fun previewImage(picture: Picture): Result<String> =
        calls.call { api.previewImage(MultipartBody.Part.createFormData("image", picture.name, pictures.body(picture))).imageUrl }

    suspend fun testEmail(): Result<Unit> = calls.call { api.testEmail() }

    suspend fun bannedGifs(): Result<List<BannedGifDto>> = calls.call { api.bannedGifs().entries }

    suspend fun banGif(input: String, reason: String): Result<Unit> = calls.call { api.banGif(BanGifDto(input, reason)) }

    suspend fun liftGifBan(ban: BannedGifDto): Result<Unit> = calls.call { api.liftGifBan(ban.kind, ban.value) }

    suspend fun saveAnnouncement(id: String?, title: String, body: String): Result<Unit> = calls.call {
        if (id == null) {
            api.announce(AnnouncementSaveDto(title, body))
        } else {
            api.saveAnnouncement(id, AnnouncementSaveDto(title, body))
        }
    }

    suspend fun pinAnnouncement(id: String, pinned: Boolean): Result<Unit> = calls.call { api.pinAnnouncement(id, PinnedDto(pinned)) }

    suspend fun deleteAnnouncement(id: String): Result<Unit> = calls.call { api.deleteAnnouncement(id) }

    suspend fun addGenre(name: String): Result<Unit> = calls.call { api.addGenre(GenreDto(name)) }
}
