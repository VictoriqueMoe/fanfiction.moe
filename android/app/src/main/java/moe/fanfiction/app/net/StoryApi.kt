package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterRefDto
import moe.fanfiction.app.net.dto.LanguagesDto
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadCheckDto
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

interface StoryApi {
    @GET("fanfics")
    suspend fun stories(@Query("rating") rating: String, @Query("sort") sort: String, @Query("limit") limit: Int): StoryListDto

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

    @GET("fanfic-languages")
    suspend fun languages(): LanguagesDto

    @POST("reads/challenge")
    suspend fun passReadCheck(@Body body: ReadCheckDto)
}
