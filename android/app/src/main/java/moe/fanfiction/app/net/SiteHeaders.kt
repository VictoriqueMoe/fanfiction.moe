package moe.fanfiction.app.net

import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.Request

fun withSiteHeaders(request: Request, site: String, version: String, languages: List<String>): Request {
    if (request.url.host != site.toHttpUrl().host) {
        return request
    }

    val builder = request.newBuilder().header("X-FFM-Client", "android/$version")

    if (request.method == "GET" && languages.isNotEmpty()) {
        builder.header("X-FFM-Languages", languages.joinToString(","))
    }

    return builder.build()
}
