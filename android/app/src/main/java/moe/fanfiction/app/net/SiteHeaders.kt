package moe.fanfiction.app.net

import okhttp3.Request

fun withSiteHeaders(request: Request, version: String, languages: List<String>): Request {
    val builder = request.newBuilder().header("X-FFM-Client", "android/$version")

    if (request.method == "GET" && languages.isNotEmpty()) {
        builder.header("X-FFM-Languages", languages.joinToString(","))
    }

    return builder.build()
}
