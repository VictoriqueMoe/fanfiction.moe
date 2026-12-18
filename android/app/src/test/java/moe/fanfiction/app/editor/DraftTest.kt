package moe.fanfiction.app.editor

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class DraftTest {
    private fun Draft.type(words: String): Draft = words.fold(this) { draft, letter ->
        draft.typed(draft.text.replaceRange(draft.from, draft.to, "$letter"), draft.from + 1, draft.from + 1)
    }

    private fun Draft.caret(at: Int): Draft = typed(text, at, at)

    private fun Draft.select(words: String): Draft {
        val start = text.indexOf(words)

        return typed(text, start, start + words.length)
    }

    private fun Draft.backspace(): Draft = typed(text.removeRange(from - 1, from), from - 1, from - 1)

    private fun again(html: String) = draftOf(html).toHtml()

    @Test
    fun `plain lines become paragraphs, with nothing left to slip in as code`() {
        assertEquals("<p>Lamps &amp; &lt;oil&gt;</p><p>Two</p>", Draft().type("Lamps & <oil>\nTwo\n").toHtml())
        assertEquals("", Draft().type(" \n ").toHtml())
    }

    @Test
    fun `a style switched on applies to what is typed next and stops when switched off`() {
        val draft = Draft().type("one ").toggle(MarkKind.Bold).type("two").toggle(MarkKind.Bold).type(" three")

        assertEquals("<p>one <strong>two</strong> three</p>", draft.toHtml())
    }

    @Test
    fun `typing inside styled words keeps the style, and switching it off there splits it`() {
        val inside = Draft().type("lamp").select("lamp").toggle(MarkKind.Bold).caret(2)

        assertEquals("<p><strong>laXmp</strong></p>", inside.type("X").toHtml())
        assertEquals("<p><strong>la</strong>X<strong>mp</strong></p>", inside.toggle(MarkKind.Bold).type("X").toHtml())
    }

    @Test
    fun `typing over a styled word keeps its style`() {
        val draft = Draft().type("a lamp").select("lamp").toggle(MarkKind.Bold).caret(0).select("lamp")

        assertEquals("<p>a <strong>light</strong></p>", draft.type("light").toHtml())
    }

    @Test
    fun `a word the keyboard corrects keeps the style it had, whatever is switched on now`() {
        val bold = Draft().toggle(MarkKind.Bold).type("teh").toggle(MarkKind.Bold)
        val plain = Draft().type("teh").toggle(MarkKind.Bold)

        assertEquals("<p><strong>the</strong> </p>", bold.typed("the ", 4, 4).toHtml())
        assertEquals("<p>the<strong> </strong></p>", plain.typed("the ", 4, 4).toHtml())
    }

    @Test
    fun `styles overlap without tangling their tags, and come back whole`() {
        val draft = Draft().type("one two three").select("one two").toggle(MarkKind.Bold).select("two three").toggle(MarkKind.Italic)
        val html = "<p><strong>one </strong><strong><em>two</em></strong><em> three</em></p>"

        assertEquals(html, draft.toHtml())
        assertTrue(draft.select("two").isOn(MarkKind.Bold))
        assertFalse(draft.select("three").isOn(MarkKind.Bold))
        assertTrue(draftOf(html).select("one two").isOn(MarkKind.Bold))
    }

    @Test
    fun `a style over several lines is seen as one, and one press takes it off`() {
        val draft = draftOf("<p><strong>one</strong></p><ul><li><p><strong>two</strong></p></li></ul>").select("one\n• two")

        assertTrue(draft.isOn(MarkKind.Bold))
        assertEquals("<p>one</p><ul><li><p>two</p></li></ul>", draft.toggle(MarkKind.Bold).toHtml())
    }

    @Test
    fun `carrying on from a styled last word keeps the style`() {
        assertEquals("<p><strong>lamps</strong></p>", draftOf("<p><strong>lamp</strong></p>").type("s").toHtml())
    }

    @Test
    fun `deleting around a style keeps it on the right letters`() {
        val draft = Draft().type("a lamp").select("lamp").toggle(MarkKind.Bold)

        assertEquals("<p><strong>lamp</strong></p>", draft.typed("lamp", 0, 0).toHtml())
        assertEquals("<p>a <strong>lam</strong></p>", draft.caret(6).backspace().toHtml())
    }

    @Test
    fun `lists carry on at Enter and end at an empty line`() {
        val bullets = Draft().type("- oil\nwicks\n\nafter")
        val numbers = Draft().type("first\nsecond").copy(from = 0).toggle(LineKind.Numbers)

        assertEquals("<ul><li><p>oil</p></li><li><p>wicks</p></li></ul><p>after</p>", bullets.toHtml())
        assertEquals("1. first\n2. second", numbers.text)
        assertEquals("<ol><li><p>first</p></li><li><p>second</p></li><li><p>third</p></li></ol>", numbers.caret(numbers.to).type("\nthird").toHtml())
        assertEquals("first\nsecond", numbers.copy(from = 0).toggle(LineKind.Numbers).text)
    }

    @Test
    fun `an empty last item is not saved as a stray bullet`() {
        assertEquals("<ul><li><p>oil</p></li></ul>", Draft().type("- oil\n").toHtml())
        assertEquals("<ol><li><p>oil</p></li></ol>", Draft().type("1. oil\n").toHtml())
        assertEquals("", Draft().toggle(LineKind.Bullets).toHtml())
    }

    @Test
    fun `Enter before an item's words adds an item above it`() {
        assertEquals("• \n• oil", Draft().type("- oil").caret(2).type("\n").text)
    }

    @Test
    fun `numbers stay in order when items come and go`() {
        val list = Draft().type("1. a\nb\nc")

        assertEquals("1. a\n2. new\n3. b\n4. c", list.caret(4).type("\nnew").text)
        assertEquals("1. b\n2. c", list.typed("2. b\n3. c", 0, 0).text)
        assertEquals("1. a\n2. b\nplain\n1. c", Draft().type("1. a\nb\n\nplain\n1. c").text)
        assertEquals("1. a\n2. b", Draft().type("1. a\n\nb").toggle(LineKind.Numbers).text)
    }

    @Test
    fun `backspace at the start of an item takes its marker off in one go`() {
        assertEquals("oil", Draft().type("- oil").caret(2).backspace().text)
        assertEquals("> oil", Draft().type("> - oil").caret(4).backspace().text)
    }

    @Test
    fun `a paragraph that only starts with a number keeps it`() {
        assertEquals("<p>Stopped at</p><p>12. The Lamp</p>", again("<p>Stopped at</p><p>12. The Lamp</p>"))
        assertEquals("<p>12. The Lamp</p><p>x</p>", Draft().type("12. The Lamp\nx").toHtml())
    }

    @Test
    fun `quotes hold lists, and lists swap kinds`() {
        val draft = Draft().type("oil").toggle(LineKind.Bullets).toggle(LineKind.Quote)

        assertEquals("> • oil", draft.text)
        assertEquals(7, draft.from)
        assertEquals("<blockquote><ul><li><p>oil</p></li></ul></blockquote>", draft.toHtml())
        assertEquals("> 1. oil", draft.toggle(LineKind.Numbers).text)
        assertEquals("• oil", draft.toggle(LineKind.Quote).text)
    }

    @Test
    fun `links cover the chosen words, or write out their address when none are`() {
        val chosen = Draft().type("see the lamp").select("lamp").link("fanfiction.moe/about")
        val bare = Draft().type("see ").link("https://example.com?a=1&b=2")

        assertEquals("<p>see the <a href=\"https://fanfiction.moe/about\">lamp</a></p>", chosen.toHtml())
        assertEquals("<p>see <a href=\"https://example.com?a=1&amp;b=2\">https://example.com?a=1&amp;b=2</a></p>", bare.toHtml())
        assertEquals("<p>see the lamp</p>", chosen.caret(9).link("").toHtml())
        assertEquals("<p>see the <a href=\"https://fanfiction.moe/about\">lamp</a> now</p>", chosen.caret(12).type(" now").toHtml())
    }

    @Test
    fun `a link with a bold word in it is still one link after saving`() {
        val saved = Draft().type("see this").link("").select("see this").link("https://a.example").select("this").toggle(MarkKind.Bold).toHtml()

        assertEquals("<p>see <strong>this</strong></p>", draftOf(saved).caret(2).link("").toHtml())
    }

    @Test
    fun `what the site saved comes back as it was`() {
        val saved = listOf(
            "<p>one <strong>two</strong> <em>three</em> <s>four</s></p><p>five</p>",
            "<blockquote><p>quoted</p><p>twice</p></blockquote><p>after</p>",
            "<blockquote><p>quoted</p><ul><li><p>oil</p></li></ul></blockquote>",
            "<ul><li><p>oil</p></li><li><p><strong>wicks</strong></p></li></ul>",
            "<ol><li><p>first</p></li><li><p>second</p></li></ol>",
            "<p>a</p><p></p><p>b</p>",
            "<p>see <a href=\"https://example.com?a=1&amp;b=2\">this</a></p>",
        )

        for (html in saved) {
            assertEquals(html, again(html))
            assertFalse(changesShape(html))
        }
    }

    @Test
    fun `older shapes of the same text are read too`() {
        assertEquals("<p>one</p><p>two</p>", again("<p>one<br>two</p>"))
        assertEquals("<ul><li><p>oil</p></li></ul>", again("<ul>\n  <li>oil</li>\n</ul>"))
        assertEquals("<p>loose words</p>", again("loose\n words"))
        assertFalse(changesShape("<ul>\n  <li>oil</li>\n</ul><p></p>"))
        assertFalse(changesShape(""))
    }

    @Test
    fun `people are told when the app cannot keep a note's shape`() {
        assertTrue(changesShape("<ul><li><p>oil</p><ul><li><p>lamp oil</p></li></ul></li></ul>"))
        assertTrue(changesShape("<p>one<br>two</p>"))
    }
}
