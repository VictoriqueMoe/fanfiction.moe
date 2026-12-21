package moe.fanfiction.app.staff

import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.CharacterMatchDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.FiledStoryDto
import moe.fanfiction.app.net.dto.MovingCharacterDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.SelectionDto
import moe.fanfiction.app.net.dto.SimilarDto
import moe.fanfiction.app.net.dto.StoryCharactersDto
import moe.fanfiction.app.net.dto.WaitingCharacterDto
import moe.fanfiction.app.net.dto.WaitingFandomDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class WranglingTest {
    private val types = listOf(FandomKindDto("book", "Books"))
    private val waiting = WaitingFandomDto("f1", "Harry Poter", "book", "unreviewed", "wren", "2026-12-05T10:00:00Z", 2)

    @Test
    fun `a fandom in the queue says whether it waits, what it is, who added it and how many stories it has`() {
        assertTrue(isWaiting(waiting))
        assertEquals(words(R.string.wrangling_to_review), stampOf(waiting))
        assertEquals(
            Joined(
                listOf(
                    words(R.string.wrangling_sentence, "Books"),
                    words(R.string.wrangling_added_by, "wren", "5 Dec 2026"),
                    words(R.string.wrangling_sentence, pluralWords(R.plurals.stories, 2)),
                ),
            ),
            fandomWords(waiting, types),
        )

        val filed = waiting.copy(status = "reviewed", createdBy = "", mediaType = "radio", storyCount = 1)
        assertFalse(isWaiting(filed))
        assertEquals(words(R.string.wrangling_filed), stampOf(filed))
        assertEquals(
            Joined(
                listOf(
                    words(R.string.wrangling_sentence, "radio"),
                    words(R.string.wrangling_added_on, "5 Dec 2026"),
                    words(R.string.wrangling_sentence, pluralWords(R.plurals.stories, 1)),
                ),
            ),
            fandomWords(filed, types),
        )
        assertEquals(
            Joined(
                listOf(
                    words(R.string.wrangling_sentence, "Books"),
                    words(R.string.wrangling_added_by_leaver, "5 Dec 2026"),
                    words(R.string.wrangling_sentence, pluralWords(R.plurals.stories, 2)),
                ),
            ),
            fandomWords(waiting.copy(createdBy = ""), types),
        )
    }

    @Test
    fun `a character in the queue says its fandom, and names that are close are listed in plain words`() {
        val character = WaitingCharacterDto("c1", "Hermione", "f1", "Harry Potter", "wren", "2026-12-05T10:00:00Z", 3)

        assertEquals(
            words(R.string.wrangling_character_words, "Harry Potter", words(R.string.wrangling_added_by, "wren", "5 Dec 2026"), pluralWords(R.plurals.stories, 3)),
            characterWords(character),
        )
        assertEquals(Said(""), closeTo(emptyList()))
        assertEquals(words(R.string.wrangling_close_to_one, "A"), closeTo(listOf(SimilarDto("1", "A"))))
        assertEquals(
            words(R.string.wrangling_close_to_many, Joined(listOf(Said("A"), Said("B")), ", "), "C"),
            closeTo(listOf(SimilarDto("1", "A"), SimilarDto("2", "B"), SimilarDto("3", "C"))),
        )
    }

    @Test
    fun `a character can be merged into any other character of the fandom that is not somebody's own`() {
        val cast = listOf(CastMemberDto("c1", "Hermione"), CastMemberDto("c2", "Harry"), CastMemberDto("c3", "Mira", isOriginal = true))

        assertEquals(listOf("c2"), mergeable(cast, "c1").map { it.id })
    }

    @Test
    fun `choosing all sends no ids, ticked stories send only ids, and nothing chosen sends nothing`() {
        assertNull(selectionOf(MoveState()))
        assertEquals(
            SelectionDto(emptyList(), everything = true, author = "wren", search = "lamp"),
            selectionOf(MoveState(everything = true, author = "wren", search = "lamp")),
        )
        assertEquals(
            SelectionDto(listOf("a", "b"), everything = false, author = "", search = ""),
            selectionOf(MoveState(chosen = setOf("b", "a"), author = "wren", search = "lamp")),
        )
        assertEquals(words(R.string.wrangling_chosen, pluralWords(R.plurals.stories, 2)), chosenWords(MoveState(chosen = setOf("a", "b")), total = 9))
        assertEquals(words(R.string.wrangling_chosen, pluralWords(R.plurals.stories, 9)), chosenWords(MoveState(everything = true), total = 9))
    }

    @Test
    fun `a story row and a destination say what they are`() {
        assertEquals(
            words(R.string.wrangling_story_and_characters, words(R.string.wrangling_story_by_draft, "Wren"), Joined(listOf(Said("Harry"), Said("Hermione")), ", ")),
            storyHint(FiledStoryDto("s1", "Lamp", "draft", "wren", "Wren", listOf("Harry", "Hermione"))),
        )
        assertEquals(words(R.string.wrangling_story_by, "wren"), storyHint(FiledStoryDto("s1", "Lamp", "published", "wren")))
        assertEquals(
            words(R.string.wrangling_kind_and_stories, Said("Books"), pluralWords(R.plurals.stories, 3)),
            destinationHint(SearchResultDto(type = "fandom", parentTitle = "Books", storyCount = 3)),
        )
        assertEquals(words(R.string.wrangling_nobody_written, Said("Anime")), destinationHint(SearchResultDto(type = "title", parentTitle = "Anime")))
    }

    @Test
    fun `each character starts on its most likely match until one is picked by hand, bringing it over as it is is always offered, and originals never`() {
        val harry = MovingCharacterDto("h", "Harry", official = true, storyCount = 2, likely = listOf("t2", "t1"))
        val luna = MovingCharacterDto("l", "Luna", status = "unreviewed", storyCount = 1)
        val ron = MovingCharacterDto("r", "Ron", status = "reviewed", storyCount = 3, likely = listOf("t3"))
        val cast = listOf(CastMemberDto("t1", "Harry P."), CastMemberDto("t2", "Harry Potter"), CastMemberDto("t3", "Ron"), CastMemberDto("t4", "Mira", isOriginal = true))
        val asked = StoryCharactersDto(3, listOf(harry, luna, ron))

        assertEquals("t2", matchFor(harry, emptyMap()))
        assertEquals("t1", matchFor(harry, mapOf("h" to "t1")))
        assertEquals("", matchFor(ron, mapOf("r" to "")))
        assertEquals(
            listOf<Pair<String, Words>>(
                "t2" to words(R.string.wrangling_most_likely, "Harry Potter"),
                "t1" to Said("Harry P."),
                "" to words(R.string.wrangling_bring_over),
                "t3" to Said("Ron"),
            ),
            matchChoices(harry, cast),
        )
        assertEquals(pluralWords(R.plurals.wrangling_used_official, 2), usedWords(harry))
        assertEquals(pluralWords(R.plurals.wrangling_used_typed, 1), usedWords(luna))
        assertEquals(pluralWords(R.plurals.wrangling_used, 3), usedWords(ron))
        assertEquals("In 2 of these stories, official", english(usedWords(harry)))
        assertEquals("In 1 of these stories, typed in by a writer", english(usedWords(luna)))
        assertEquals("In 3 of these stories", english(usedWords(ron)))
        assertEquals(listOf(CharacterMatchDto("h", "t2"), CharacterMatchDto("l", null), CharacterMatchDto("r", "t3")), matchesOf(asked, emptyMap()))
        assertEquals(listOf(CharacterMatchDto("h", "t1"), CharacterMatchDto("l", null), CharacterMatchDto("r", null)), matchesOf(asked, mapOf("h" to "t1", "r" to "")))
    }

    @Test
    fun `the wrangling words people read are worded as they always were`() {
        val filed = waiting.copy(status = "reviewed", createdBy = "", mediaType = "radio", storyCount = 1)
        val character = WaitingCharacterDto("c1", "Hermione", "f1", "Harry Potter", "wren", "2026-12-05T10:00:00Z", 3)

        assertEquals("to review", english(stampOf(waiting)))
        assertEquals("Books. Added by wren on 5 Dec 2026. 2 stories.", english(fandomWords(waiting, types)))
        assertEquals("filed", english(stampOf(filed)))
        assertEquals("radio. Added on 5 Dec 2026. 1 story.", english(fandomWords(filed, types)))
        assertEquals("Books. Added by a member who left on 5 Dec 2026. 2 stories.", english(fandomWords(waiting.copy(createdBy = ""), types)))
        assertEquals("From Harry Potter. Added by wren on 5 Dec 2026. 3 stories.", english(characterWords(character)))
        assertEquals("Close to A.", english(closeTo(listOf(SimilarDto("1", "A")))))
        assertEquals("Close to A, B and C.", english(closeTo(listOf(SimilarDto("1", "A"), SimilarDto("2", "B"), SimilarDto("3", "C")))))
        assertEquals("2 stories chosen", english(chosenWords(MoveState(chosen = setOf("a", "b")), total = 9)))
        assertEquals("9 stories chosen", english(chosenWords(MoveState(everything = true), total = 9)))
        assertEquals("by Wren, draft. Harry, Hermione", english(storyHint(FiledStoryDto("s1", "Lamp", "draft", "wren", "Wren", listOf("Harry", "Hermione")))))
        assertEquals("by wren", english(storyHint(FiledStoryDto("s1", "Lamp", "published", "wren"))))
        assertEquals("Books, 3 stories", english(destinationHint(SearchResultDto(type = "fandom", parentTitle = "Books", storyCount = 3))))
        assertEquals("Anime, nobody has written for it here yet", english(destinationHint(SearchResultDto(type = "title", parentTitle = "Anime"))))
    }
}
