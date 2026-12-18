package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterRefDto
import moe.fanfiction.app.net.dto.InspiredDto
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadingListDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.StoryListDto
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path
import retrofit2.http.Query
import retrofit2.http.QueryMap

interface StoryApi {
    @GET("fanfics")
    suspend fun stories(@QueryMap query: Map<String, String>, @Query("limit") limit: Int, @Query("offset") offset: Int): StoryListDto

    @GET("fanfics/{id}")
    suspend fun story(@Path("id") id: String): StoryDetailDto

    @GET("fanfics/{id}/chapters/{number}")
    suspend fun chapter(@Path("id") id: String, @Path("number") number: Int): ChapterDto

    @GET("fanfic-chapters/{id}")
    suspend fun chapterRef(@Path("id") id: String): ChapterRefDto

    @GET("me/reading")
    suspend fun reading(): ReadingListDto

    @PUT("fanfics/{id}/reading")
    suspend fun savePlace(@Path("id") id: String, @Body body: PlaceDto): ReadingStateDto

    @DELETE("fanfics/{id}/reading")
    suspend fun forgetReading(@Path("id") id: String)

    @PUT("fanfics/{id}/read-through")
    suspend fun markRead(@Path("id") id: String, @Body body: PlaceDto): ReadingStateDto

    @PUT("fanfics/{id}/unread-from")
    suspend fun markUnread(@Path("id") id: String, @Body body: PlaceDto): ReadingStateDto

    @POST("fanfics/{id}/kudos")
    suspend fun giveKudos(@Path("id") id: String)

    @DELETE("fanfics/{id}/kudos")
    suspend fun takeBackKudos(@Path("id") id: String)

    @PUT("fanfics/{id}/bookmark")
    suspend fun saveBookmark(@Path("id") id: String, @Body body: BookmarkDto)

    @DELETE("fanfics/{id}/bookmark")
    suspend fun removeBookmark(@Path("id") id: String)

    @GET("fanfics/{id}/inspired")
    suspend fun inspired(@Path("id") id: String, @Query("limit") limit: Int, @Query("offset") offset: Int): InspiredDto
}
