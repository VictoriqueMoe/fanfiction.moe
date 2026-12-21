package moe.fanfiction.app.world

import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.RelationshipDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.hidden
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class WorldWordsTest {
    private val wren = UserDto(id = "1", username = "wren")

    @Test
    fun `a character says where it comes from and who may write it`() {
        assertEquals(listOf(Word(words(R.string.world_origin_source))), originWords(CharacterProfileDto()))
        assertEquals(listOf(Word(words(R.string.world_origin_fan_made))), originWords(CharacterProfileDto(fanMade = true, isOriginal = true, isOpen = true)))
        assertEquals(listOf(Word(words(R.string.world_origin_original))), originWords(CharacterProfileDto(isOriginal = true, isOpen = true)))
        assertEquals(
            listOf(
                Word(words(R.string.world_origin_original_by)),
                Word("wren", "/users/wren"),
                Word(words(R.string.world_sentence_end)),
                Word(words(R.string.world_origin_closed)),
            ),
            originWords(CharacterProfileDto(isOriginal = true, owner = wren)),
        )
    }

    @Test
    fun `a relationship is never read the wrong way round`() {
        val sister = RelationshipDto("b", "Beatrice", "sister of", "to")
        val teacher = RelationshipDto("v", "Virgilia", "teacher of", "from")

        assertEquals(listOf(Word("sister of "), Word("Beatrice", "/characters/b")), relationshipWords(sister, "Maria"))
        assertEquals(
            listOf(Word("Virgilia", "/characters/v"), Word(words(R.string.world_relationship_from, "teacher of", "Maria"))),
            relationshipWords(teacher, "Maria"),
        )
    }

    @Test
    fun `counts on series and universes say what is hidden`() {
        assertEquals(words(R.string.world_parts_growing, pluralWords(R.plurals.world_parts, 3)), partsLine(SeriesDto("s", storyCount = 3)))
        assertEquals("3 parts, still growing", english(partsLine(SeriesDto("s", storyCount = 3))))
        assertEquals("1 part and 2 hidden due to filters, complete", english(partsLine(SeriesDto("s", storyCount = 1, hiddenCount = 2, isComplete = true))))
        assertEquals("0 stories, 2 characters", english(universeLine(UniverseRowDto(characterCount = 2), withOwner = false)))
        assertEquals(
            words(R.string.world_parts_complete, words(R.string.shown_and_hidden, pluralWords(R.plurals.world_parts, 1), hidden(2))),
            partsLine(SeriesDto("s", storyCount = 1, hiddenCount = 2, isComplete = true)),
        )
        assertEquals(
            words(
                R.string.world_universe_by,
                writerName(wren),
                Joined(listOf(words(R.string.shown_and_hidden, pluralWords(R.plurals.stories, 4), hidden(1)), pluralWords(R.plurals.characters, 1)), ", "),
            ),
            universeLine(UniverseRowDto(owner = wren, storyCount = 4, hiddenCount = 1, characterCount = 1), withOwner = true),
        )
        assertEquals(
            Joined(listOf(pluralWords(R.plurals.stories, 0), pluralWords(R.plurals.characters, 2)), ", "),
            universeLine(UniverseRowDto(characterCount = 2), withOwner = false),
        )
    }

    @Test
    fun `a universe says whose it is and whether others may write there`() {
        assertEquals(
            listOf(Word(words(R.string.world_a_world_by)), Word("wren", "/users/wren"), Word(words(R.string.world_sentence_end))),
            worldWords(FandomDto("u", owner = wren, isOpen = true)),
        )
        assertEquals(listOf(Word(words(R.string.world_on_this_site)), Word(words(R.string.world_closed))), worldWords(FandomDto("u")))
        assertEquals("A world by wren.", worldWords(FandomDto("u", owner = wren, isOpen = true)).joinToString("") { english(it.text) })
        assertEquals("A world on this site. Only its owner writes here.", worldWords(FandomDto("u")).joinToString("") { english(it.text) })
        assertEquals("A character from the source.", originWords(CharacterProfileDto()).joinToString("") { english(it.text) })
        assertEquals(
            "An original character by wren. Only their creator writes them.",
            originWords(CharacterProfileDto(isOriginal = true, owner = wren)).joinToString("") { english(it.text) },
        )
        assertEquals(
            "Virgilia is teacher of Maria",
            relationshipWords(RelationshipDto("v", "Virgilia", "teacher of", "from"), "Maria").joinToString("") { english(it.text) },
        )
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

        assertEquals(words(R.string.world_announced, writerName(wren), "1 Dec 2026"), announcedLine(posted))
        assertEquals("wren, 1 Dec 2026", english(announcedLine(posted)))
        assertEquals(
            "A former member of staff, 1 Dec 2026, edited 3 Dec 2026",
            english(announcedLine(posted.copy(author = null, updatedAt = "2026-12-03T09:00:00Z"))),
        )
        assertEquals(
            words(R.string.world_announced_edited, words(R.string.world_former_staff), "1 Dec 2026", "3 Dec 2026"),
            announcedLine(posted.copy(author = null, updatedAt = "2026-12-03T09:00:00Z")),
        )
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

    @Test
    fun `a table becomes one block a row, each later cell named by its column`() {
        val blocks = richText(markdownHtml("| What | How long |\n| --- | --- |\n| Server logs | 30 days |\n| Trusted devices | 30 days |\n"), "https://fanfiction.moe")

        assertEquals(listOf("Server logs\nHow long: 30 days", "Trusted devices\nHow long: 30 days"), blocks.map { (it as Block.Paragraph).text.text })
        assertEquals("<p>No table here</p>", tablesAsRows("<p>No table here</p>"))
    }
}
