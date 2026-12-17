package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.LanguagesDto
import moe.fanfiction.app.net.dto.ReadCheckDto
import moe.fanfiction.app.net.dto.SiteInfoDto
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST

interface SiteApi {
    @GET("site-info")
    suspend fun info(): SiteInfoDto

    @GET("fanfic-languages")
    suspend fun languages(): LanguagesDto

    @POST("reads/challenge")
    suspend fun passReadCheck(@Body body: ReadCheckDto)
}
