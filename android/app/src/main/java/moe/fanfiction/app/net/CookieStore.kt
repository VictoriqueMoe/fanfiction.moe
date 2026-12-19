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

class CookieStore(
    private val file: File,
    private val unsealed: File,
    private val seal: (ByteArray) -> ByteArray?,
    private val open: (ByteArray) -> ByteArray?,
    private val now: () -> Long,
) : CookieJar {
    private val cookies = mutableListOf<Cookie>()
    private var loaded = false

    @Synchronized
    override fun saveFromResponse(url: HttpUrl, cookies: List<Cookie>) {
        load()

        for (cookie in cookies) {
            this.cookies.removeAll { it.name == cookie.name && it.domain == cookie.domain && it.path == cookie.path }

            if (cookie.expiresAt > now()) {
                this.cookies.add(cookie)
            }
        }

        save()
    }

    @Synchronized
    override fun loadForRequest(url: HttpUrl): List<Cookie> {
        load()

        return cookies.filter { it.expiresAt > now() && it.matches(url) }
    }

    private fun load() {
        if (loaded) {
            return
        }

        val sealed = file.exists()
        val older = unsealed.exists()
        val kept = when {
            sealed -> open(file.readBytes())?.decodeToString()
            older -> unsealed.readText()
            else -> ""
        }

        if (kept != null) {
            cookies += read(kept)
            loaded = true
        }

        File(unsealed.parentFile, "${unsealed.name}.next").delete()
        unsealed.delete()

        if (older && !sealed) {
            save()
        }
    }

    private fun read(text: String): List<Cookie> = try {
        Json.decodeFromString<List<StoredCookie>>(text).map { it.toCookie() }
    } catch (_: SerializationException) {
        emptyList()
    }

    private fun save() {
        val sealed = seal(Json.encodeToString(cookies.map { it.toStored() }).encodeToByteArray()) ?: return
        val next = File(file.parentFile, "${file.name}.next")
        next.writeBytes(sealed)

        if (!next.renameTo(file)) {
            file.writeBytes(sealed)
            next.delete()
        }
    }
}
