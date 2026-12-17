package moe.fanfiction.app.net

import java.io.File
import okhttp3.Cookie
import okhttp3.HttpUrl.Companion.toHttpUrl
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class CookieStoreTest {
    @get:Rule
    val folder = TemporaryFolder()

    private val site = "https://fanfiction.moe/api/v1/auth/login".toHttpUrl()
    private var now = 1_000L

    private fun file() = File(folder.root, "cookies.json")

    private fun store() = CookieStore(file()) { now }

    private fun cookie(name: String, value: String = "v", expiresAt: Long? = null): Cookie {
        val builder = Cookie.Builder().name(name).value(value).hostOnlyDomain("fanfiction.moe").path("/").secure().httpOnly()

        if (expiresAt != null) {
            builder.expiresAt(expiresAt)
        }

        return builder.build()
    }

    private fun names(store: CookieStore, url: String) = store.loadForRequest(url.toHttpUrl()).map { it.name }

    @Test
    fun `a login survives the app being closed`() {
        store().saveFromResponse(site, listOf(cookie("__Host-ffm_session", "abc", expiresAt = 5_000)))

        assertEquals("abc", store().loadForRequest(site).single().value)
    }

    @Test
    fun `a cookie without an end date survives the app being closed`() {
        store().saveFromResponse(site, listOf(cookie("__Host-ffm_session")))

        assertEquals(listOf("__Host-ffm_session"), names(store(), "https://fanfiction.moe/"))
    }

    @Test
    fun `cookies go only to the site that set them`() {
        val store = store()
        store.saveFromResponse(site, listOf(cookie("__Host-ffm_session")))

        assertTrue(names(store, "https://example.com/").isEmpty())
        assertTrue(names(store, "https://other.fanfiction.moe/").isEmpty())
        assertTrue(names(store, "http://fanfiction.moe/").isEmpty())
    }

    @Test
    fun `a cookie past its end date is not sent`() {
        val store = store()
        store.saveFromResponse(site, listOf(cookie("__Host-ffm_session", expiresAt = 5_000)))

        now = 5_001

        assertTrue(names(store, "https://fanfiction.moe/").isEmpty())
    }

    @Test
    fun `logging out removes the login and keeps the trusted device`() {
        val store = store()
        store.saveFromResponse(site, listOf(cookie("__Host-ffm_session", expiresAt = 5_000), cookie("__Host-ffm_trusted_device", expiresAt = 5_000)))

        store.saveFromResponse(site, listOf(cookie("__Host-ffm_session", value = "", expiresAt = 0)))

        assertEquals(listOf("__Host-ffm_trusted_device"), names(store(), "https://fanfiction.moe/"))
    }

    @Test
    fun `a damaged file means signed out, not a crash`() {
        file().writeText("{not json")

        assertTrue(names(store(), "https://fanfiction.moe/").isEmpty())
    }
}
