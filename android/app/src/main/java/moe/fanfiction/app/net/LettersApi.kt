package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.CountDto
import moe.fanfiction.app.net.dto.FirstLetterDto
import moe.fanfiction.app.net.dto.LetterBodyDto
import moe.fanfiction.app.net.dto.LetterDto
import moe.fanfiction.app.net.dto.LettersDto
import moe.fanfiction.app.net.dto.ResolvedDto
import moe.fanfiction.app.net.dto.RoomDto
import moe.fanfiction.app.net.dto.RoomsDto
import okhttp3.MultipartBody
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.Multipart
import retrofit2.http.PATCH
import retrofit2.http.POST
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query

interface LettersApi {
    @GET("chat/rooms")
    suspend fun rooms(): RoomsDto

    @GET("chat/rooms/{room}")
    suspend fun room(@Path("room") roomId: String): RoomDto

    @GET("chat/rooms/{room}/messages")
    suspend fun letters(@Path("room") roomId: String, @Query("before") before: String?, @Query("limit") limit: Int): LettersDto

    @Multipart
    @POST("chat/rooms/{room}/messages")
    suspend fun send(@Path("room") roomId: String, @Part parts: List<MultipartBody.Part>): LetterDto

    @GET("chat/dm/{user}/resolve")
    suspend fun resolve(@Path("user") userId: String): ResolvedDto

    @Multipart
    @POST("chat/dm/{user}/messages")
    suspend fun sendFirst(@Path("user") userId: String, @Part parts: List<MultipartBody.Part>): FirstLetterDto

    @POST("chat/rooms/{room}/read")
    suspend fun markRead(@Path("room") roomId: String)

    @DELETE("chat/rooms/{room}")
    suspend fun leave(@Path("room") roomId: String)

    @PATCH("chat/messages/{letter}")
    suspend fun edit(@Path("letter") letterId: String, @Body body: LetterBodyDto): LetterDto

    @DELETE("chat/messages/{letter}")
    suspend fun delete(@Path("letter") letterId: String)

    @GET("chat/unread-count")
    suspend fun unreadCount(): CountDto
}
