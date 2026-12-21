package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.UserDto
import okhttp3.ResponseBody
import retrofit2.http.GET
import retrofit2.http.Path

interface HelpApi {
    @GET("help-pages/{file}")
    suspend fun page(@Path("file") file: String): ResponseBody

    @GET("staff")
    suspend fun staff(): List<UserDto>
}
