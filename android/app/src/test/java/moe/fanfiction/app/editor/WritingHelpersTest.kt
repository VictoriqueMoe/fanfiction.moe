package moe.fanfiction.app.editor

import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

private const val MEGABYTE = 1024L * 1024

class WritingHelpersTest {
    private fun picture(name: String, megabytes: Long = 1, type: String = "image/png") = Picture("content://$name", name, megabytes * MEGABYTE, type)

    @Test
    fun `a name is looked up after an at sign and two letters, at the start or after a space`() {
        assertEquals("fer", Draft("Check with @fer").mentioning())
        assertEquals("fern_sample", Draft("@fern_sample").mentioning())
        assertNull(Draft("Check with @f").mentioning())
        assertNull(Draft("mail@fern").mentioning())
        assertNull(Draft("@fern ").mentioning())
        assertNull(Draft("@fern is here", from = 0, to = 5).mentioning())
        assertEquals("fe", Draft("@fern is here", from = 3).mentioning())
    }

    @Test
    fun `picking a person replaces what was typed and leaves the rest alone`() {
        val picked = Draft("Ask @fer about it", from = 8).mention("fer", "ferry_demo")

        assertEquals("Ask @ferry_demo  about it", picked.text)
        assertEquals(16, picked.from)
        assertEquals("@fern_sample ", Draft("@fe").mention("fe", "fern_sample").text)
    }

    @Test
    fun `a GIF is added at the end with a space on each side`() {
        assertEquals("https://i.giphy.com/a.gif ", Draft().withWord("https://i.giphy.com/a.gif").text)
        assertEquals("Look https://i.giphy.com/a.gif ", Draft("Look").withWord("https://i.giphy.com/a.gif").text)
        assertEquals("Look\nhttps://i.giphy.com/a.gif ", Draft("Look\n").withWord("https://i.giphy.com/a.gif").text)
        assertEquals(31, Draft("Look", from = 0).withWord("https://i.giphy.com/a.gif").from)
    }

    @Test
    fun `sizes read the way the site writes them`() {
        assertEquals(words(R.string.editor_size_bytes, "900"), sizeWords(900))
        assertEquals(words(R.string.editor_size_kilobytes, "1.5"), sizeWords(1536))
        assertEquals(words(R.string.editor_size_megabytes, "12.0"), sizeWords(12 * MEGABYTE))
        assertEquals(listOf("900 B", "1.5 KB", "12.0 MB"), listOf(900L, 1536L, 12 * MEGABYTE).map { english(sizeWords(it)) })
    }

    @Test
    fun `pictures that are too large or the wrong kind are refused by name`() {
        (val pictures, val refusals) = fitting(
            held = emptyList(),
            picked = listOf(picture("a.png"), picture("huge.jpg", 12, "image/jpeg"), picture("clip.heic", type = "image/heic")),
            most = 4,
            largest = 10 * MEGABYTE,
        )

        assertEquals(listOf("a.png"), pictures.map { it.name })
        assertEquals(
            listOf(
                words(R.string.editor_too_large, "huge.jpg", words(R.string.editor_size_megabytes, "12.0"), words(R.string.editor_size_megabytes, "10.0")),
                words(R.string.editor_not_a_picture, "clip.heic"),
            ),
            refusals,
        )
    }

    @Test
    fun `no more pictures are kept than the site takes, and none twice`() {
        val held = listOf(picture("a.png"), picture("b.png"), picture("c.png"))
        (val pictures, val refusals) = fitting(held, listOf(picture("a.png"), picture("d.png"), picture("e.png")), most = 4, largest = 10 * MEGABYTE)

        assertEquals(listOf("a.png", "b.png", "c.png", "d.png"), pictures.map { it.name })
        assertEquals(listOf(pluralWords(R.plurals.editor_only_pictures, 4)), refusals)
        assertEquals(emptyList<Words>(), fitting(held, listOf(picture("d.png")), 4, 10 * MEGABYTE).refusals)
    }
}
