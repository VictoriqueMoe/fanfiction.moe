package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.CreatedDto
import moe.fanfiction.app.net.dto.SuggestionBodyDto
import moe.fanfiction.app.net.dto.SuggestionDto
import moe.fanfiction.app.net.dto.SuggestionListDto
import moe.fanfiction.app.net.dto.SuggestionStatusDto
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path
import retrofit2.http.Query

interface SuggestionApi {
    @GET("suggestions")
    suspend fun list(@Query("status") status: String, @Query("limit") limit: Int, @Query("offset") offset: Int): SuggestionListDto

    @GET("suggestions/{id}")
    suspend fun one(@Path("id") id: String): SuggestionDto

    @POST("suggestions")
    suspend fun send(@Body body: SuggestionBodyDto): CreatedDto

    @PUT("suggestions/{id}")
    suspend fun edit(@Path("id") id: String, @Body body: SuggestionBodyDto)

    @PUT("admin/suggestions/{id}/status")
    suspend fun mark(@Path("id") id: String, @Body status: SuggestionStatusDto)
}
