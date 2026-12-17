package moe.fanfiction.app.net

import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class SiteHeadersTest {
    private val read = Request.Builder().url("https://fanfiction.moe/api/v1/fanfics").build()

    @Test
    fun `every request names the app and its version`() {
        assertEquals("android/1.2.3", withSiteHeaders(read, "1.2.3", emptyList()).header("X-FFM-Client"))
    }

    @Test
    fun `chosen languages are sent when reading`() {
        assertEquals("en,ja", withSiteHeaders(read, "1.2.3", listOf("en", "ja")).header("X-FFM-Languages"))
    }

    @Test
    fun `no languages chosen means no header`() {
        assertNull(withSiteHeaders(read, "1.2.3", emptyList()).header("X-FFM-Languages"))
    }

    @Test
    fun `languages are not sent when writing`() {
        val write = read.newBuilder().post("{}".toRequestBody()).build()

        assertNull(withSiteHeaders(write, "1.2.3", listOf("en")).header("X-FFM-Languages"))
    }
}
