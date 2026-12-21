package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.AnnouncementSaveDto
import moe.fanfiction.app.net.dto.AuditLogDto
import moe.fanfiction.app.net.dto.BanGifDto
import moe.fanfiction.app.net.dto.BannedGifsDto
import moe.fanfiction.app.net.dto.CategoryIdDto
import moe.fanfiction.app.net.dto.FiledStoriesDto
import moe.fanfiction.app.net.dto.IntoDto
import moe.fanfiction.app.net.dto.MediaTypeDto
import moe.fanfiction.app.net.dto.MoveStoriesDto
import moe.fanfiction.app.net.dto.MoveToDto
import moe.fanfiction.app.net.dto.MovedDto
import moe.fanfiction.app.net.dto.NameDto
import moe.fanfiction.app.net.dto.NothingDto
import moe.fanfiction.app.net.dto.StoryCharactersAskDto
import moe.fanfiction.app.net.dto.StoryCharactersDto
import moe.fanfiction.app.net.dto.WaitingCharactersDto
import moe.fanfiction.app.net.dto.WaitingFandomsDto
import moe.fanfiction.app.net.dto.CreatedDto
import moe.fanfiction.app.net.dto.DisplayNameDto
import moe.fanfiction.app.net.dto.EmailDto
import moe.fanfiction.app.net.dto.GenreDto
import moe.fanfiction.app.net.dto.ImageDto
import moe.fanfiction.app.net.dto.InviteDto
import moe.fanfiction.app.net.dto.InvitesDto
import moe.fanfiction.app.net.dto.LockedDto
import moe.fanfiction.app.net.dto.NewPasswordDto
import moe.fanfiction.app.net.dto.PermissionSetDto
import moe.fanfiction.app.net.dto.PermissionsDto
import moe.fanfiction.app.net.dto.PinnedDto
import moe.fanfiction.app.net.dto.ReasonDto
import moe.fanfiction.app.net.dto.ReportsDto
import moe.fanfiction.app.net.dto.ResolveDto
import moe.fanfiction.app.net.dto.RoleDto
import moe.fanfiction.app.net.dto.SiteSettingsDto
import moe.fanfiction.app.net.dto.StaffMemberDto
import moe.fanfiction.app.net.dto.StaffMembersDto
import okhttp3.MultipartBody
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.HTTP
import retrofit2.http.Multipart
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query

interface StaffApi {
    @GET("admin/users")
    suspend fun members(@Query("search") search: String?, @Query("limit") limit: Int, @Query("offset") offset: Int): StaffMembersDto

    @GET("admin/users/{id}")
    suspend fun member(@Path("id") id: String): StaffMemberDto

    @POST("admin/users/{id}/role")
    suspend fun giveRole(@Path("id") id: String, @Body role: RoleDto)

    @HTTP(method = "DELETE", path = "admin/users/{id}/role", hasBody = true)
    suspend fun removeRole(@Path("id") id: String, @Body role: RoleDto)

    @POST("admin/users/{id}/ban")
    suspend fun ban(@Path("id") id: String, @Body reason: ReasonDto)

    @POST("admin/users/{id}/unban")
    suspend fun unban(@Path("id") id: String)

    @POST("admin/users/{id}/lock")
    suspend fun lock(@Path("id") id: String, @Body reason: ReasonDto)

    @POST("admin/users/{id}/unlock")
    suspend fun unlock(@Path("id") id: String)

    @POST("admin/users/{id}/force-logout")
    suspend fun logOutEverywhere(@Path("id") id: String)

    @DELETE("admin/users/{id}")
    suspend fun deleteMember(@Path("id") id: String)

    @POST("admin/users/{id}/reset-password")
    suspend fun resetPassword(@Path("id") id: String): NewPasswordDto

    @PUT("admin/users/{id}/email")
    suspend fun changeEmail(@Path("id") id: String, @Body email: EmailDto)

    @POST("admin/users/{id}/verify-email")
    suspend fun verifyEmail(@Path("id") id: String)

    @POST("admin/users/{id}/unverify-email")
    suspend fun unverifyEmail(@Path("id") id: String)

    @PUT("admin/users/{id}/display-name")
    suspend fun changeDisplayName(@Path("id") id: String, @Body name: DisplayNameDto)

    @PUT("admin/users/{id}/display-name-lock")
    suspend fun lockDisplayName(@Path("id") id: String, @Body locked: LockedDto)

    @GET("admin/users/{id}/audit-log")
    suspend fun memberHistory(@Path("id") id: String, @Query("limit") limit: Int, @Query("offset") offset: Int): AuditLogDto

