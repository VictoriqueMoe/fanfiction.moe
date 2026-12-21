package moe.fanfiction.app.ui

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDecoration
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class RichTextTest {
    private fun read(html: String) = richText(html,"https://fanfiction.moe")

    private fun paragraph(html: String) = read(html).single() as Block.Paragraph

    private fun words(blocks: List<Block>): String = blocks.joinToString(" ") { block ->
        when (block) {
            is Block.Paragraph -> block.text.text
            is Block.Heading -> block.text.text
            is Block.Quote -> words(block.blocks)
            is Block.BulletList -> block.items.joinToString(" ", transform = ::words)
            is Block.NumberedList -> block.items.joinToString(" ", transform = ::words)
            is Block.Code -> block.text
            is Block.Picture -> block.description
            Block.Rule -> ""
        }
    }

    @Test
    fun `paragraphs are split and stray spaces dropped`() {
        val blocks = read("<p> The harbour\n   had never  been dark. </p>\n<p></p><p>Forty-one.</p>")

        assertEquals(listOf("The harbour had never been dark.", "Forty-one."), blocks.map { (it as Block.Paragraph).text.text })
    }

    @Test
    fun `words either side of styled text keep their spaces`() {
        val text = paragraph("<p>She <em>counted</em> <strong>again</strong>.</p>").text

        assertEquals("She counted again.", text.text)
        assertEquals(FontStyle.Italic, text.spanStyles.single { it.item.fontStyle != null }.item.fontStyle)
        assertEquals(FontWeight.Bold, text.spanStyles.single { it.item.fontWeight != null }.item.fontWeight)
    }

    @Test
    fun `underline and strike can be on the same words`() {
        val style = paragraph("<p><u><s>gone</s></u></p>").text.spanStyles.last().item

        assertTrue(style.textDecoration!!.contains(TextDecoration.Underline))
        assertTrue(style.textDecoration!!.contains(TextDecoration.LineThrough))
    }

    @Test
    fun `alignment and colour are kept`() {
        val centred = paragraph("""<p style="text-align: center"><span style="color: #a3305a">red</span> <span style="color: rgb(1, 2, 3)">dark</span></p>""")

        assertEquals(TextAlign.Center, centred.align)
        assertEquals(listOf(Color(0xFFA3305A), Color(1, 2, 3)), centred.text.spanStyles.map { it.item.color }.filter { it != Color.Unspecified })
    }

    @Test
    fun `a line break stays inside its paragraph`() {
        assertEquals("one\ntwo", paragraph("<p>one<br>two</p>").text.text)
    }

    @Test
    fun `headings, rules and quotes are their own blocks`() {
        val blocks = read("<h2>Part One</h2><hr><blockquote><p>You were here.</p><p>All night.</p></blockquote>")

        assertEquals(2, (blocks[0] as Block.Heading).level)
        assertEquals(Block.Rule, blocks[1])
        assertEquals(2, (blocks[2] as Block.Quote).blocks.size)
    }

    @Test
    fun `lists keep their order, their start and the lists inside them`() {
        val list = read("""<ol start="3"><li><p>lamp</p></li><li>hook<ul><li>brass</li></ul></li></ol>""").single() as Block.NumberedList

        assertEquals(3, list.start)
        assertEquals("lamp", words(list.items[0]))
        assertTrue(list.items[1][1] is Block.BulletList)
    }

    @Test
    fun `links on the site get its address and unsafe ones lose theirs`() {
        val text = paragraph("""<p><a href="/stories/1">story</a> <a href="javascript:alert(1)">bad</a></p>""").text
        val links = text.getLinkAnnotations(0, text.length).map { (it.item as LinkAnnotation.Url).url }

        assertEquals("story bad", text.text)
        assertEquals(listOf("https://fanfiction.moe/stories/1"), links)
    }

    @Test
    fun `pictures split the text around them and get the site's address`() {
        val blocks = read("""<p>before<img src="/uploads/story-images/a.webp" alt="A lamp" width="640" height="360">after</p>""")

        assertEquals("before", words(blocks.take(1)))
        assertEquals(Block.Picture("https://fanfiction.moe/uploads/story-images/a.webp", "A lamp", 640, 360), blocks[1])
        assertEquals("after", words(blocks.drop(2)))
    }

    @Test
    fun `a picture the writer has not added yet is left out`() {
        assertTrue(read("""<p><img data-picture-waiting="https://example.com/a.png" alt=""></p>""").isEmpty())
    }

    @Test
    fun `code keeps its spacing`() {
        assertEquals(Block.Code("a\n  b"), read("<pre><code>a\n  b\n</code></pre>").single())
    }

    @Test
    fun `no word is lost from HTML the app has no design for`() {
        val html = """
            <table><caption>Lamps</caption><tr><th>Pier</th><td>nine</td></tr></table>
            <details><summary>Spoiler</summary>drowned</details>
            <p><ruby>灯台<rt>とうだい</rt></ruby> <mark>marked</mark> <nonsense>unknown</nonsense> <q>said</q></p>
            <dl><dt>Mole</dt><dd>a wall</dd></dl><figure><figcaption>below</figcaption></figure>loose
        """.trimIndent()
        val text = words(read(html))

        for (word in listOf("Lamps", "Pier", "nine", "Spoiler", "drowned", "灯台", "(とうだい)", "marked", "unknown", "“said”", "Mole", "a wall", "below", "loose")) {
            assertTrue("$word is missing from: $text", text.contains(word))
        }
    }

    @Test
    fun `notes turn plain addresses, names and GIFs into what they are, as the site does`() {
        val html = "<p>thanks @wren-a, see (https://example.com/post). <a href=\"https://a.example\">https://b.example</a> me@mail.example</p>" +
            "<p>look https://media2.giphy.com/media/x/giphy.gif now</p>"
        val blocks = richText(html, "https://fanfiction.moe", findLinks = true)
        val links = (blocks.first() as Block.Paragraph).text.let { text ->
            text.getLinkAnnotations(0, text.length).map { (val item, val start, val end) -> text.text.substring(start, end) to (item as LinkAnnotation.Url).url }
        }

        assertEquals(
            listOf(
                "@wren-a" to "https://fanfiction.moe/users/wren-a",
                "https://example.com/post" to "https://example.com/post",
                "https://b.example" to "https://a.example",
            ),
            links,
        )
        assertEquals(listOf("look", "GIF", "now"), blocks.drop(1).map { if (it is Block.Picture) it.description else (it as Block.Paragraph).text.text })
        assertEquals("thanks @wren-a, see (https://example.com/post). https://b.example me@mail.example", (blocks.first() as Block.Paragraph).text.text)
        assertEquals(0, (read(html).first() as Block.Paragraph).text.getLinkAnnotations(0, 10).size)
    }

    @Test
    fun `text with no tags is one paragraph`() {
        assertEquals("Just words & more", paragraph("Just words &amp; more").text.text)
    }
}
