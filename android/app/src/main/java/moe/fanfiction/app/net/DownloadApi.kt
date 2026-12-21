package moe.fanfiction.app.net

import okhttp3.ResponseBody
import retrofit2.http.GET
import retrofit2.http.Path
import retrofit2.http.Query
import retrofit2.http.Streaming
import retrofit2.http.Url

interface DownloadApi {
    @Streaming
    @GET("fanfics/{id}/download")
    suspend fun story(@Path("id") id: String, @Query("format") format: String): ResponseBody

    @Streaming
    @GET
    suspend fun picture(@Url address: String): ResponseBody
}