    @GET("admin/reports")
    suspend fun reports(@Query("status") status: String, @Query("limit") limit: Int, @Query("offset") offset: Int): ReportsDto

    @POST("admin/reports/{id}/resolve")
    suspend fun resolveReport(@Path("id") id: Long, @Body note: ResolveDto)

    @GET("admin/audit-log")
    suspend fun auditLog(@Query("action") action: String?, @Query("limit") limit: Int, @Query("offset") offset: Int): AuditLogDto

    @GET("admin/invites")
    suspend fun invites(@Query("limit") limit: Int, @Query("offset") offset: Int): InvitesDto

    @POST("admin/invites")
    suspend fun createInvite(): InviteDto

    @DELETE("admin/invites/{code}")
    suspend fun deleteInvite(@Path("code") code: String)

    @GET("admin/permissions")
    suspend fun permissions(): PermissionsDto

    @PUT("admin/permissions/roles/{role}")
    suspend fun savePermissions(@Path("role") role: String, @Body permissions: PermissionSetDto)

    @GET("admin/settings")
    suspend fun settings(): SiteSettingsDto

    @PUT("admin/settings")
    suspend fun saveSettings(@Body settings: SiteSettingsDto)

    @Multipart
    @POST("admin/settings/og-image")
    suspend fun previewImage(@Part image: MultipartBody.Part): ImageDto

    @POST("admin/settings/test-email")
    suspend fun testEmail()

    @GET("admin/banned-gifs")
    suspend fun bannedGifs(): BannedGifsDto

    @POST("admin/banned-gifs")
    suspend fun banGif(@Body ban: BanGifDto)

    @DELETE("admin/banned-gifs/{kind}/{value}")
    suspend fun liftGifBan(@Path("kind") kind: String, @Path("value") value: String)

    @POST("admin/announcements")
    suspend fun announce(@Body announcement: AnnouncementSaveDto): CreatedDto

    @PUT("admin/announcements/{id}")
    suspend fun saveAnnouncement(@Path("id") id: String, @Body announcement: AnnouncementSaveDto)

    @PUT("admin/announcements/{id}/pin")
    suspend fun pinAnnouncement(@Path("id") id: String, @Body pinned: PinnedDto)

    @DELETE("admin/announcements/{id}")
    suspend fun deleteAnnouncement(@Path("id") id: String)

    @POST("fanfic-genres")
    suspend fun addGenre(@Body genre: GenreDto)

    @GET("wrangling/categories")
    suspend fun waitingFandoms(@Query("search") search: String?, @Query("limit") limit: Int, @Query("offset") offset: Int): WaitingFandomsDto

    @GET("wrangling/characters")
    suspend fun waitingCharacters(@Query("search") search: String?, @Query("limit") limit: Int, @Query("offset") offset: Int): WaitingCharactersDto

    @POST("categories/{id}/approve")
    suspend fun approveFandom(@Path("id") id: String, @Body nothing: NothingDto)

    @PUT("categories/{id}/name")
    suspend fun renameFandom(@Path("id") id: String, @Body name: NameDto)

    @PUT("categories/{id}/media-type")
    suspend fun setMediaType(@Path("id") id: String, @Body mediaType: MediaTypeDto)

    @POST("categories/{id}/merge")
    suspend fun mergeFandom(@Path("id") id: String, @Body into: IntoDto)

    @POST("categories/{id}/reject")
    suspend fun rejectFandom(@Path("id") id: String, @Body moveTo: MoveToDto)

    @POST("characters/{id}/{kind}")
    suspend fun approveCharacter(@Path("id") id: String, @Path("kind") kind: String, @Body nothing: NothingDto)

    @PUT("characters/{id}/name")
    suspend fun renameCharacter(@Path("id") id: String, @Body name: NameDto)

    @PUT("characters/{id}/category")
    suspend fun moveCharacter(@Path("id") id: String, @Body category: CategoryIdDto)

    @POST("characters/{id}/merge")
    suspend fun mergeCharacter(@Path("id") id: String, @Body into: IntoDto)

    @POST("characters/{id}/reject")
    suspend fun rejectCharacter(@Path("id") id: String, @Body nothing: NothingDto)

    @GET("wrangling/categories/{id}/stories")
    suspend fun filedStories(
        @Path("id") id: String,
        @Query("author") author: String?,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): FiledStoriesDto

    @POST("wrangling/categories/{id}/story-characters")
    suspend fun storyCharacters(@Path("id") id: String, @Body ask: StoryCharactersAskDto): StoryCharactersDto

    @POST("categories/{id}/move-stories")
    suspend fun moveStories(@Path("id") id: String, @Body move: MoveStoriesDto): MovedDto
}
