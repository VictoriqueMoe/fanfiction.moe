package moe.fanfiction.app.story

import androidx.compose.ui.unit.sp
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.ui.handFont
import moe.fanfiction.app.ui.interfaceFont
import moe.fanfiction.app.ui.readingFont
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ReadingLookTest {
    private fun look(typeface: String = "", size: String = "", leading: String = "", measure: String = "") =
        lookOf(SettingsDto(readerTypeface = typeface, readerSize = size, readerLeading = leading, readerMeasure = measure))

    @Test
    fun `with nothing chosen it reads as the site does by default`() {
        assertEquals(Look("serif", "medium", "medium", "comfortable", PAGES), lookOf(SettingsDto()))
    }

    @Test
    fun `a choice the app does not know falls back on its own`() {
        val look = lookOf(SettingsDto(readerTypeface = "comic", readerSize = "huge", readerLayout = "sideways"))

        assertEquals(Look("serif", "huge", "medium", "comfortable", PAGES), look)
    }

    @Test
    fun `text sizes are the site's phone sizes, and its desktop sizes on a wide screen`() {
        assertEquals(listOf(15.2f, 17.28f, 19.52f, 22.4f), listOf("small", "medium", "large", "huge").map { readingStyle(look(size = it), wide = false).fontSize.value })
        assertEquals(listOf(16f, 18.88f, 21.6f, 25.6f), listOf("small", "medium", "large", "huge").map { readingStyle(look(size = it), wide = true).fontSize.value })
    }

    @Test
    fun `handwriting is larger at medium only`() {
        assertEquals(20.sp, readingStyle(look("hand"), wide = false).fontSize)
        assertEquals(20.sp, readingStyle(look("hand"), wide = true).fontSize)
        assertEquals(15.2f, readingStyle(look("hand", "small"), wide = false).fontSize.value)
    }

    @Test
    fun `the typeface and line spacing follow the choice`() {
        assertEquals(readingFont, readingStyle(look(), wide = false).fontFamily)
        assertEquals(handFont, readingStyle(look("hand"), wide = false).fontFamily)
        assertEquals(interfaceFont, readingStyle(look("sans"), wide = false).fontFamily)
        assertEquals(listOf(30f, 37f, 42f), listOf("compact", "comfortable", "airy").map { readingStyle(look("hand", leading = it), wide = false).lineHeight.value })
    }

    @Test
    fun `line width is counted in letters, and full has no limit`() {
        assertEquals(listOf(34, 44, 56), listOf("narrow", "medium", "wide").map { lineWidthOf(look(measure = it)) })
        assertNull(lineWidthOf(look(measure = "full")))
    }
}
