package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.AvatarDto
import moe.fanfiction.app.net.dto.BannerDto
import moe.fanfiction.app.net.dto.ChangePasswordDto
import moe.fanfiction.app.net.dto.CodeDto
import moe.fanfiction.app.net.dto.CurrentPasswordDto
import moe.fanfiction.app.net.dto.EnrolmentDto
import moe.fanfiction.app.net.dto.ForgotPasswordDto
import moe.fanfiction.app.net.dto.LoginAnswerDto
import moe.fanfiction.app.net.dto.LoginDto
import moe.fanfiction.app.net.dto.PasswordDto
import moe.fanfiction.app.net.dto.ProfileSaveDto
import moe.fanfiction.app.net.dto.RecoveryCodesDto
import moe.fanfiction.app.net.dto.RegisterDto
import moe.fanfiction.app.net.dto.ResetPasswordDto
import moe.fanfiction.app.net.dto.SetEmailDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.TokenDto
import moe.fanfiction.app.net.dto.TwoFactorCodeDto
import moe.fanfiction.app.net.dto.TwoFactorStateDto
import okhttp3.MultipartBody
import okhttp3.ResponseBody
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.HTTP
import retrofit2.http.Multipart
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Streaming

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

    @POST("auth/register")
    suspend fun register(@Body body: RegisterDto)

    @POST("auth/forgot-password")
    suspend fun forgotPassword(@Body body: ForgotPasswordDto)

    @POST("auth/reset-password")
    suspend fun resetPassword(@Body body: ResetPasswordDto)

    @POST("auth/verify-email")
    suspend fun verifyEmail(@Body body: TokenDto)

    @POST("auth/resend-verification")
    suspend fun resendVerification()

    @POST("auth/set-email")
    suspend fun setEmail(@Body body: SetEmailDto)

    @PUT("auth/profile")
    suspend fun saveProfile(@Body body: ProfileSaveDto)

    @Multipart
    @POST("auth/avatar")
    suspend fun avatar(@Part picture: MultipartBody.Part): AvatarDto

    @Multipart
    @POST("auth/banner")
    suspend fun banner(@Part picture: MultipartBody.Part): BannerDto

    @PUT("auth/password")
    suspend fun changePassword(@Body body: ChangePasswordDto)

    @GET("auth/two-factor")
    suspend fun twoFactor(): TwoFactorStateDto

    @POST("auth/two-factor/enrolment")
    suspend fun startTwoFactor(@Body body: CurrentPasswordDto): EnrolmentDto

    @POST("auth/two-factor/confirmation")
    suspend fun confirmTwoFactor(@Body body: CodeDto): RecoveryCodesDto

    @HTTP(method = "DELETE", path = "auth/two-factor", hasBody = true)
    suspend fun stopTwoFactor(@Body body: CodeDto)

    @Streaming
    @GET("me/backup")
    suspend fun backup(): Response<ResponseBody>

    @HTTP(method = "DELETE", path = "auth/account", hasBody = true)
    suspend fun deleteAccount(@Body body: PasswordDto)
}
