package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.BrowseDto
import moe.fanfiction.app.net.dto.CastDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomListDto
import moe.fanfiction.app.net.dto.GenresDto
import moe.fanfiction.app.net.dto.SearchResultsDto
import retrofit2.http.GET
import retrofit2.http.Path
import retrofit2.http.Query
import retrofit2.http.QueryMap

interface BrowseApi {
    @GET("browse")
    suspend fun browse(): BrowseDto

    @GET("media-types/{slug}/categories")
    suspend fun fandoms(@Path("slug") kind: String, @QueryMap query: Map<String, String>): FandomListDto

    @GET("categories/{id}")
    suspend fun fandom(@Path("id") id: String): FandomDto

    @GET("characters")
    suspend fun cast(@Query("category_ids") fandomId: String): CastDto

    @GET("fanfic-genres")
    suspend fun genres(): GenresDto

    @GET("search/quick")
    suspend fun suggestions(
        @Query("q") text: String,
        @Query("types") types: String,
        @Query("perType") perType: Int,
        @Query("language") language: String,
    ): SearchResultsDto

    @GET("search")
    suspend fun places(
        @Query("q") text: String,
        @Query("types") types: String,
        @Query("limit") limit: Int,
        @Query("language") language: String,
    ): SearchResultsDto
}
