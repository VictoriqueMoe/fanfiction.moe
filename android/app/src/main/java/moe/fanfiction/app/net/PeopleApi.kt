package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.net.dto.AnnouncementListDto
import moe.fanfiction.app.net.dto.BlockStatusDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.LatestAnnouncementDto
import moe.fanfiction.app.net.dto.LoreListDto
import moe.fanfiction.app.net.dto.LorePageDto
import moe.fanfiction.app.net.dto.PairingKindDto
import moe.fanfiction.app.net.dto.PairingListDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.ReportDto
import moe.fanfiction.app.net.dto.ReportedDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.StoryListDto
import moe.fanfiction.app.net.dto.UniverseListDto
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path
import retrofit2.http.Query

interface PeopleApi {
    @GET("users/{username}")
    suspend fun profile(@Path("username") username: String): ProfileDto

    @GET("users/{username}/fanfics")
    suspend fun stories(
        @Path("username") username: String,
        @Query("sort") sort: String,
        @Query("dir") direction: String?,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): StoryListDto

    @GET("users/{username}/universes")
    suspend fun universes(
        @Path("username") username: String,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): UniverseListDto

    @GET("users/{id}/block-status")
    suspend fun blockStatus(@Path("id") id: String): BlockStatusDto

    @POST("users/{id}/block")
    suspend fun block(@Path("id") id: String)

    @DELETE("users/{id}/block")
    suspend fun unblock(@Path("id") id: String)

    @POST("report")
    suspend fun report(@Body body: ReportDto): ReportedDto
}

interface WorldApi {
    @GET("characters/{id}")
    suspend fun character(@Path("id") id: String): CharacterProfileDto

    @GET("characters/{id}/pairings")
    suspend fun pairings(
        @Path("id") id: String,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): PairingListDto

    @PUT("pairings/{first}/{second}/subscription")
    suspend fun followPairing(@Path("first") first: String, @Path("second") second: String, @Body body: PairingKindDto)

    @GET("series/{id}")
    suspend fun series(@Path("id") id: String): SeriesDto

    @GET("universes")
    suspend fun universes(@Query("search") search: String?, @Query("limit") limit: Int, @Query("offset") offset: Int): UniverseListDto

    @GET("universes/{id}/lore")
    suspend fun lore(@Path("id") universeId: String): LoreListDto

    @GET("lore/{id}")
    suspend fun lorePage(@Path("id") id: String): LorePageDto

    @GET("announcements")
    suspend fun announcements(@Query("limit") limit: Int, @Query("offset") offset: Int): AnnouncementListDto

    @GET("announcements/latest")
    suspend fun latestAnnouncement(): LatestAnnouncementDto

    @GET("announcements/{id}")
    suspend fun announcement(@Path("id") id: String): AnnouncementDto
}
