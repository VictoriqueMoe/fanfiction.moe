package moe.fanfiction.app.story

import java.time.Instant
import java.time.ZoneOffset
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.CharacterDto
import moe.fanfiction.app.net.dto.PairingDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.SeriesPartDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Counted
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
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
        assertEquals(words(R.string.story_length_oneshot, pluralWords(R.plurals.story_words, 3_120)), lengthLine(3_120, 1, "complete", oneshot = true))
        assertEquals(words(R.string.story_length_finished, pluralWords(R.plurals.story_words, 91_400), 30), lengthLine(91_400, 30, "complete", oneshot = false))
        assertEquals(
            words(R.string.story_length_so_far, pluralWords(R.plurals.story_words, 900), Counted(R.plurals.story_chapters_so_far, 1, "1")),
            lengthLine(900, 1, "in_progress", oneshot = false),
        )
        assertEquals(
            words(R.string.story_length_so_far, pluralWords(R.plurals.story_words, 1), Counted(R.plurals.story_chapters_so_far, 1, "1")),
            lengthLine(1, 1, "in_progress", oneshot = false),
        )
        assertEquals(
            words(R.string.story_length_so_far, pluralWords(R.plurals.story_words, 48_210), Counted(R.plurals.story_chapters_so_far, 12, "12")),
            lengthLine(48_210, 12, "in_progress", oneshot = false),
        )
        assertEquals(Counted(R.plurals.story_words, 48_210, "48,210"), pluralWords(R.plurals.story_words, 48_210))
    }

    @Test
    fun `times read like the site's`() {
        assertEquals(pluralWords(R.plurals.story_minutes_ago, 1), ago("2026-12-16T12:00:30Z"))
        assertEquals(pluralWords(R.plurals.story_minutes_ago, 5), ago("2026-12-16T11:55:00Z"))
        assertEquals(pluralWords(R.plurals.story_hours_ago, 1), ago("2026-12-16T11:00:00Z"))
        assertEquals(pluralWords(R.plurals.story_hours_ago, 3), ago("2026-12-16T09:00:00.123456Z"))
        assertEquals(words(R.string.story_yesterday), ago("2026-12-15T11:00:00Z"))
        assertEquals(pluralWords(R.plurals.story_days_ago, 4), ago("2026-12-12T12:00:00Z"))
        assertEquals(Said("2 Nov 2026"), ago("2026-11-02T12:00:00Z"))
        assertEquals(Said(""), ago(""))
        assertEquals(
            listOf("a minute ago", "5 minutes ago", "an hour ago", "3 hours ago", "yesterday", "4 days ago", "2 Nov 2026"),
            listOf(
                "2026-12-16T12:00:30Z",
                "2026-12-16T11:55:00Z",
                "2026-12-16T11:00:00Z",
                "2026-12-16T09:00:00.123456Z",
                "2026-12-15T11:00:00Z",
                "2026-12-12T12:00:00Z",
                "2026-11-02T12:00:00Z",
            ).map { english(ago(it)) },
        )
    }

    @Test
    fun `the sentences people read are worded as they always were`() {
        assertEquals("3,120 words, one-shot", english(lengthLine(3_120, 1, "complete", oneshot = true)))
        assertEquals("91,400 words, finished in 30", english(lengthLine(91_400, 30, "complete", oneshot = false)))
        assertEquals("900 words, 1 chapter so far", english(lengthLine(900, 1, "in_progress", oneshot = false)))
        assertEquals("1 word, 1 chapter so far", english(lengthLine(1, 1, "in_progress", oneshot = false)))
        assertEquals("48,210 words, 12 chapters so far", english(lengthLine(48_210, 12, "in_progress", oneshot = false)))
        assertEquals("about 4 minutes left in this chapter", english(minutesLeft(1_000, 0f)))
        assertEquals("about a minute left in this chapter", english(minutesLeft(1_000, 0.9f)))
        assertEquals("the end of this chapter", english(minutesLeft(1_000, 1f)))
        assertEquals("3. What Ilse Saw", english(chapterLabel(3, "What Ilse Saw")))
        assertEquals("Chapter 3", english(chapterLabel(3, "")))
        assertEquals("Page 3 of 14 in this chapter", english(pageLabel(3, 14)))
    }

    @Test
    fun `time left is rounded up and ends with the chapter`() {
        assertEquals(Counted(R.plurals.story_minutes_left, 4, "4"), minutesLeft(1_000, 0f))
        assertEquals(Counted(R.plurals.story_minutes_left, 1, "1"), minutesLeft(1_000, 0.9f))
        assertEquals(words(R.string.story_end_of_chapter), minutesLeft(1_000, 1f))
    }

    @Test
    fun `time left is never worded longer than at the start of the chapter, whose height the reader keeps for it`() {
        for (count in listOf(0, 203, 1_000, 2_600, 30_000)) {
            val longest = english(minutesLeft(count, 0f)).length

            for (read in 0..100) {
                assertTrue(english(minutesLeft(count, read / 100f)).length <= longest)
            }
        }
    }

    @Test
    fun `a chapter is named by its number and title in the reader's heading`() {
        assertEquals(Said("3. What Ilse Saw"), chapterLabel(3, "What Ilse Saw"))
        assertEquals(words(R.string.story_chapter_number, 3), chapterLabel(3, ""))
        assertEquals(words(R.string.story_page_in_chapter, 3, 14), pageLabel(3, 14))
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
            label to words.map { it.text }
        }

        assertEquals(
            listOf(
                listOf(Said("Maren")),
                listOf(Said("Wren"), words(R.string.story_joiner_romantic), Said("Ilse")),
                listOf(Said("Tobin"), words(R.string.story_joiner_platonic), Said("Wren")),
            ),
            listOf(R.string.story_fact_characters, R.string.story_fact_ships, R.string.story_fact_side).map(facts::get),
        )
        assertEquals(null, facts[R.string.story_fact_platonic])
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
        val size = words(R.string.story_length_so_far, pluralWords(R.plurals.story_words, 900), Counted(R.plurals.story_chapters_so_far, 1, "1"))
        val read = pluralWords(R.plurals.story_read_times, 1)
        val bookmarks = pluralWords(R.plurals.story_bookmarks, 0)

        assertEquals(listOf(Word(words(R.string.story_series_part, 1, 3)), Word("The Harbour Nights", "/series/n")), facts[R.string.story_fact_series])
        assertEquals(listOf(Word(words(R.string.story_name_original, "Wren"), "/characters/a")), facts[R.string.story_fact_characters])
        assertEquals(listOf(Word("Hurt/Comfort", "/search?genre=Hurt%2FComfort")), facts[R.string.story_fact_genres])
        assertEquals(listOf(Word("slow burn", "/search?tag=slow+burn")), facts[R.string.story_fact_tags])
        assertEquals(words(R.string.story_size_in_language, size, "English"), facts[R.string.story_fact_size]?.single()?.text)
        assertEquals(
            Joined(listOf(words(R.string.story_posted_on, "2 Nov 2026"), words(R.string.story_updated_on, "2 Dec 2026")), ", "),
            facts[R.string.story_fact_dates]?.single()?.text,
        )
        assertEquals(Joined(listOf(read, words(R.string.story_kudos_count, "1,204"), bookmarks), ", "), facts[R.string.story_fact_readers]?.single()?.text)
        assertEquals(
            Joined(listOf(read, bookmarks), ", "),
            storyFacts(story.copy(allowKudos = false), "").first { it.label == R.string.story_fact_readers }.words.single().text,
        )
        assertEquals(null, facts[R.string.story_fact_warnings])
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
        assertEquals(Said("inkwell_sample"), writerName(UserDto(username = "inkwell_sample")))
        assertEquals(Said("Inkwell"), writerName(UserDto(username = "inkwell_sample", displayName = "Inkwell")))
        assertEquals(words(R.string.story_anonymous), writerName(null))
    }

    @Test
    fun `a card says how far someone has read`() {
        assertEquals(Said(""), readingMark(null, 12))
        assertEquals(Said(""), readingMark(ReadingStateDto(), 12))
        assertEquals(words(R.string.story_mark_up_to, 5), readingMark(ReadingStateDto(chapterNumber = 5, readThrough = 4), 12))
        assertEquals(words(R.string.story_mark_started), readingMark(ReadingStateDto(chapterNumber = 1), 1))
        assertEquals(words(R.string.story_mark_read), readingMark(ReadingStateDto(chapterNumber = 12, readThrough = 12), 12))
    }
}
