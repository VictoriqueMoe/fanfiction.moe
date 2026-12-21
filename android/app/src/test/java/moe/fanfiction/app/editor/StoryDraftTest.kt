package moe.fanfiction.app.editor

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class StoryDraftTest {
    private val picture = "/uploads/story-images/a_1.webp"

    private fun Draft.type(words: String): Draft = words.fold(this) { draft, letter ->
        draft.typed(draft.text.replaceRange(draft.from, draft.to, "$letter"), draft.from + 1, draft.from + 1)
    }

    private fun Draft.caret(at: Int): Draft = typed(text, at, at)

    private fun Draft.select(words: String): Draft {
        val start = text.indexOf(words)

        return typed(text, start, start + words.length)
    }

    private fun again(html: String) = draftOf(html, rich = true).toHtml()

    @Test
    fun `everything the site's chapter editor writes comes back out as it went in`() {
        val chapters = listOf(
            "<h2>One</h2><p>Plain</p><h3>Sub</h3>",
            "<p style=\"text-align: center;\">Middle</p><h2 style=\"text-align: right;\">Edge</h2><p style=\"text-align: justify;\">Wide</p>",
            "<p>a <span style=\"color: rgb(163, 48, 90);\">red</span> word and <span style=\"color: #0a0;\">green</span></p>",
            "<p>one</p><hr><p>two</p>",
            "<p>before</p><img src=\"$picture\" alt=\"A lamp\" width=\"120\" height=\"60\"><p>after</p>",
            "<p>before</p><img src=\"$picture\" alt=\"\"><p>after</p>",
            "<p>x</p><img data-picture-waiting=\"https://elsewhere.example/a.png\" alt=\"Far away\"><p>y</p>",
            "<p>line one<br>line two</p>",
            "<p>one</p><p></p><p></p><p>two</p>",
            "<p><u>under</u> and <code>code</code> and <strong><em>both</em></strong></p>",
            "<blockquote><p>said</p><h3>then</h3></blockquote><ul><li><p>oil</p></li></ul><ol><li><p>wick</p></li></ol>",
        )

        for (html in chapters) {
            assertEquals(html, again(html))
            assertFalse(html, changesShape(html, rich = true))
        }
    }

    @Test
    fun `headings the editor has no level for become the nearest one, and say the shape changes`() {
        assertEquals("<h2>Top</h2><h3>Deep</h3>", again("<h1>Top</h1><h5>Deep</h5>"))
        assertTrue(changesShape("<h1>Top</h1>", rich = true))
        assertTrue(changesShape("<table><tr><td>cell</td></tr></table>", rich = true))
        assertEquals("<p>cell</p>", again("<table><tr><td>cell</td></tr></table>"))
    }

    @Test
    fun `a picture from another site, or one with no address, waits to be uploaded`() {
        val draft = draftOf("<p>x</p><img src=\"https://elsewhere.example/a.png\" alt=\"Far\"><img alt=\"\">", rich = true)

        assertEquals(listOf(Block.Waiting, Block.Waiting), draft.pictures().map { it.second.block })
        assertEquals("https://elsewhere.example/a.png", draft.pictures().first().second.address)
        assertEquals("x\nPicture to upload: Far\nPicture to upload", draft.text)
        assertEquals(2, waiting(draft.toHtml()))
    }

    @Test
    fun `a line becomes a heading and back, and keeps it while its words change`() {
        val draft = Draft().type("Title\nwords").caret(2).toggleBlock(Block.Heading)

        assertEquals("<h2>Title</h2><p>words</p>", draft.toHtml())
        assertTrue(draft.isBlock(Block.Heading))
        assertEquals("<h2>TitXle</h2><p>words</p>", draft.caret(3).type("X").toHtml())
        assertEquals("<p>Title</p><p>words</p>", draft.toggleBlock(Block.Heading).toHtml())
        assertEquals("<h3>Title</h3><p>words</p>", draft.toggleBlock(Block.Subheading).toHtml())
    }

    @Test
    fun `a new line after a heading is plain, and a line typed above pushes the heading down with its words`() {
        val heading = Draft().type("Title").toggleBlock(Block.Heading)

        assertEquals("<h2>Title</h2><p>next</p>", heading.type("\nnext").toHtml())
        assertEquals("<p>above</p><h2>Title</h2>", heading.caret(0).type("\n").caret(0).type("above").toHtml())
    }

    @Test
    fun `joining two lines keeps the first line's style, and deleting a line takes its style with it`() {
        val draft = draftOf("<p>one</p><h2>two</h2><p>three</p>", rich = true)
        val joined = draft.typed("onetwo\nthree", 3, 3)
        val gone = draft.typed("one\nthree", 4, 4)

        assertEquals("<p>onetwo</p><p>three</p>", joined.toHtml())
        assertEquals("<p>one</p><p>three</p>", gone.toHtml())
    }

    @Test
    fun `alignment is set for every chosen line and carries on to the next line typed`() {
        val draft = Draft().type("one\ntwo\nthree").typed("one\ntwo\nthree", 1, 6).align(Align.Centre)

        assertEquals("<p style=\"text-align: center;\">one</p><p style=\"text-align: center;\">two</p><p>three</p>", draft.toHtml())
        assertEquals(Align.Centre, draft.alignment())
        assertEquals(Align.Left, draft.caret(10).alignment())
        assertEquals(
            "<p style=\"text-align: center;\">one</p><p style=\"text-align: center;\">two</p><p style=\"text-align: center;\">more</p><p>three</p>",
            draft.caret(7).type("\nmore").toHtml(),
        )
        assertEquals("<p>one</p><p>two</p><p>three</p>", draft.align(Align.Left).toHtml())
        assertTrue(draft.align(Align.Left).styles.isEmpty())
    }

    @Test
    fun `colour goes on the chosen words only and comes off again`() {
        val draft = Draft().type("a red word").select("red").colour("#a3305a")

        assertEquals("<p>a <span style=\"color: #a3305a;\">red</span> word</p>", draft.toHtml())
        assertEquals("#a3305a", draft.colourHere())
        assertEquals("<p>a red word</p>", draft.colour(null).toHtml())
        assertEquals(Draft().type("x"), Draft().type("x").colour("#fff"))
        assertNull(draft.caret(0).colourHere())
    }

    @Test
    fun `a divider or a picture goes in on its own line below the caret, with a line to carry on from`() {
        val draft = Draft().type("one\ntwo").caret(2).insert(LineStyle(Block.Divider))
        val empty = Draft().insert(LineStyle(Block.Picture, address = picture, alt = "A lamp"))
        val last = Draft().type("one").insert(LineStyle(Block.Divider))

        assertEquals("<p>one</p><hr><p>two</p>", draft.toHtml())
        assertEquals("<img src=\"$picture\" alt=\"A lamp\">", empty.toHtml())
        assertEquals("Picture: A lamp\n", empty.text)
        assertEquals("<p>one</p><hr><p>then</p>", last.type("then").toHtml())
    }

    @Test
    fun `a picture's description and size are changed where it stands, and it can be taken out`() {
        val draft = draftOf("<p>a</p><img src=\"$picture\" alt=\"\"><p>b</p>", rich = true)
        val [index, style] = draft.pictures().single()

        val described = draft.withPicture(index, style.copy(alt = "A lamp", width = 100, height = 50))

        assertEquals("<p>a</p><img src=\"$picture\" alt=\"A lamp\" width=\"100\" height=\"50\"><p>b</p>", described.toHtml())
        assertEquals("<p>a</p><p>b</p>", described.withoutLine(index).toHtml())
        assertEquals("", draftOf("<img src=\"$picture\" alt=\"\">", rich = true).withoutLine(0).toHtml())
    }

    @Test
    fun `a waiting picture becomes a real one once it is uploaded`() {
        val draft = draftOf("<img data-picture-waiting=\"\" alt=\"Far\"><p>b</p>", rich = true)
        val [index, style] = draft.pictures().single()

        assertEquals("<img src=\"$picture\" alt=\"Far\"><p>b</p>", draft.withPicture(index, style.copy(block = Block.Picture, address = picture)).toHtml())
    }

    @Test
    fun `colours are read in every form the site keeps`() {
        assertEquals(0xFFA3305A.toInt(), colourValue("#a3305a"))
        assertEquals(0xFF00AA00.toInt(), colourValue("#0a0"))
        assertEquals(0xFFA3305A.toInt(), colourValue("rgb(163, 48, 90)"))
        assertNull(colourValue("rgb(300, 0, 0)"))
        assertNull(colourValue("red"))
        assertEquals("#a3305a", hexOf(0xFFA3305A.toInt()))
    }

    @Test
    fun `notes and comments are read as before, with none of the chapter's extras`() {
        val draft = draftOf("<h2>Head</h2><p style=\"text-align: center;\">mid</p><hr><p>a<br>b</p>")

        assertTrue(draft.styles.isEmpty())
        assertEquals("<p>Head</p><p>mid</p><p>a</p><p>b</p>", draft.toHtml())
    }
}
