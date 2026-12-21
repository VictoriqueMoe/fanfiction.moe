package moe.fanfiction.app.editor

import moe.fanfiction.app.R
import moe.fanfiction.app.ui.pluralWords
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class StoryMarkdownTest {
    private val picture = "/uploads/story-images/a_1.webp"

    @Test
    fun `a chapter is written as markdown where markdown can say it`() {
        val html = "<h2>One</h2><p>Plain <strong>bold</strong> and <em>slanted</em> and <s>struck</s> and <a href=\"https://a.example\">a link</a></p><h3>Sub</h3>" +
            "<hr><blockquote><p>said</p><p>again</p></blockquote><ul><li><p>oil</p></li><li><p>wick</p></li></ul><ol><li><p>first</p></li><li><p>second</p></li></ol>" +
            "<img src=\"$picture\" alt=\"A lamp\">"

        assertEquals(
            "## One\n\nPlain **bold** and *slanted* and ~~struck~~ and [a link](https://a.example)\n\n### Sub\n\n---\n\n> said\n>\n> again\n\n- oil\n- wick\n\n1. first\n2. second\n\n![A lamp]($picture)",
            chapterMarkdown(html),
        )
    }

    @Test
    fun `switching to markdown and back gives the same chapter`() {
        val chapters = listOf(
            "<h2>One</h2><p>Plain <strong>bold</strong> and <em>slanted</em> and <s>struck</s> and <a href=\"https://a.example\">a link</a></p><h3>Sub</h3>",
            "<p>one</p><hr><p>two</p>",
            "<blockquote><p>said</p><p>again</p></blockquote><ul><li><p>oil</p></li><li><p>wick</p></li></ul><ol><li><p>first</p></li><li><p>second</p></li></ol>",
            "<p>before</p><img src=\"$picture\" alt=\"A lamp\"><p>after</p>",
            "<p>before</p><img src=\"$picture\" alt=\"A lamp\" width=\"120\" height=\"60\"><p>after</p>",
            "<p>x</p><img data-picture-waiting=\"https://elsewhere.example/a.png\" alt=\"Far away\"><p>y</p>",
            "<p style=\"text-align: center;\">Middle</p><h2 style=\"text-align: right;\">Edge</h2>",
            "<p>a <span style=\"color: rgb(163, 48, 90);\">red</span> word</p>",
            "<p>one</p><p></p><p></p><p>two</p>",
            "<p>line one<br>line two</p>",
            "<p><strong><em>both</em></strong> and <strong>bold</strong><em>slanted</em></p>",
            "<p>1. not a list</p><p># not a heading</p><p>a * star, a _ line, a [bracket] and &lt;tag&gt; &amp; more</p>",
            "<blockquote><p style=\"text-align: center;\">Centred quote</p></blockquote><ul><li><p style=\"text-align: right;\">Right item</p></li></ul>",
            "<p>some <code>code</code> and <u>under</u></p>",
        )

        for (html in chapters) {
            assertEquals(html, chapterHtml(chapterMarkdown(html)))
        }
    }

    @Test
    fun `what markdown cannot say is kept as the site's own HTML inside it`() {
        assertEquals("<p style=\"text-align: center;\">Middle</p>", chapterMarkdown("<p style=\"text-align: center;\">Middle</p>"))
        assertEquals("<img data-picture-waiting=\"\" alt=\"Inside\">\n\nText", chapterMarkdown("<img src=\"images/in-the-file.jpg\" alt=\"Inside\"><p>Text</p>"))
        assertEquals("<p>a <span style=\"color: #a3305a;\">red</span> word</p>", chapterMarkdown("<p>a <span style=\"color: #a3305a;\">red</span> word</p>"))
    }

    @Test
    fun `markdown typed by hand becomes the chapter's HTML, and a picture from elsewhere waits to be uploaded`() {
        assertEquals("<h2>Title</h2><p>Some <strong>bold</strong> words</p>", chapterHtml("## Title\n\nSome **bold** words"))
        assertEquals(
            "<img data-picture-waiting=\"https://example.com/x.png\" alt=\"x\"><img src=\"/uploads/story-images/y_2.webp\" alt=\"y\">",
            chapterHtml("![x](https://example.com/x.png)\n\n![y](/uploads/story-images/y_2.webp)"),
        )
        assertEquals("<p>a bare https://a.example stays words</p>", chapterHtml("a bare https://a.example stays words"))
    }

    @Test
    fun `pasted HTML says which tags it loses and how many pictures need uploading`() {
        val check = checkImport("<table><tr><td>cell</td></tr></table><h1>Top</h1><p>fine</p><img src=\"https://elsewhere.example/a.png\"><img src=\"$picture\">")

        assertEquals(listOf("table", "tbody", "tr", "td"), check.unsupported)
        assertEquals(1, check.outsidePictures)
        assertTrue(checkImport("<p>fine <strong>bold</strong></p>").unsupported.isEmpty())
        assertEquals("## Top\n\nfine", chapterMarkdown("<h1>Top</h1><p>fine</p>"))
        assertEquals(pluralWords(R.plurals.editor_outside_pictures, 1), outsideWords(1))
        assertEquals(pluralWords(R.plurals.editor_outside_pictures, 3), outsideWords(3))
    }
}
