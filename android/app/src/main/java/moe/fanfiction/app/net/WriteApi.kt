package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.CastDto
import moe.fanfiction.app.net.dto.ChapterSaveDto
import moe.fanfiction.app.net.dto.UrlsDto
import moe.fanfiction.app.net.dto.CreatedDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomsDto
import moe.fanfiction.app.net.dto.ImageDto
import moe.fanfiction.app.net.dto.ImportResultDto
import moe.fanfiction.app.net.dto.CharacterSaveDto
import moe.fanfiction.app.net.dto.LoreOrderDto
import moe.fanfiction.app.net.dto.LoreSaveDto
import moe.fanfiction.app.net.dto.NamesDto
import moe.fanfiction.app.net.dto.RelationshipsDto
import moe.fanfiction.app.net.dto.UniverseSaveDto
import moe.fanfiction.app.net.dto.NewFandomDto
import moe.fanfiction.app.net.dto.NewUniverseDto
import moe.fanfiction.app.net.dto.NothingDto
import moe.fanfiction.app.net.dto.PositionDto
import moe.fanfiction.app.net.dto.SearchResultsDto
import moe.fanfiction.app.net.dto.SeriesOrderDto
import moe.fanfiction.app.net.dto.SeriesSaveDto
import moe.fanfiction.app.net.dto.SeriesStoryDto
import moe.fanfiction.app.net.dto.StorySaveDto
import moe.fanfiction.app.net.dto.TagsDto
import moe.fanfiction.app.net.dto.UniversesDto
import okhttp3.MultipartBody
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.Multipart
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query

interface WriteApi {
    @POST("fanfics")
    suspend fun create(@Body story: StorySaveDto): CreatedDto

    @PUT("fanfics/{id}")
    suspend fun update(@Path("id") id: String, @Body story: StorySaveDto)

    @DELETE("fanfics/{id}")
    suspend fun delete(@Path("id") id: String)

    @Multipart
    @POST("fanfics/{id}/cover")
    suspend fun cover(@Path("id") id: String, @Part image: MultipartBody.Part): ImageDto

    @DELETE("fanfics/{id}/cover")
    suspend fun removeCover(@Path("id") id: String)

    @POST("fanfics/{id}/chapters")
    suspend fun addChapter(@Path("id") storyId: String, @Body chapter: ChapterSaveDto): CreatedDto

    @PUT("fanfic-chapters/{id}")
    suspend fun saveChapter(@Path("id") chapterId: String, @Body chapter: ChapterSaveDto)

    @DELETE("fanfic-chapters/{id}")
    suspend fun deleteChapter(@Path("id") chapterId: String)

    @Multipart
    @POST("fanfics/images")
    suspend fun picture(@Part image: MultipartBody.Part): ImageDto

    @POST("fanfics/images/kept")
    suspend fun keptPictures(@Body pictures: UrlsDto): UrlsDto

    @PUT("fanfics/{id}/profile-position")
    suspend fun place(@Path("id") id: String, @Body position: PositionDto)

    @GET("fanfic-tags")
    suspend fun tags(@Query("q") text: String, @Query("limit") limit: Int): TagsDto

    @POST("categories/check")
    suspend fun checkFandom(@Body fandom: NewFandomDto): Response<FandomDto>

    @GET("me/categories")
    suspend fun writtenIn(@Query("limit") limit: Int): FandomsDto

    @POST("titles/{kind}/{externalId}/fandom")
    suspend fun fandomOfTitle(@Path("kind") kind: String, @Path("externalId") externalId: String, @Body nothing: NothingDto): FandomDto

    @POST("categories/{id}/listed-title")
    suspend fun linkToTitle(@Path("id") id: String, @Body nothing: NothingDto): FandomDto

    @GET("characters")
    suspend fun cast(@Query("category_ids") fandomIds: String): CastDto

    @GET("me/characters/without-fandom")
    suspend fun ownCharacters(): CastDto

    @GET("search")
    suspend fun search(
        @Query("q") text: String,
        @Query("types") types: String,
        @Query("parents") parents: String?,
        @Query("limit") limit: Int,
    ): SearchResultsDto

    @GET("me/universes")
    suspend fun universes(): UniversesDto

    @POST("universes")
    suspend fun startUniverse(@Body universe: NewUniverseDto): FandomDto

    @GET("stories/{id}/pending-characters")
    suspend fun pendingCharacters(@Path("id") id: String): NamesDto

    @DELETE("stories/{id}/pending-characters")
    suspend fun clearPendingCharacters(@Path("id") id: String)

    @Multipart
    @POST("imports")
    suspend fun import(@Part parts: List<MultipartBody.Part>): ImportResultDto

    @POST("series")
    suspend fun startSeries(@Body series: SeriesSaveDto): CreatedDto

    @PUT("series/{id}")
    suspend fun saveSeries(@Path("id") id: String, @Body series: SeriesSaveDto)

    @DELETE("series/{id}")
    suspend fun deleteSeries(@Path("id") id: String)

    @POST("series/{id}/stories")
    suspend fun addToSeries(@Path("id") id: String, @Body story: SeriesStoryDto)

    @DELETE("series/{id}/stories/{storyId}")
    suspend fun takeOutOfSeries(@Path("id") id: String, @Path("storyId") storyId: String)

    @PUT("series/{id}/order")
    suspend fun orderSeries(@Path("id") id: String, @Body order: SeriesOrderDto)

    @Multipart
    @POST("series/{id}/cover")
    suspend fun seriesCover(@Path("id") id: String, @Part image: MultipartBody.Part): ImageDto

    @DELETE("series/{id}/cover")
    suspend fun removeSeriesCover(@Path("id") id: String)

    @PUT("characters/{id}")
    suspend fun saveCharacter(@Path("id") id: String, @Body character: CharacterSaveDto)

    @PUT("characters/{id}/relationships")
    suspend fun saveRelationships(@Path("id") id: String, @Body relationships: RelationshipsDto)

    @Multipart
    @POST("characters/{id}/image")
    suspend fun characterPicture(@Path("id") id: String, @Part image: MultipartBody.Part): ImageDto

    @DELETE("characters/{id}")
    suspend fun deleteCharacter(@Path("id") id: String)

    @POST("characters/{id}/canon")
    suspend fun makeCanon(@Path("id") id: String, @Body nothing: NothingDto): CreatedDto

    @PUT("universes/{id}")
    suspend fun saveUniverse(@Path("id") id: String, @Body universe: UniverseSaveDto)

    @Multipart
    @POST("universes/{id}/cover")
    suspend fun universeCover(@Path("id") id: String, @Part image: MultipartBody.Part): ImageDto

    @DELETE("universes/{id}/cover")
    suspend fun removeUniverseCover(@Path("id") id: String)

    @DELETE("universes/{id}")
    suspend fun deleteUniverse(@Path("id") id: String)

    @POST("universes/{id}/lore")
    suspend fun addLore(@Path("id") universeId: String, @Body page: LoreSaveDto): CreatedDto

    @PUT("lore/{id}")
    suspend fun saveLore(@Path("id") id: String, @Body page: LoreSaveDto)

    @DELETE("lore/{id}")
    suspend fun deleteLore(@Path("id") id: String)

    @PUT("universes/{id}/lore/order")
    suspend fun orderLore(@Path("id") universeId: String, @Body order: LoreOrderDto)
}
