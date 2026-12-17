package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.SiteInfoDto
import retrofit2.http.GET

interface SiteApi {
    @GET("site-info")
    suspend fun info(): SiteInfoDto
}
