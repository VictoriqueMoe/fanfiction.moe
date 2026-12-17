package moe.fanfiction.app.net

import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

private const val SITE = "https://fanfiction.moe"

class SiteHeadersTest {
    private val read = Request.Builder().url("$SITE/api/v1/fanfics").build()

    @Test
    fun `every request to the site names the app and its version`() {
        assertEquals("android/1.2.3", withSiteHeaders(read, SITE, "1.2.3", emptyList()).header("X-FFM-Client"))
    }

    @Test
    fun `chosen languages are sent when reading`() {
        assertEquals("en,ja", withSiteHeaders(read, SITE, "1.2.3", listOf("en", "ja")).header("X-FFM-Languages"))
    }

    @Test
    fun `no languages chosen means no header`() {
        assertNull(withSiteHeaders(read, SITE, "1.2.3", emptyList()).header("X-FFM-Languages"))
    }

    @Test
    fun `languages are not sent when writing`() {
        val write = read.newBuilder().post("{}".toRequestBody()).build()

        assertNull(withSiteHeaders(write, SITE, "1.2.3", listOf("en")).header("X-FFM-Languages"))
    }

    @Test
    fun `pictures from other sites are asked for without saying anything about the reader`() {
        for (address in listOf("https://media.giphy.com/cat.gif", "https://fanfiction.moe.example.com/cat.gif")) {
            val other = withSiteHeaders(Request.Builder().url(address).build(), SITE, "1.2.3", listOf("en"))

            assertEquals(0, other.headers.size)
        }
    }
}
