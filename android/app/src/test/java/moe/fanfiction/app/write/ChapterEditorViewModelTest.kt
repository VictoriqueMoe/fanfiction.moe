package moe.fanfiction.app.write

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.compose.runtime.snapshots.Snapshot
import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.ChapterEditorRoute
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.english
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.draftOf
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterSaveDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.SiteInfoDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.settings.SettingsRepository
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"
private const val PAUSE = 1_000L
private const val PICTURE = "/uploads/story-images/a.webp"

@OptIn(ExperimentalCoroutinesApi::class)
class ChapterEditorViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val write = mockk<WriteRepository>()
    private val stories = mockk<StoryRepository>()
    private val site = mockk<SiteRepository>()
    private val account = mockk<AccountRepository>()
    private val settings = mockk<SettingsRepository>()
    private val unsaved = mockk<UnsavedStore>(relaxUnitFun = true)
    private val wren = UserDto(id = "1", username = "wren")
    private val story = StoryDetailDto(
        id = "s1",
        title = "Lamplighter",
        author = wren,
        status = "published",
        visibility = "public",
        chapterCount = 2,
        canEdit = true,
        canAddChapter = true,
        editedAt = "2026-12-01T10:00:00Z",
    )
    private val second = ChapterDto("c2", 2, "Two", "<p>Second chapter.</p>", "<p>Before</p>", "")

    private fun model(number: Int = 0): ChapterEditorViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<ChapterEditorRoute>() } returns ChapterEditorRoute("s1", number)

        return ChapterEditorViewModel(saved, write, stories, site, account, settings, unsaved, mockk<PictureFiles>())
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        coEvery { account.known() } returns Result.success(Account.Member(wren))
        every { site.info } returns MutableStateFlow(SiteInfoDto())
        every { account.memberId } returns MutableStateFlow("1")
        every { settings.settings } returns flowOf(SettingsDto())
        coEvery { stories.story("s1") } returns Result.success(story)
        coEvery { stories.chapterFromSite("s1", 2) } returns Result.success(second)
        coEvery { unsaved.read(any()) } returns null
        coEvery { unsaved.keep(any(), any()) } returns Result.success(Unit)
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `the page is headed by the chapter it makes or edits, and says how much of the size limit is used`() {
        assertEquals(words(R.string.write_chapter_numbered, 3), chapterHeading(story, null))
        assertEquals(words(R.string.write_edit_chapter, 2), chapterHeading(story, second))
        assertEquals(words(R.string.write_size_used, "0", "2,048"), sizeLine(0))
        assertEquals(words(R.string.write_size_used, "1,465", "2,048"), sizeLine(1_500_000))
    }

    @Test
    fun `showing as an update is offered only for a saved chapter of a listed story`() {
        assertTrue(offersUpdate(story, second))
        assertFalse(offersUpdate(story, null))
        assertFalse(offersUpdate(story.copy(status = "draft"), second))
        assertFalse(offersUpdate(story.copy(visibility = "unlisted"), second))
    }

    @Test
    fun `a chapter needs words and at most 2 MB before it can be saved`() {
        assertTrue(canSave(ChapterEditorState(hasWords = true, bytes = CHAPTER_BYTES)))
        assertFalse(canSave(ChapterEditorState(hasWords = false, bytes = 10)))
        assertFalse(canSave(ChapterEditorState(hasWords = true, bytes = CHAPTER_BYTES + 1)))
        assertFalse(canSave(ChapterEditorState(hasWords = true, bytes = 10, busy = true)))
    }

    @Test
    fun `a picture the site no longer holds becomes one to upload again, and the count is said`() {
        val html = "<p>One</p><img src=\"$PICTURE\" alt=\"A lamp\"><img src=\"/uploads/story-images/b.webp\" alt=\"\">"

        val [body, lost] = withoutLost(html, listOf(PICTURE))

        assertEquals(1, lost)
        assertTrue(body.contains("src=\"$PICTURE\""))
        assertTrue(body.contains("data-picture-waiting"))
        assertFalse(body.contains("b.webp"))
        assertEquals(html to 0, withoutLost(html, listOf(PICTURE, "/uploads/story-images/b.webp")))
        assertEquals(pluralWords(R.plurals.write_pictures_removed, 1), removedWords(1))
        assertEquals(pluralWords(R.plurals.write_pictures_removed, 3), removedWords(3))
        assertTrue(english(removedWords(1)).startsWith("1 picture in this chapter was removed"))
        assertTrue(english(removedWords(3)).startsWith("3 pictures in this chapter were removed"))
    }

    @Test
    fun `only someone who may write the chapter gets the editor`() {
        assertTrue(mayWrite(story, editing = false))
        assertFalse(mayWrite(story.copy(canAddChapter = false), editing = false))
        assertFalse(mayWrite(story.copy(canEdit = false), editing = true))

        coEvery { stories.story("s1") } returns Result.success(story.copy(canEdit = false))
        assertTrue(model(2).state.value.denied)

        coEvery { account.known() } returns Result.success(Account.Guest)
        assertTrue(model().state.value.problem is ApiError.SignedOut)
    }

    @Test
    fun `an edited chapter opens with its text, and saving sends it and opens that chapter`() {
        coEvery { write.saveChapter("s1", "c2", any()) } returns Result.success(Unit)
        val model = model(2)
        val writing = requireNotNull(model.writing)

        assertEquals("Two", writing.title.text.toString())
        assertTrue(model.state.value.hasWords)
        assertFalse(model.state.value.changed)

        model.showAsUpdate(true)
        model.save()

        coVerify { write.saveChapter("s1", "c2", ChapterSaveDto("Two", "<p>Second chapter.</p>", "<p>Before</p>", "", showAsUpdate = true)) }
        assertEquals(ChapterDone.Opened(2), model.state.value.done)
        coVerify { unsaved.clear("chapter-s1-c2") }
    }

    @Test
    fun `a new chapter is posted as the next one, and an empty one is not sent`() {
        coEvery { write.addChapter("s1", any()) } returns Result.success(Unit)
        val model = model()

        model.save()
        coVerify(exactly = 0) { write.addChapter(any(), any()) }

        requireNotNull(model.writing).text.write { draftOf("<p>Third chapter.</p>", rich = true) }
        model.save()

        coVerify { write.addChapter("s1", ChapterSaveDto("", "<p>Third chapter.</p>", "", "", showAsUpdate = null)) }
        assertEquals(ChapterDone.Opened(3), model.state.value.done)
    }

    @Test
    fun `a chapter that fails to save says why and stays open, and deleting one goes back to the story`() {
        coEvery { write.saveChapter("s1", "c2", any()) } returns Result.failure(ApiError.Offline())
        coEvery { write.deleteChapter("s1", "c2") } returns Result.success(Unit)
        val model = model(2)

        model.save()
        assertNull(model.state.value.done)
        assertEquals(words(R.string.problem_offline), model.state.value.saveProblem)

        model.delete()
        assertEquals(ChapterDone.Deleted, model.state.value.done)
    }

    @Test
    fun `what is typed is kept on the phone after a pause, and only once something has changed`() = runTest {
        val model = model(2)

        advanceTimeBy(PAUSE)
        coVerify(exactly = 0) { unsaved.keep(any(), any()) }

        requireNotNull(model.writing).title.setTextAndPlaceCursorAtEnd("Two, again")
        Snapshot.sendApplyNotifications()
        advanceTimeBy(PAUSE)

        assertTrue(model.state.value.changed)
        coVerify(exactly = 1) { unsaved.keep("chapter-s1-c2", any()) }
    }

    @Test
    fun `kept writing is offered back, carried on with lost pictures marked, or discarded`() = runTest {
        val kept = KeptChapter("2026-12-01T10:00:00Z", "Kept", "<p>Kept words.</p><img src=\"$PICTURE\" alt=\"\">", "", "")
        coEvery { unsaved.read("chapter-s1-new") } returns Unsaved("2026-12-02T09:00:00Z", siteJson.encodeToString(kept))
        coEvery { write.keptPictures(listOf(PICTURE)) } returns Result.success(emptyList())
        val model = model()

        assertEquals(words(R.string.write_kept_from, shortDay("2026-12-02T09:00:00Z")), model.state.value.kept)
        requireNotNull(model.writing).title.setTextAndPlaceCursorAtEnd("Typed over")
        Snapshot.sendApplyNotifications()
        advanceTimeBy(PAUSE)
        coVerify(exactly = 0) { unsaved.keep(any(), any()) }

        model.carryOn()
        assertEquals("Kept", requireNotNull(model.writing).title.text.toString())
        assertTrue(requireNotNull(model.writing).text.html.contains("data-picture-waiting"))
        assertEquals(pluralWords(R.plurals.write_pictures_removed, 1), model.state.value.removed)

        model.discard()
        coVerify { unsaved.clear("chapter-s1-new") }
    }
}
