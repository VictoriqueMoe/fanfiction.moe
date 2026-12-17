package moe.fanfiction.app.update

import moe.fanfiction.app.net.dto.SiteInfoDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class VersionsTest {
    private fun info(latest: String = "", minimum: String = "", url: String = "https://example.com/app") =
        SiteInfoDto(appLatestVersion = latest, appMinimumVersion = minimum, appDownloadUrl = url)

    @Test
    fun `versions are compared as numbers`() {
        assertTrue(isOlder("1.9.0", than = "1.10.0"))
        assertFalse(isOlder("1.10.0", than = "1.9.0"))
        assertFalse(isOlder("1.2", than = "1.2.0"))
        assertTrue(isOlder("1.2.0", than = "v1.2.1"))
    }

    @Test
    fun `an empty or mistyped setting never locks anyone out`() {
        assertEquals(UpdateNeed.None, updateNeed("1.0.0", info()))
        assertEquals(UpdateNeed.None, updateNeed("1.0.0", info(latest = "soon", minimum = "two")))
        assertEquals(UpdateNeed.None, updateNeed("1.0.0", null))
    }

    @Test
    fun `a newer version is offered and a required one is demanded`() {
        assertEquals(UpdateNeed.Available, updateNeed("1.0.0", info(latest = "1.1.0")))
        assertEquals(UpdateNeed.None, updateNeed("1.1.0", info(latest = "1.1.0", minimum = "1.1.0")))
        assertEquals(UpdateNeed.Required, updateNeed("1.0.0", info(latest = "1.1.0", minimum = "1.1.0")))
        assertEquals(UpdateNeed.None, updateNeed("1.0.0", info(latest = "1.1.0", url = "")))
    }
}
