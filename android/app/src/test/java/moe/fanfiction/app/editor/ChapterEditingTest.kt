package moe.fanfiction.app.editor

import android.net.Uri
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import io.mockk.mockk
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.R
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ChapterEditingTest {
    private val lamp = "/uploads/story-images/a_1.webp"
    private val moon = "/uploads/story-images/b_2.webp"
    private val gif = Picture("content://lamp", "lamp.gif", 2_000, "image/gif")

    private fun chapter(html: String, mode: String = RICH, upload: suspend (Picture) -> Result<String> = { Result.success(moon) }) =
        ChapterText(html, mode, { 0 }, { gif }, upload)

    private fun Draft.type(words: String): Draft = words.fold(this) { draft, letter ->
        draft.typed(draft.text.replaceRange(draft.from, draft.to, "$letter"), draft.from + 1, draft.from + 1)
    }

    private fun Draft.caret(at: Int): Draft = typed(text, at, at)

    private fun Draft.backspace(): Draft = typed(text.removeRange(from - 1, from), from - 1, from - 1)

    @Test
    fun `taking the first of two pictures out leaves the second a picture`() {
        val draft = draftOf("<img src=\"$lamp\" alt=\"\"><img src=\"$moon\" alt=\"\"><p>after</p>", rich = true)

        assertEquals("<img src=\"$moon\" alt=\"\"><p>after</p>", draft.withoutLine(0).toHtml())
    }

    @Test
    fun `deleting an empty line above a heading keeps the heading`() {
        val draft = draftOf("<p>a</p><p></p><h2>Heading</h2>", rich = true)

        assertEquals("<p>a</p><h2>Heading</h2>", draft.caret(draft.text.indexOf("Heading")).backspace().toHtml())
    }

    @Test
    fun `words typed after a picture go on a line of their own, and Backspace below a picture does not pull words onto it`() {
        val draft = draftOf("<img src=\"$lamp\" alt=\"A lamp\"><p>She lit it.</p>", rich = true)
        val label = "Picture: A lamp"

        assertEquals("<img src=\"$lamp\" alt=\"A lamp\"><p>x</p><p>She lit it.</p>", draft.caret(label.length).type("x").toHtml())
        assertEquals("<img src=\"$lamp\" alt=\"A lamp\"><p>She lit it.</p>", draft.caret(label.length + 1).backspace().toHtml())
    }

    @Test
    fun `words typed over a chosen picture replace it, with or without the words after it`() {
        val draft = draftOf("<p>a</p><img src=\"$lamp\" alt=\"A lamp\"><p>bcd</p>", rich = true)
        val start = draft.text.indexOf("Picture")
        val lineEnd = draft.text.indexOf("\nbcd")

        assertEquals("<p>a</p><p>xcd</p>", draft.typed(draft.text.replaceRange(start, lineEnd + 2, "x"), start + 1, start + 1).toHtml())
        assertEquals("<p>a</p><p>x</p><p>bcd</p>", draft.typed(draft.text.replaceRange(start, lineEnd, "x"), start + 1, start + 1).toHtml())
    }

    @Test
    fun `words typed in front of a divider stay, a damaged label is put back, and an emptied picture line is a plain line again`() {
        val draft = draftOf("<p>one</p><hr><p>two</p>", rich = true)
        val at = draft.text.indexOf(DIVIDER)

        assertEquals("<p>one</p><p>x</p><hr><p>two</p>", draft.caret(at).type("x").toHtml())
        assertEquals("<p>one</p><hr><p>two</p>", draft.caret(at + 2).backspace().toHtml())

        val emptied = draft.typed(draft.text.removeRange(at, at + DIVIDER.length), at, at)
        assertEquals("<p>one</p><p></p><p>two</p>", emptied.toHtml())
    }

    @Test
    fun `a word typed in front of a divider stays together on its own line above it`() {
        val draft = draftOf("<p>one</p><hr><p>two</p>", rich = true)
        val typed = draft.caret(draft.text.indexOf(DIVIDER)).type("new")

        assertEquals("<p>one</p><p>new</p><hr><p>two</p>", typed.toHtml())
    }

    @Test
    fun `Backspace at the start of a picture after a line of words, and Enter inside its label, change nothing`() {
        val draft = draftOf("<p>words</p><img src=\"$lamp\" alt=\"A lamp\"><p>after</p>", rich = true)
        val label = draft.text.indexOf("Picture")

        assertEquals(draft.toHtml(), draft.caret(label).backspace().toHtml())
        assertEquals(draft.toHtml(), draft.caret(label + 3).type("\n").toHtml())
        assertEquals(draft.toHtml(), draft.caret(label + 3).type("x").toHtml())
    }

    @Test
    fun `several lines pasted in front of a picture go above it and the picture stays a picture`() {
        val draft = draftOf("<img src=\"$lamp\" alt=\"\"><p>after</p>", rich = true)
        val pasted = draft.typed("one\ntwo" + draft.text, 7, 7)

        assertEquals("<p>one</p><p>two</p><img src=\"$lamp\" alt=\"\"><p>after</p>", pasted.toHtml())
    }

    @Test
    fun `a picture inside a quote stays where it is while words are typed elsewhere`() {
        val html = "<blockquote><p>said</p><img src=\"$lamp\" alt=\"\"></blockquote><p>after</p>"
        val draft = draftOf(html, rich = true)

        assertEquals("<blockquote><p>said</p><img src=\"$lamp\" alt=\"\"></blockquote><p>after!</p>", draft.caret(draft.text.length).type("!").toHtml())
    }

    @Test
    fun `a quoted paragraph that starts like a list item, or whose number and words are styled apart, stays a paragraph`() {
        for (html in listOf("<blockquote><p>1. said</p></blockquote>", "<p><strong>1.</strong> The Lamp</p>")) {
            assertEquals(html, draftOf(html, rich = true).toHtml())
        }
    }

    @Test
    fun `the second of two identical waiting pictures is the one replaced when it was the one chosen`() = runTest {
        val text = chapter("<img data-picture-waiting=\"\" alt=\"\"><p>between</p><img data-picture-waiting=\"\" alt=\"\">")

        text.replacing = text.waiting.last()
        text.addPicture(mockk<Uri>())

        assertEquals("<img data-picture-waiting=\"\" alt=\"\"><p>between</p><img src=\"$moon\" alt=\"\">", text.html)
    }

    @Test
    fun `waiting pictures are found in markdown without converting the chapter`() {
        val markdown = "words\n\n<img data-picture-waiting=\"https://elsewhere.example/a.png\" alt=\"Tom &amp; Ann\">\n\nmore"

        assertEquals(listOf(LineStyle(Block.Waiting, address = "https://elsewhere.example/a.png", alt = "Tom & Ann")), waitingIn(markdown))
        assertTrue(waitingIn("no pictures here").isEmpty())
    }

    @Test
    fun `a divider put inside a numbered list ends the list and starts a new one below`() {
        val draft = draftOf("<ol><li><p>oil</p></li><li><p>wick</p></li><li><p>match</p></li></ol>", rich = true)

        assertEquals(
            "<ol><li><p>oil</p></li></ol><hr><ol><li><p>wick</p></li><li><p>match</p></li></ol>",
            draft.caret(3).insert(LineStyle(Block.Divider)).toHtml(),
        )
    }

    @Test
    fun `a paragraph that only looks like a list item stays a paragraph, bold or not`() {
        for (html in listOf("<p><strong>1. The Lamp</strong></p>", "<p><em>&gt; said</em> he</p>", "<p>1. plain</p>")) {
            assertEquals(html, draftOf(html, rich = true).toHtml())
            assertFalse(changesShape(html, rich = true))
        }
    }

    @Test
    fun `a picture description with a line break is read as one line, so later styles stay on their lines`() {
        val draft = draftOf("<img src=\"$lamp\" alt=\"A\nlamp\"><h2>Next</h2>", rich = true)

        assertEquals("<img src=\"$lamp\" alt=\"A lamp\"><h2>Next</h2>", draft.toHtml())
    }

    @Test
    fun `the words of table cells and other blocks the editor has no place for stay apart`() {
        val draft = draftOf("<table><tr><td>one</td><td>two</td></tr></table><section>three</section>", rich = true)

        assertEquals("<p>one</p><p>two</p><p>three</p>", draft.toHtml())
    }

    @Test
    fun `a chapter opened in markdown and not touched is saved exactly as it was`() {
        val html = "<ul><li><p>oil</p><ul><li><p>wick</p></li></ul></li></ul><pre><code>x = 1\ny = 2</code></pre>"
        val text = chapter(html, MARKDOWN)

        assertTrue(text.losesShape)
        assertEquals(html, text.html)

        text.markdown.setTextAndPlaceCursorAtEnd("changed")
        assertEquals("<p>changed</p>", text.html)
    }

    @Test
    fun `switching to markdown and straight back keeps the chapter exactly`() {
        val html = "<p style=\"text-align: center;\">Middle</p><ul><li><p>oil</p><ul><li><p>wick</p></li></ul></li></ul>"
        val text = chapter(html)

        text.switchTo(MARKDOWN)
        text.switchTo(RICH)

        assertEquals(html, text.html)
    }

    @Test
    fun `an uploaded picture replaces the waiting one it was chosen for, wherever that now is`() = runTest {
        val text = chapter("<img data-picture-waiting=\"\" alt=\"First\"><img data-picture-waiting=\"\" alt=\"Second\">")
        text.replacing = text.waiting.last()
        text.write { withoutLine(0) }
        text.addPicture(mockk<Uri>())

        assertEquals("<img src=\"$moon\" alt=\"Second\">", text.html)
        assertNull(text.replacing)
    }

    @Test
    fun `a picture uploaded for one that was left out meanwhile is added as a new picture`() = runTest {
        val text = chapter("<p>words</p><img data-picture-waiting=\"\" alt=\"Gone\">")

        text.replacing = text.waiting.single()
        text.leaveOut(text.waiting.single())
        text.addPicture(mockk<Uri>())

        assertTrue(text.html.contains("<img src=\"$moon\" alt=\"\">"))
        assertFalse(text.html.contains("Gone"))
    }

    @Test
    fun `a failed upload says why and lets the next one start, and a picture goes into markdown as markdown`() = runTest {
        var answer: Result<String> = Result.failure(ApiError.Offline())
        val text = chapter("<p>words</p>", MARKDOWN) { answer }

        text.addPicture(mockk<Uri>())
        assertEquals(words(R.string.problem_offline), text.problem)
        assertFalse(text.uploading)

        answer = Result.success(moon)
        text.addPicture(mockk<Uri>())

        assertNull(text.problem)
        assertEquals("words\n\n![]($moon)", text.markdown.text.toString())
    }

    @Test
    fun `markdown marks wrap the chosen words and come off again, and a link waits for its address`() {
        val bold = wrapInline(TextEdit("a lamp here", 2, 6), "**", "bold words")

        assertEquals(TextEdit("a **lamp** here", 4, 8), bold)
        assertEquals(TextEdit("a lamp here", 2, 6), wrapInline(bold, "**", "bold words"))
        assertEquals(TextEdit("**bold words**", 2, 12), wrapInline(TextEdit("", 0, 0), "**", "bold words"))
        assertEquals(TextEdit("see [here](https://)", 11, 19), wrapLink(TextEdit("see here", 4, 8), "link text"))
    }

    @Test
    fun `markdown line marks go on every chosen line, replace a heading mark, count numbers and come off again`() {
        val lines = TextEdit("one\ntwo\nthree", 1, 6)
        val numbered = prefixLines(lines) { index -> "${index + 1}. " }

        assertEquals("1. one\n2. two\nthree", numbered.text)
        assertEquals("one\ntwo\nthree", prefixLines(numbered) { index -> "${index + 1}. " }.text)
        assertEquals("### Title", prefixLines(TextEdit("## Title", 0, 0), headingMarks) { "### " }.text)
        assertEquals("Title", prefixLines(TextEdit("## Title", 3, 3), headingMarks) { "## " }.text)
    }

    @Test
    fun `markdown blocks are set apart by blank lines, whole paragraphs are centred and each line is coloured on its own`() {
        assertEquals(TextEdit("one\n\n---\n\ntwo", 8, 8), insertBlock(TextEdit("one\ntwo", 3, 4), "---"))
        assertEquals(TextEdit("---", 3, 3), insertBlock(TextEdit("", 0, 0), "---"))

        val centred = replaceParagraphs(TextEdit("first\n\nsecond **bold**\n\nthird", 9, 9)) { alignedMarkdown(it, Align.Centre) }
        assertEquals("first\n\n<p style=\"text-align: center;\">second <strong>bold</strong></p>\n\nthird", centred.text)

        assertEquals(
            "<span style=\"color: #a3305a\">one</span>\n<span style=\"color: #a3305a\">two <em>too</em></span>",
            colouredMarkdown("one\ntwo *too*", "#a3305a"),
        )
        assertEquals("- item", colouredMarkdown("- item", "#a3305a"))
    }

    @Test
    fun `lines that only look like markdown, and picture descriptions with brackets, survive the trip through markdown`() {
        for (html in listOf("<p>-</p>", "<p>+</p>", "<p>1.</p>", "<p>#</p>", "<p>---</p>", "<img src=\"$lamp\" alt=\"A [red] lamp\">", "<p>a&nbsp;b</p>", "<p>one</p><p>&nbsp;</p><p>two</p>")) {
            assertEquals(html, chapterHtml(chapterMarkdown(html)))
        }

        assertEquals("<p>&nbsp;<strong>bold</strong></p>", chapterHtml(chapterMarkdown("<p><strong>&nbsp;bold</strong></p>")))
    }

    @Test
    fun `a whole pasted document is imported without its title, styles or scripts`() {
        val page = "<html><head><title>My Story</title><style>p{color:red}</style></head><body><h2>One</h2><p>Words</p><script>x()</script></body></html>"

        assertEquals("## One\n\nWords", importedMarkdown(page))
    }

    @Test
    fun `the link to a waiting picture's original names the real host, or is not offered`() {
        assertEquals("elsewhere.example", hostOf("https://elsewhere.example/a.png"))
        assertEquals("evil.example", hostOf("https://site.example@evil.example/a.png"))
        assertNull(hostOf("javascript:alert(1)"))
        assertNull(hostOf(""))
    }
}
