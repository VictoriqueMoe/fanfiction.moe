package moe.fanfiction.app.world

import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.RelationshipDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.richText
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class WorldWordsTest {
    private val wren = UserDto(id = "1", username = "wren")

    private fun text(words: List<Word>) = words.joinToString("") { it.text }

    @Test
    fun `a character says where it comes from and who may write it`() {
        assertEquals("A character from the source.", text(originWords(CharacterProfileDto())))
        assertEquals("A fan-made character, shared by everyone who writes them.", text(originWords(CharacterProfileDto(fanMade = true, isOriginal = true, isOpen = true))))
        assertEquals("An original character.", text(originWords(CharacterProfileDto(isOriginal = true, isOpen = true))))
        assertEquals(
            listOf(Word("An original character by "), Word("wren", "/users/wren"), Word("."), Word(" Only their creator writes them.")),
            originWords(CharacterProfileDto(isOriginal = true, owner = wren)),
        )
    }

    @Test
    fun `a relationship is never read the wrong way round`() {
        val sister = RelationshipDto("b", "Beatrice", "sister of", "to")
        val teacher = RelationshipDto("v", "Virgilia", "teacher of", "from")

        assertEquals(listOf(Word("sister of "), Word("Beatrice", "/characters/b")), relationshipWords(sister, "Maria"))
        assertEquals(listOf(Word("Virgilia", "/characters/v"), Word(" is teacher of Maria")), relationshipWords(teacher, "Maria"))
    }

    @Test
    fun `counts on series and universes say what is hidden`() {
        assertEquals("3 parts, still growing", partsLine(SeriesDto("s", storyCount = 3)))
        assertEquals("1 part and 2 hidden due to filters, complete", partsLine(SeriesDto("s", storyCount = 1, hiddenCount = 2, isComplete = true)))
        assertEquals(
            "by wren. 4 stories and 1 hidden due to filters, 1 character",
            universeLine(UniverseRowDto(owner = wren, storyCount = 4, hiddenCount = 1, characterCount = 1), withOwner = true),
        )
        assertEquals("0 stories, 2 characters", universeLine(UniverseRowDto(characterCount = 2), withOwner = false))
    }

    @Test
    fun `a universe says whose it is and whether others may write there`() {
        assertEquals("A world by wren.", text(worldWords(FandomDto("u", owner = wren, isOpen = true))))
        assertEquals("A world on this site. Only its owner writes here.", text(worldWords(FandomDto("u"))))
        assertEquals("/universes/u/stories", fandomPath(FandomDto("u", kind = "universe")))
        assertEquals("/categories/f", fandomPath(FandomDto("f", kind = "media")))
    }

    @Test
    fun `a cover caption links addresses and falls back to the name`() {
        assertEquals(listOf(Word("The Paper Archipelago")), captionWords("", "The Paper Archipelago"))
        assertEquals(
            listOf(Word("Art by "), Word("@mika"), Word(", "), Word("https://example.com/mika", "https://example.com/mika")),
            captionWords("Art by @mika, https://example.com/mika", "x"),
        )
    }

    @Test
    fun `an announcement says who wrote it and when it changed`() {
        val posted = AnnouncementDto(author = wren, createdAt = "2026-12-01T10:00:00Z", updatedAt = "2026-12-01T10:00:00Z")

        assertEquals("wren, 1 Dec 2026", announcedLine(posted))
        assertEquals("A former member of staff, 1 Dec 2026, edited 3 Dec 2026", announcedLine(posted.copy(author = null, updatedAt = "2026-12-03T09:00:00Z")))
    }

    @Test
    fun `only a newer announcement replaces the one last seen`() {
        assertTrue(isLater("2026-12-02T10:00:00Z", "2026-12-01T10:00:00.5Z"))
        assertFalse(isLater("2026-12-01T10:00:00Z", "2026-12-01T10:00:00.5Z"))
        assertFalse(isLater("2026-12-01T10:00:00Z", "2026-12-01T10:00:00Z"))
        assertTrue(isLater("2026-12-01T10:00:00Z", ""))
    }

    @Test
    fun `announcements written in Markdown come out as the app's own text`() {
        val blocks = richText(markdownHtml("# Winter\n\nDowntime on **Friday**, see https://status.example.\n\n- one\n- ~~two~~\n"), "https://fanfiction.moe")

        assertTrue(blocks[0] is Block.Heading)
        assertEquals("Downtime on Friday, see https://status.example.", (blocks[1] as Block.Paragraph).text.text)
        assertEquals(1, (blocks[1] as Block.Paragraph).text.getLinkAnnotations(0, 50).size)
        assertEquals(2, (blocks[2] as Block.BulletList).items.size)
    }
}
