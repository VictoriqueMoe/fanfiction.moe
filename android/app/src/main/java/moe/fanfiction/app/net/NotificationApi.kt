package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.CountDto
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.NotificationListDto
import moe.fanfiction.app.net.dto.PhoneDto
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.Path
import retrofit2.http.Query

interface NotificationApi {
    @GET("notifications")
    suspend fun notifications(@Query("show") show: String, @Query("limit") limit: Int, @Query("offset") offset: Int): NotificationListDto

    @GET("notifications/{id}")
    suspend fun notification(@Path("id") id: Long): NotificationDto

    @GET("notifications/unread-count")
    suspend fun unreadCount(): CountDto

    @POST("notifications/{id}/read")
    suspend fun markRead(@Path("id") id: Long)

    @POST("notifications/read")
    suspend fun markAllRead()

    @POST("push/device")
    suspend fun registerPhone(@Body body: PhoneDto)
}
