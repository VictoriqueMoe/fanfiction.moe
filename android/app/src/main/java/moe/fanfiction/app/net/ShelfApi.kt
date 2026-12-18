package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.BookmarkListDto
import moe.fanfiction.app.net.dto.FollowedListDto
import moe.fanfiction.app.net.dto.SeriesListDto
import moe.fanfiction.app.net.dto.StoryListDto
import retrofit2.http.GET
import retrofit2.http.Path
import retrofit2.http.Query

interface ShelfApi {
    @GET("users/{username}/bookmarks")
    suspend fun bookmarks(
        @Path("username") username: String,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): BookmarkListDto

    @GET("me/reading/{shelf}")
    suspend fun reading(
        @Path("shelf") shelf: String,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): StoryListDto

    @GET("subscriptions")
    suspend fun followed(
        @Query("kind") kind: String,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): FollowedListDto

    @GET("users/{username}/series")
    suspend fun series(
        @Path("username") username: String,
        @Query("search") search: String?,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): SeriesListDto
}
