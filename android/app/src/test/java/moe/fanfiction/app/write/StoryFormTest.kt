package moe.fanfiction.app.write

import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.CategoryDto
import moe.fanfiction.app.net.dto.CharacterDto
import moe.fanfiction.app.net.dto.PairingDto
import moe.fanfiction.app.net.dto.SeriesPartDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class StoryFormTest {
    private val fandom = PickedCategory("f1", "Harry Potter", mediaType = "books")
    private val other = PickedCategory("f2", "Bleach", mediaType = "anime")
    private val harry = PickedCharacter("c1", "Harry", categoryId = "f1")
    private val ron = PickedCharacter("c2", "Ron", categoryId = "f1")
    private val ichigo = PickedCharacter("c3", "Ichigo", categoryId = "f2")
    private val ready = StoryForm(
        categories = listOf(fandom),
        title = "The Lamplighter",
        rating = "teen",
        warnings = listOf(NONE_APPLY),
        body = "<p>Once.</p>",
    )

    @Test
    fun `a story ready to post has nothing left to do, and each missing piece is named`() {
        assertTrue(storyProblems(ready, creating = true, bodyBytes = 12).isEmpty())
        assertEquals(
            listOf(
                words(R.string.write_story_needs_fandom),
                words(R.string.write_story_needs_title),
                words(R.string.write_story_needs_rating),
                words(R.string.write_story_needs_warnings),
                words(R.string.write_story_needs_chapter),
            ),
            storyProblems(StoryForm(), creating = true, bodyBytes = 0),
        )
        assertEquals(listOf(words(R.string.write_story_needs_universe)), storyProblems(ready.copy(kind = ORIGINAL), creating = true, bodyBytes = 12))
        assertTrue(storyProblems(ready.copy(kind = NO_FANDOM, categories = emptyList()), creating = true, bodyBytes = 12).isEmpty())
    }

    @Test
    fun `an edited story needs no chapter, and an empty one with only tags in it is still empty`() {
        assertTrue(storyProblems(ready.copy(body = ""), creating = false, bodyBytes = 0).isEmpty())
        assertEquals(listOf(words(R.string.write_story_needs_chapter)), storyProblems(ready.copy(body = "<p> </p><p></p>"), creating = true, bodyBytes = 16))
    }

    @Test
    fun `too many tags, a tag too long and a chapter too large are each said`() {
        val many = ready.copy(tags = List(MOST_TAGS + 1) { "tag $it" })
        val long = ready.copy(tags = listOf("x".repeat(TAG_LENGTH + 1)))

        assertEquals(listOf(pluralWords(R.plurals.write_story_too_many_tags, 200)), storyProblems(many, creating = false, bodyBytes = 0))
        assertEquals(listOf(pluralWords(R.plurals.write_story_tag_too_long, 120)), storyProblems(long, creating = false, bodyBytes = 0))
        assertEquals(listOf(words(R.string.write_story_chapter_too_large)), storyProblems(ready, creating = true, bodyBytes = CHAPTER_BYTES + 1))
    }

    @Test
    fun `tags split on commas, lose extra spaces and are kept once whatever their case`() {
        assertEquals(listOf("Slow burn", "angst"), parseTags(" Slow   burn , angst,, slow BURN "))
        assertEquals(listOf("Angst", "Fluff"), withTags(listOf("Angst"), "angst, Fluff"))
    }

    @Test
    fun `no archive warnings apply stands alone`() {
        assertEquals(listOf(NONE_APPLY), withWarning(listOf("non_con"), NONE_APPLY, on = true))
        assertEquals(listOf("non_con"), withWarning(listOf(NONE_APPLY), "non_con", on = true))
        assertEquals(emptyList<String>(), withWarning(listOf("non_con"), "non_con", on = false))
    }

    @Test
    fun `a relationship needs two characters, is listed once, and must be finished`() {
        val pairings = listOf(
            PickedPairing(members = listOf("c1", "c2")),
            PickedPairing(members = listOf("c2", "c1")),
            PickedPairing(kind = PLATONIC, members = listOf("c1", "c2")),
            PickedPairing(members = listOf("c1"), editing = true),
        )

        assertEquals(
            listOf(words(R.string.write_relationship_repeated, 2, 1), words(R.string.write_relationship_needs_second, 4), words(R.string.write_relationship_not_done, 4)),
            pairingProblems(pairings),
        )
        assertEquals(Said("Harry × Ron"), pairingLine(pairings[0], listOf(harry, ron), 1))
        assertEquals(Said("Harry & Ron"), pairingLine(pairings[2], listOf(harry, ron), 3))
        assertEquals(words(R.string.write_relationship_numbered, 5), pairingLine(PickedPairing(), listOf(harry), 5))
        assertEquals("Harry × Ron", english(pairingLine(pairings[0], listOf(harry, ron), 1)))
        assertEquals("Harry & Ron", english(pairingLine(pairings[2], listOf(harry, ron), 3)))
        assertEquals("Relationship 5", english(pairingLine(PickedPairing(), listOf(harry), 5)))
        assertEquals(
            listOf("Relationship 2 is the same as relationship 1.", "Relationship 4 needs a second character.", "Tap Done on relationship 4 to keep it."),
            pairingProblems(pairings).map { english(it) },
        )
    }

    @Test
    fun `changing what is being posted empties the characters, and removing a character takes them out of every relationship`() {
        val form = ready.copy(characters = listOf(harry, ron), pairings = listOf(PickedPairing(members = listOf("c1", "c2"))))

        assertTrue(withKind(form, NO_FANDOM).characters.isEmpty())
        assertEquals(form, withKind(form, FAN))
        assertEquals(listOf("c2"), withoutCharacter(form, "c1").pairings.single().members)
    }

    @Test
    fun `a character whose fandom is taken off moves to the fandom that is left, and the form says so`() {
        val form = ready.copy(categories = listOf(fandom, other), characters = listOf(harry, ichigo), pairings = listOf(PickedPairing(members = listOf("c1", "c3"))))

        val [after, names] = withHomes(form, form.copy(categories = listOf(fandom)))

        assertEquals(listOf("Ichigo"), names)
        assertEquals(listOf("c1", "new-character:f1:ichigo"), after.characters.map { it.id })
        assertEquals(listOf("c1", "new-character:f1:ichigo"), after.pairings.single().members)
        assertTrue(withHomes(form.copy(categories = listOf(fandom)), form.copy(categories = listOf(fandom), title = "New")).second.isEmpty())
    }

    @Test
    fun `at most two fandoms and twenty characters are kept, each once`() {
        val full = ready.copy(categories = listOf(fandom, other))

        assertEquals(full, withFandom(full, PickedCategory("f3", "Naruto")))
        assertEquals(ready, withFandom(ready, fandom))
        assertEquals(ready.copy(characters = listOf(harry)), withCharacter(ready.copy(characters = listOf(harry)), harry))
        assertEquals(MOST_CHARACTERS, withCharacter(ready.copy(characters = List(MOST_CHARACTERS) { harry.copy(id = "c$it") }), ron).characters.size)
    }

    @Test
    fun `the request names new fandoms and new characters by position, and leaves the chapter out of an edit`() {
        val added = newFandom("Dungeon Meshi", "anime", differentWork = false)
        val laios = newCharacter("Laios", added.id, isOriginal = false)
        val own = newCharacter("Wren", "f1", isOriginal = true)
        val form = ready.copy(
            categories = listOf(fandom, added),
            characters = listOf(harry, laios, own),
            pairings = listOf(PickedPairing(kind = "other", side = true, members = listOf(laios.id, "gone", "c1"))),
            rating = "",
            title = "  The Lamplighter ",
        )

        val created = storySave(form, existingCategoryIds(form), IN_PROGRESS, creating = true)
        val edited = storySave(form, existingCategoryIds(form), DRAFT, creating = false)

        assertEquals("The Lamplighter", created.title)
        assertEquals(NOT_RATED, created.rating)
        assertEquals(listOf("f1"), created.categoryIds)
        assertEquals("Dungeon Meshi", created.newFandoms.single().name)
        assertEquals("c1", created.characters[0].id)
        assertEquals(0, created.characters[1].new?.newFandom)
        assertNull(created.characters[1].new?.categoryId)
        assertEquals("f1", created.characters[2].new?.categoryId)
        assertTrue(created.characters[2].new?.isOriginal == true)
        assertEquals(listOf(1, 0), created.pairings.single().members)
        assertEquals("<p>Once.</p>", created.body)
        assertNull(edited.body)
        assertNull(edited.chapterTitle)
        assertEquals(DRAFT, edited.status)
    }

    @Test
    fun `an original story sends its universe, or none while a new one is still to be started, named after the story when left empty`() {
        val existing = ready.copy(kind = ORIGINAL, universe = PickedCategory("u1", "Ashfall", UNIVERSE))
        val starting = ready.copy(kind = ORIGINAL, universe = PickedCategory(NEW_UNIVERSE, " ", UNIVERSE))

        assertEquals(listOf("u1"), existingCategoryIds(existing))
        assertTrue(existingCategoryIds(starting).isEmpty())
        assertEquals("The Lamplighter", universeName(starting))
        assertEquals("Ashfall", universeName(existing))
        assertTrue(existingCategoryIds(ready.copy(kind = NO_FANDOM)).isEmpty())
    }

    @Test
    fun `the edit form starts from the story as the site holds it`() {
        val story = StoryDetailDto(
            id = "s1",
            title = "The Lamplighter",
            status = "draft",
            visibility = "unlisted",
            categories = listOf(CategoryDto("u1", "Ashfall", UNIVERSE)),
            characters = listOf(CharacterDto("c1", "Wren", isOriginal = true, categoryId = "u1")),
            pairings = listOf(PairingDto("platonic", true, listOf("c1", "c2"))),
            series = listOf(SeriesPartDto("x", "Lamps")),
        )

        val form = formOf(story)

        assertEquals(ORIGINAL, form.kind)
        assertEquals("u1", form.universe?.id)
        assertTrue(form.categories.isEmpty())
        assertEquals("u1", form.characters.single().categoryId)
        assertEquals(IN_PROGRESS, form.status)
        assertEquals("unlisted", form.visibility)
        assertEquals(PickedPairing("platonic", true, listOf("c1", "c2")), form.pairings.single())
        assertEquals(NO_FANDOM, kindOf(story.copy(categories = emptyList())))
        assertEquals(listOf("Lamps"), leavesSeries(StoryFormState(story = story, form = form.copy(anonymous = true))))
        assertFalse(leavesSeries(StoryFormState(story = story, form = form)).isNotEmpty())
    }

    @Test
    fun `the phone's language is used for a new story only when the site lists it and the member chose none`() {
        assertEquals("ja", defaultLanguage("ja", "fr", listOf("en", "fr")))
        assertEquals("fr", defaultLanguage("", "fr", listOf("en", "fr")))
        assertEquals("en", defaultLanguage("", "xx", listOf("en", "fr")))
    }
}
