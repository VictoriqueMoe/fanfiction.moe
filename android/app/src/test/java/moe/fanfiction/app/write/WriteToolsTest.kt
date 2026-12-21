package moe.fanfiction.app.write

import java.io.File
import java.time.Instant
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.sizeWords
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.ImportResultDto
import moe.fanfiction.app.net.dto.ImportedStoryDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.toRequestBody
import okio.Buffer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class WriteToolsTest {
    @get:Rule
    val folder = TemporaryFolder()

    private val kinds = listOf(FandomKindDto("books", "Books"))
    private val file = MultipartBody.Part.createFormData("file", "a.md", "text".toRequestBody())

    private fun names(parts: List<MultipartBody.Part>): List<String> =
        parts.map { it.headers?.get("Content-Disposition").orEmpty().substringAfter("name=\"").substringBefore("\"") }

    private fun text(part: MultipartBody.Part): String = Buffer().also { part.body.writeTo(it) }.readUtf8()

    @Test
    fun `a series part moves one place earlier or later and stays put at either end`() {
        assertEquals(listOf("b", "a", "c"), moved(listOf("a", "b", "c"), "b", -1))
        assertEquals(listOf("a", "c", "b"), moved(listOf("a", "b", "c"), "b", 1))
        assertEquals(listOf("a", "b", "c"), moved(listOf("a", "b", "c"), "a", -1))
        assertEquals(listOf("a", "b", "c"), moved(listOf("a", "b", "c"), "c", 1))
        assertEquals(listOf("a", "b", "c"), moved(listOf("a", "b", "c"), "missing", 1))
    }

    @Test
    fun `removing a story asks in the writer's or the staff's words, and says where to go afterwards`() {
        val story = StoryDetailDto(id = "s", title = "The Lamplighter", author = UserDto(id = "1", username = "wren"))

        assertEquals(words(R.string.write_delete_story_question, "The Lamplighter"), removalWords("The Lamplighter", mine = true))
        assertEquals(words(R.string.write_remove_story_question, "The Lamplighter"), removalWords("The Lamplighter", mine = false))
        assertEquals(words(R.string.write_delete_story), removalButton(mine = true))
        assertEquals(words(R.string.write_remove_story), removalButton(mine = false))
        assertEquals("Delete story", english(removalButton(mine = true)))
        assertEquals("Remove story", english(removalButton(mine = false)))
        assertEquals("wren", afterRemoval(story, mine = true))
        assertNull(afterRemoval(story, mine = false))
        assertEquals("wren", afterRemoval(story.copy(anonymous = true), mine = true))
    }

    @Test
    fun `a cover that is too large or the wrong kind is refused with the reason, and a good one replaces the old`() {
        val before = CoverPick()
        val good = Picture("content://1", "cover.png", 2_000, "image/png")

        assertEquals(CoverChoice.Replace(good), coverPick(before, good, largest = 5_000).cover)
        assertEquals(words(R.string.editor_too_large, "cover.png", sizeWords(2_000), sizeWords(1_000)), coverPick(before, good, largest = 1_000).problem)
        assertEquals(CoverChoice.Keep, coverPick(before, good, largest = 1_000).cover)
        assertEquals(words(R.string.editor_not_a_picture, "notes.txt"), coverPick(before, Picture("content://2", "notes.txt", 10, "text/plain"), 0).problem)
        assertEquals("cover.png is too large (2.0 KB). Pictures can be up to 1000 B.", english(coverPick(before, good, largest = 1_000).problem))
        assertEquals("notes.txt is not a PNG, JPG, GIF or WebP picture.", english(coverPick(before, Picture("content://2", "notes.txt", 10, "text/plain"), 0).problem))
        assertTrue(showsCover(CoverChoice.Replace(good), ""))
        assertTrue(showsCover(CoverChoice.Keep, "/uploads/c.webp"))
        assertFalse(showsCover(CoverChoice.Remove, "/uploads/c.webp"))
        assertFalse(showsCover(CoverChoice.Keep, ""))
    }

    @Test
    fun `an import says where its stories belong in the fields the site reads`() {
        val added = newFandom("Dungeon Meshi", "anime", differentWork = true)
        val fan = importParts(StoryForm(categories = listOf(PickedCategory("f1", "Harry Potter"), added)), file)
        val original = importParts(StoryForm(kind = ORIGINAL, universe = PickedCategory(NEW_UNIVERSE, " Ashfall ", UNIVERSE)), file)
        val none = importParts(StoryForm(kind = NO_FANDOM), file)

        assertEquals(listOf("file", "category_ids", "new_fandoms"), names(fan))
        assertEquals("f1", text(fan[1]))
        assertEquals("""[{"name":"Dungeon Meshi","media_type":"anime","different_work":true}]""", text(fan[2]))
        assertEquals(listOf("file", "category_ids", "new_universe"), names(original))
        assertEquals("""{"name":"Ashfall"}""", text(original[2]))
        assertEquals(listOf("file", "category_ids", "no_fandom"), names(none))
        assertEquals("", text(none[1]))
    }

    @Test
    fun `an import needs a file, and a universe when it is an original story`() {
        val picked = ImportState(file = Picture("content://1", "a.md", 4, "text/markdown"))

        assertFalse(canImport(ImportState()))
        assertTrue(canImport(picked))
        assertFalse(canImport(picked.copy(busy = true)))
        assertFalse(canImport(picked.copy(form = StoryForm(kind = ORIGINAL))))
        assertEquals(words(R.string.write_nothing_imported), importHeading(ImportResultDto()))
        assertEquals(pluralWords(R.plurals.write_drafts_ready, 1), importHeading(ImportResultDto(stories = listOf(ImportedStoryDto("s", "A")))))
        assertEquals("Nothing was imported", english(importHeading(ImportResultDto())))
        assertEquals("1 draft ready to check", english(importHeading(ImportResultDto(stories = listOf(ImportedStoryDto("s", "A"))))))
        assertEquals(0.5f, progress(50, 100))
        assertEquals(0f, progress(50, -1))
    }

    @Test
    fun `the upload counts the bytes it has sent`() {
        val sent = mutableListOf<Long>()
        val body = CountedBody("hello world".toRequestBody("text/plain".toMediaType())) { sent += it }

        val out = Buffer()
        body.writeTo(out)

        assertEquals("hello world", out.readUtf8())
        assertEquals(11L, sent.last())
        assertEquals(11L, body.contentLength())
    }

    @Test
    fun `a fandom found by search says what it is and how many stories it has, hidden ones counted apart`() {
        val fandom = searchHit(SearchResultDto(type = "fandom", id = "f1", parentTitle = "Books", parentId = "books", title = "Harry Potter", storyCount = 6, hiddenCount = 2))
        val listed = searchHit(SearchResultDto(type = "title", id = "book:OL123", parentTitle = "Book", title = "Emma"))
        val universe = searchHit(SearchResultDto(type = "universe", id = "u1", title = "Ashfall", author = UserDto(username = "wren")))

        assertEquals(words(R.string.write_kind_and_stories, Said("Books"), shownAndHidden(pluralWords(R.plurals.stories, 6), 2)), fandom.hint)
        assertEquals("Books, 6 stories and 2 hidden due to filters", english(fandom.hint))
        assertTrue(fandom.link)
        assertEquals("books", fandom.pick.mediaType)
        assertEquals(words(R.string.write_nobody_written_yet, Said("Book")), listed.hint)
        assertEquals("Book, nobody has written for it here yet", english(listed.hint))
        assertEquals("book" to "OL123", listed.title)
        assertEquals(UNIVERSE, universe.pick.kind)
        assertEquals("wren", universe.pick.owner)
        assertNull(listedTitle("no-colon"))
        assertEquals(words(R.string.write_written_here, Said("Books")), writtenHit(FandomDto("f1", "Harry Potter", "media", "books"), kinds).hint)
    }

    @Test
    fun `the cast shows your own characters first, leaves out the ones already chosen and narrows as you type`() {
        val me = UserDto(id = "me", username = "wren")
        val cast = listOf(
            CastMemberDto("c1", "Harry", categoryId = "f1"),
            CastMemberDto("c2", "Wren", isOriginal = true, categoryId = "f1", owner = me),
            CastMemberDto("c3", "Hagrid", categoryId = "f1"),
        )
        val chosen = listOf(PickedCharacter("c3", "Hagrid", categoryId = "f1"))
        val homes = listOf(PickedCategory("f1", "Harry Potter"))

        assertEquals(listOf("c2", "c1"), castFor(cast, chosen, "me", "", null).map { it.id })
        assertEquals(listOf("c1"), castFor(cast, chosen, "me", "har", null).map { it.id })
        assertEquals(listOf("c2"), castFor(cast, chosen, "me", "anything", listOf("c2", "c3")).map { it.id })
        assertEquals(Joined(listOf(words(R.string.write_oc_by, "wren"), Said("Harry Potter")), ", "), castHint(cast[1], homes))
        assertEquals(Said("Harry Potter"), castHint(cast[0], homes))
        assertEquals(Joined(listOf(words(R.string.write_fan_made), Said("Harry Potter")), ", "), castHint(cast[0].copy(fanMade = true), homes))
        assertEquals("OC by wren, Harry Potter", english(castHint(cast[1], homes)))
        assertEquals("Harry Potter", english(castHint(cast[0], homes)))
        assertEquals("Fan-made, Harry Potter", english(castHint(cast[0].copy(fanMade = true), homes)))
    }

    @Test
    fun `tags are added by name or several at once, and the limits are said`() {
        assertEquals(words(R.string.write_add_quoted, "slow burn"), addTagWords("slow burn"))
        assertEquals(words(R.string.write_add_several_tags, pluralWords(R.plurals.write_tags, 2), "angst, fluff"), addTagWords("angst, fluff"))
        assertEquals("Add “slow burn”", english(addTagWords("slow burn")))
        assertEquals("Add 2 tags: angst, fluff", english(addTagWords("angst, fluff")))
        assertTrue(tagProblems(listOf("ok")).isEmpty())
        assertEquals(listOf(words(R.string.write_tag_longer_than, "x".repeat(40), 120)), tagProblems(listOf("x".repeat(121))))
    }

    @Test
    fun `unsaved writing is kept for the member who wrote it, read back, and cleared`() = runTest {
        var member: String? = "wren"
        val store = UnsavedStore(folder.root, { member }, { Instant.parse("2026-12-21T08:00:00Z") })

        assertNull(store.read(NEW_STORY))
        assertTrue(store.keep(NEW_STORY, "{\"title\":\"Kept\"}").isSuccess)
        assertEquals(Unsaved("2026-12-21T08:00:00Z", "{\"title\":\"Kept\"}"), store.read(NEW_STORY))

        member = "ash"
        assertNull(store.read(NEW_STORY))

        member = null
        assertTrue(store.keep(NEW_STORY, "nobody").isSuccess)
        assertFalse(File(folder.root, "null").exists())

        member = "wren"
        store.clear(NEW_STORY)
        assertNull(store.read(NEW_STORY))
        assertEquals("story-abc", storyKey("abc"))
    }

    @Test
    fun `a deleted story takes its kept writing and its chapters' kept writing with it, and nobody else's`() = runTest {
        val store = UnsavedStore(folder.root, { "wren" }, { Instant.parse("2026-12-21T08:00:00Z") })
        store.keep(storyKey("abc"), "story")
        store.keep(chapterKey("abc", null), "new chapter")
        store.keep(chapterKey("abc", "c2"), "chapter two")
        store.keep(chapterKey("other", "c9"), "another story")

        store.clearStory("abc")

        assertNull(store.read(storyKey("abc")))
        assertNull(store.read(chapterKey("abc", null)))
        assertNull(store.read(chapterKey("abc", "c2")))
        assertEquals("another story", store.read(chapterKey("other", "c9"))?.text)
    }
}
