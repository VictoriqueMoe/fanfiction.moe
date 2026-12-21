package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.FollowingDto
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.PUT
import retrofit2.http.Path

interface FollowApi {
    @GET("subscriptions/{kind}/{id}")
    suspend fun following(@Path("kind") kind: String, @Path("id") id: String): FollowingDto

    @PUT("subscriptions/{kind}/{id}")
    suspend fun follow(@Path("kind") kind: String, @Path("id") id: String)

    @DELETE("subscriptions/{kind}/{id}")
    suspend fun unfollow(@Path("kind") kind: String, @Path("id") id: String)
}
