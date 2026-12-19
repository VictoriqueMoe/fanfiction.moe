package moe.fanfiction.app.story

import java.time.Instant
import java.time.ZoneOffset
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.net.dto.CharacterDto
import moe.fanfiction.app.net.dto.PairingDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.SeriesPartDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class StoryWordsTest {
    private val now = Instant.parse("2026-12-16T12:00:00Z")

    private fun ago(iso: String) = timeAgo(iso, now, ZoneOffset.UTC)

    @Test
    fun `reading carries on where the site says it should`() {
        assertEquals(3, chapterToRead(chapterNumber = 3, readThrough = 2, chapterCount = 4))
        assertEquals(4, chapterToRead(chapterNumber = 2, readThrough = 3, chapterCount = 4))
        assertEquals(4, chapterToRead(chapterNumber = 9, readThrough = 1, chapterCount = 4))
        assertEquals(1, chapterToRead(chapterNumber = 0, readThrough = 0, chapterCount = 4))
    }

    @Test
    fun `length says whether more is coming`() {
        assertEquals("3,120 words, one-shot", lengthLine(3_120, 1, "complete", oneshot = true))
        assertEquals("91,400 words, finished in 30", lengthLine(91_400, 30, "complete", oneshot = false))
        assertEquals("900 words, 1 chapter so far", lengthLine(900, 1, "in_progress", oneshot = false))
        assertEquals("48,210 words, 12 chapters so far", lengthLine(48_210, 12, "in_progress", oneshot = false))
    }

    @Test
    fun `times read like the site's`() {
        assertEquals("a minute ago", ago("2026-12-16T12:00:30Z"))
        assertEquals("5 minutes ago", ago("2026-12-16T11:55:00Z"))
        assertEquals("an hour ago", ago("2026-12-16T11:00:00Z"))
        assertEquals("3 hours ago", ago("2026-12-16T09:00:00.123456Z"))
        assertEquals("yesterday", ago("2026-12-15T11:00:00Z"))
        assertEquals("4 days ago", ago("2026-12-12T12:00:00Z"))
        assertEquals("2 Nov 2026", ago("2026-11-02T12:00:00Z"))
        assertEquals("", ago(""))
    }

    @Test
    fun `time left is rounded up and ends with the chapter`() {
        assertEquals("about 4 minutes left in this chapter", minutesLeft(1_000, 0f))
        assertEquals("about a minute left in this chapter", minutesLeft(1_000, 0.9f))
        assertEquals("the end of this chapter", minutesLeft(1_000, 1f))
    }

    @Test
    fun `a chapter is named by its number and title in the reader's heading`() {
        assertEquals("3. What Ilse Saw", chapterLabel(3, "What Ilse Saw"))
        assertEquals("Chapter 3", chapterLabel(3, ""))
        assertEquals("Page 3 of 14 in this chapter", pageLabel(3, 14))
    }

    @Test
    fun `the wavy line shows how far through the whole story the reader is`() {
        assertEquals(0.25f, storyProgress(chapter = 3, chapters = 10, fractionRead = 0.5f))
        assertEquals(1f, storyProgress(chapter = 10, chapters = 10, fractionRead = 1f))
        assertEquals(0.83f, storyProgress(chapter = 6, chapters = 4, fractionRead = 0f))
    }

    @Test
    fun `characters in a pairing are not listed twice`() {
        val cast = listOf(CharacterDto("a", "Wren"), CharacterDto("b", "Ilse"), CharacterDto("c", "Tobin"), CharacterDto("d", "Maren"))
        val pairings = listOf(
            PairingDto("romantic", characterIds = listOf("a", "b")),
            PairingDto("platonic", side = true, characterIds = listOf("c", "a")),
            PairingDto("romantic", characterIds = listOf("a", "gone")),
        )

        val facts = storyFacts(StoryDetailDto("s", "S", characters = cast, pairings = pairings), language = "").associate { (val label, val words) ->
            label to words.joinToString("") { it.text }
        }

        assertEquals(listOf("Maren", "Wren × Ilse", "Tobin & Wren"), listOf("Characters", "Ships", "Side").map(facts::get))
        assertEquals(null, facts["Platonic"])
    }

    @Test
    fun `facts lead where the site's do`() {
        val story = StoryDetailDto(
            id = "s",
            title = "S",
            characters = listOf(CharacterDto("a", "Wren", isOriginal = true)),
            genres = listOf("Hurt/Comfort"),
            tags = listOf("slow burn"),
            series = listOf(SeriesPartDto("n", "The Harbour Nights", position = 1, partCount = 3)),
            wordCount = 900,
            chapterCount = 1,
            publishedAt = "2026-11-02T12:00:00Z",
            updatedAt = "2026-12-02T12:00:00Z",
            viewCount = 1,
            kudosCount = 1204,
            allowKudos = true,
        )
        val facts = storyFacts(story, "English", ZoneOffset.UTC).associate { (val label, val words) -> label to words }

        assertEquals(listOf(Word("Part 1 of 3 in "), Word("The Harbour Nights", "/series/n")), facts["Series"])
        assertEquals(listOf(Word("Wren (OC)", "/characters/a")), facts["Characters"])
        assertEquals(listOf(Word("Hurt/Comfort", "/search?genre=Hurt%2FComfort")), facts["Genres"])
        assertEquals(listOf(Word("slow burn", "/search?tag=slow+burn")), facts["Tags"])
        assertEquals("900 words, 1 chapter so far, in English", facts["Size"]?.single()?.text)
        assertEquals("posted 2 Nov 2026, updated 2 Dec 2026", facts["Dates"]?.single()?.text)
        assertEquals("read once, 1,204 kudos, 0 bookmarks", facts["Readers"]?.single()?.text)
        assertEquals("read once, 0 bookmarks", storyFacts(story.copy(allowKudos = false), "").first { it.label == "Readers" }.words.single().text)
    }

    @Test
    fun `the story page opens on the right chapter`() {
        val story = StoryDetailDto("s", "S", chapterCount = 4)

        assertEquals(Place(started = false, finished = false, next = 1, readThrough = 0), placeIn(story))
        assertEquals(Place(started = true, finished = false, next = 3, readThrough = 2), placeIn(story.copy(readingProgress = 2, readThrough = 2)))
        assertEquals(Place(started = true, finished = true, next = 1, readThrough = 4), placeIn(story.copy(readingProgress = 4, readThrough = 4)))
    }

    @Test
    fun `only guests are asked whether they are adults, and only once`() {
        val member = Account.Member(UserDto(id = "1"))

        assertTrue(asksForAdult("explicit", Account.Guest, answered = false))
        assertTrue(asksForAdult("mature", Account.Guest, answered = false))
        assertFalse(asksForAdult("not_rated", Account.Guest, answered = false))
        assertFalse(asksForAdult("explicit", Account.Guest, answered = true))
        assertFalse(asksForAdult("explicit", member, answered = false))
    }

    @Test
    fun `a writer without a display name goes by their username`() {
        assertEquals("inkwell_sample", writerName(UserDto(username = "inkwell_sample")))
        assertEquals("Inkwell", writerName(UserDto(username = "inkwell_sample", displayName = "Inkwell")))
        assertEquals("Anonymous", writerName(null))
    }

    @Test
    fun `a card says how far someone has read`() {
        assertEquals("", readingMark(null, 12))
        assertEquals("", readingMark(ReadingStateDto(), 12))
        assertEquals("up to ch. 5", readingMark(ReadingStateDto(chapterNumber = 5, readThrough = 4), 12))
        assertEquals("Started", readingMark(ReadingStateDto(chapterNumber = 1), 1))
        assertEquals("Read", readingMark(ReadingStateDto(chapterNumber = 12, readThrough = 12), 12))
    }
}
