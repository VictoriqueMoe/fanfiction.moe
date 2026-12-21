package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.CommentBodyDto
import moe.fanfiction.app.net.dto.CommentListDto
import moe.fanfiction.app.net.dto.CreatedDto
import moe.fanfiction.app.net.dto.GifFavouriteDto
import moe.fanfiction.app.net.dto.GifFavouritesDto
import moe.fanfiction.app.net.dto.GifListDto
import moe.fanfiction.app.net.dto.LikerListDto
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.NewCommentDto
import okhttp3.MultipartBody
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.Multipart
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query

interface CommentApi {
    @GET("{place}/{id}/comments")
    suspend fun threads(
        @Path("place") place: String,
        @Path("id") id: String,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): CommentListDto

    @POST("{place}/{id}/comments")
    suspend fun post(@Path("place") place: String, @Path("id") id: String, @Body body: NewCommentDto): CreatedDto

    @Multipart
    @POST("{place}/{id}/comments")
    suspend fun postWithPictures(@Path("place") place: String, @Path("id") id: String, @Part parts: List<MultipartBody.Part>): CreatedDto

    @GET("{place}/{id}/comments/{comment}/likes")
    suspend fun likers(
        @Path("place") place: String,
        @Path("id") id: String,
        @Path("comment") commentId: String,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): LikerListDto

    @PUT("{family}/{id}")
    suspend fun edit(@Path("family") family: String, @Path("id") commentId: String, @Body body: CommentBodyDto)

    @DELETE("{family}/{id}")
    suspend fun delete(@Path("family") family: String, @Path("id") commentId: String)

    @POST("{family}/{id}/like")
    suspend fun like(@Path("family") family: String, @Path("id") commentId: String)

    @DELETE("{family}/{id}/like")
    suspend fun unlike(@Path("family") family: String, @Path("id") commentId: String)

    @GET("link-preview")
    suspend fun linkPreview(@Query("url") url: String): LinkPreviewDto
}

interface GifApi {
    @GET("giphy/search")
    suspend fun find(@Query("q") text: String): GifListDto

    @GET("giphy/trending")
    suspend fun trending(): GifListDto

    @GET("giphy/favourites")
    suspend fun favourites(): GifFavouritesDto

    @POST("giphy/favourites")
    suspend fun addFavourite(@Body gif: GifFavouriteDto)

    @DELETE("giphy/favourites/{id}")
    suspend fun removeFavourite(@Path("id") giphyId: String)
}
