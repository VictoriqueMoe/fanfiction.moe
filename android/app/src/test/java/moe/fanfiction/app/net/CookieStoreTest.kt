package moe.fanfiction.app.net

import java.io.File
import kotlin.experimental.xor
import okhttp3.Cookie
import okhttp3.HttpUrl.Companion.toHttpUrl
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class CookieStoreTest {
    @get:Rule
    val folder = TemporaryFolder()

    private val site = "https://fanfiction.moe/api/v1/auth/login".toHttpUrl()
    private var now = 1_000L

    private fun file() = File(folder.root, "cookies.sealed")

    private fun older() = File(folder.root, "cookies.json")

    private fun scrambled(bytes: ByteArray): ByteArray = ByteArray(bytes.size) { bytes[it] xor 0x5A }

    private fun store(seal: (ByteArray) -> ByteArray? = ::scrambled, open: (ByteArray) -> ByteArray? = ::scrambled) =
        CookieStore(file(), older(), seal, open) { now }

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

    @Test
    fun `the login is written sealed, never as it is`() {
        store().saveFromResponse(site, listOf(cookie("__Host-ffm_session", "secret-value", expiresAt = 5_000)))

        val written = file().readBytes().toString(Charsets.ISO_8859_1)

        assertFalse(written.contains("secret-value"))
        assertFalse(written.contains("ffm_session"))
        assertFalse(older().exists())
    }

    @Test
    fun `a login kept unsealed by an older version is sealed, and the unsealed file removed`() {
        CookieStore(older(), File(folder.root, "none"), { it }, { it }) { now }
            .saveFromResponse(site, listOf(cookie("__Host-ffm_session", "abc", expiresAt = 5_000)))
        assertTrue(older().readText().contains("abc"))

        assertEquals("abc", store().loadForRequest(site).single().value)

        assertFalse(older().exists())
        assertFalse(file().readBytes().toString(Charsets.ISO_8859_1).contains("abc"))
        assertEquals("abc", store().loadForRequest(site).single().value)
    }

    @Test
    fun `a file this phone's key cannot open means signed out`() {
        store().saveFromResponse(site, listOf(cookie("__Host-ffm_session", expiresAt = 5_000)))

        assertTrue(names(store(open = { ByteArray(0) }), "https://fanfiction.moe/").isEmpty())
    }

    @Test
    fun `a file that could not be tried this once is tried again, and the login is still there`() {
        store().saveFromResponse(site, listOf(cookie("__Host-ffm_session", "abc", expiresAt = 5_000)))
        var working = false
        val store = store(open = { if (working) scrambled(it) else null })

        assertTrue(names(store, "https://fanfiction.moe/").isEmpty())

        working = true

        assertEquals("abc", store.loadForRequest(site).single().value)
    }

    @Test
    fun `when the login cannot be sealed the last good file is kept, and nothing is written unsealed`() {
        store().saveFromResponse(site, listOf(cookie("__Host-ffm_trusted_device", "kept", expiresAt = 5_000)))
        val store = store(seal = { null })

        store.saveFromResponse(site, listOf(cookie("__Host-ffm_session", "new", expiresAt = 5_000)))

        assertEquals(listOf("__Host-ffm_trusted_device", "__Host-ffm_session"), names(store, "https://fanfiction.moe/"))
        assertEquals(listOf("__Host-ffm_trusted_device"), names(store(), "https://fanfiction.moe/"))
        assertFalse(older().exists())
    }

    @Test
    fun `an unsealed copy left half written by an older version is removed too`() {
        val half = File(folder.root, "cookies.json.next")
        half.writeText("""[{"name":"__Host-ffm_session","value":"abc"}]""")

        names(store(), "https://fanfiction.moe/")

        assertFalse(half.exists())
    }
}
