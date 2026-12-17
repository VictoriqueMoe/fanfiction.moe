package moe.fanfiction.app.net

import java.io.File
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json
import okhttp3.Cookie
import okhttp3.CookieJar
import okhttp3.HttpUrl

@Serializable
private data class StoredCookie(
    val name: String,
    val value: String,
    val expiresAt: Long,
    val domain: String,
    val path: String,
    val secure: Boolean,
    val httpOnly: Boolean,
    val hostOnly: Boolean,
    val persistent: Boolean,
)

private fun Cookie.toStored() = StoredCookie(
    name = name,
    value = value,
    expiresAt = expiresAt,
    domain = domain,
    path = path,
    secure = secure,
    httpOnly = httpOnly,
    hostOnly = hostOnly,
    persistent = persistent,
)

private fun StoredCookie.toCookie(): Cookie {
    val builder = Cookie.Builder().name(name).value(value).path(path)

    if (hostOnly) {
        builder.hostOnlyDomain(domain)
    } else {
        builder.domain(domain)
    }

    if (persistent) {
        builder.expiresAt(expiresAt)
    }

    if (secure) {
        builder.secure()
    }

    if (httpOnly) {
        builder.httpOnly()
    }

    return builder.build()
}

class CookieStore(private val file: File, private val now: () -> Long) : CookieJar {
    private val cookies = load().toMutableList()

    @Synchronized
    override fun saveFromResponse(url: HttpUrl, cookies: List<Cookie>) {
        for (cookie in cookies) {
            this.cookies.removeAll { it.name == cookie.name && it.domain == cookie.domain && it.path == cookie.path }

            if (cookie.expiresAt > now()) {
                this.cookies.add(cookie)
            }
        }

        save()
    }

    @Synchronized
    override fun loadForRequest(url: HttpUrl): List<Cookie> =
        cookies.filter { it.expiresAt > now() && it.matches(url) }

    private fun load(): List<Cookie> {
        if (!file.exists()) {
            return emptyList()
        }

        return try {
            Json.decodeFromString<List<StoredCookie>>(file.readText()).map { it.toCookie() }
        } catch (_: SerializationException) {
            emptyList()
        }
    }

    private fun save() {
        val next = File(file.parentFile, "${file.name}.next")
        next.writeText(Json.encodeToString(cookies.map { it.toStored() }))

        if (!next.renameTo(file)) {
            file.writeText(next.readText())
            next.delete()
        }
    }
}
