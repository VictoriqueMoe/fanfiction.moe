package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.LoginAnswerDto
import moe.fanfiction.app.net.dto.LoginDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.TwoFactorCodeDto
import okhttp3.ResponseBody
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT

interface AccountApi {
    @GET("auth/session")
    suspend fun session(): ResponseBody

    @POST("auth/login")
    suspend fun login(@Body body: LoginDto): LoginAnswerDto

    @POST("auth/two-factor/verify")
    suspend fun verify(@Body body: TwoFactorCodeDto)

    @POST("auth/logout")
    suspend fun logout()

    @PUT("auth/settings")
    suspend fun saveSettings(@Body body: SettingsDto)
}
