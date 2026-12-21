package moe.fanfiction.app.write

import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.flowOf
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.settings.SettingsRepository
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.StoryFormRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.SiteInfoDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.world.WorldWriting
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

@OptIn(ExperimentalCoroutinesApi::class)
class StoryFormViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val write = mockk<WriteRepository>()
    private val stories = mockk<StoryRepository>()
    private val site = mockk<SiteRepository>()
    private val account = mockk<AccountRepository>()
    private val unsaved = mockk<UnsavedStore>(relaxUnitFun = true)
    private val live = mockk<LiveConnection>()
    private val settings = mockk<SettingsRepository>()
    private val world = mockk<WorldWriting>()
    private val wren = UserDto(id = "1", username = "wren")
    private val draft = StoryDetailDto(id = "s1", title = "Lamplighter", author = wren, status = "draft", canEdit = true, editedAt = "2026-12-01T10:00:00Z")

    private fun model(storyId: String = ""): StoryFormViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<StoryFormRoute>() } returns StoryFormRoute(storyId)

        return StoryFormViewModel(saved, write, stories, site, account, unsaved, mockk<PictureFiles>(), settings, live, world)
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        coEvery { account.known() } returns Result.success(Account.Member(wren))
        every { site.info } returns MutableStateFlow(SiteInfoDto())
        every { account.memberId } returns MutableStateFlow("1")
        every { world.changed } returns MutableSharedFlow()
        every { settings.settings } returns flowOf(SettingsDto())
        coEvery { site.languages() } returns Result.success(listOf(LanguageDto("en", "English")))
        every { live.fandomCharacters } returns MutableSharedFlow<String>()
        every { live.notifications } returns MutableSharedFlow<NotificationDto>()
        coEvery { write.kinds() } returns Result.success(emptyList())
        coEvery { write.genres() } returns Result.success(emptyList())
        coEvery { write.universes() } returns Result.success(emptyList())
        coEvery { write.pendingCharacters(any()) } returns Result.success(emptyList())
        coEvery { write.ownCharacters() } returns Result.success(emptyList())
        coEvery { stories.story("s1") } returns Result.success(draft)
        coEvery { unsaved.read(any()) } returns null
        coEvery { unsaved.keep(any(), any()) } returns Result.success(Unit)
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `a new story saved once is updated, not made again, when its cover failed and it is saved a second time`() {
        coEvery { write.save(null, any(), any(), any()) } returns Result.success(Saved("s9", ApiError.Offline(), draft.copy(id = "s9")))
        coEvery { write.save("s9", any(), any(), any()) } returns Result.success(Saved("s9"))
        val model = model()

        model.submit("draft")
        model.submit("draft")

        coVerify(exactly = 1) { write.save(null, any(), any(), any()) }
        coVerify(exactly = 1) { write.save("s9", any(), any(), any()) }
    }

    @Test
    fun `a draft that has been posted no longer offers to be saved as a draft`() {
        coEvery { write.save("s1", any(), "published", any()) } returns Result.success(Saved("s1", ApiError.Offline(), draft.copy(status = "published")))
        val model = model("s1")

        assertTrue(model.state.value.draft)
        model.submit("published")

        assertFalse(model.state.value.draft)
    }

    @Test
    fun `a new universe is started once, and a second try after the story fails uses the one already started`() {
        coEvery { write.startUniverse("Ashfall") } returns Result.success(FandomDto(id = "u1", name = "Ashfall", kind = UNIVERSE))
        coEvery { write.fandom("u1") } returns Result.success(FandomDto(id = "u1", name = "Ashfall", kind = UNIVERSE))
        coEvery { write.cast(any()) } returns Result.success(emptyList())
        coEvery { write.save(null, any(), any(), any()) } returns Result.failure(ApiError.Offline())
        val model = model()
        model.change { copy(kind = ORIGINAL, universe = PickedCategory(NEW_UNIVERSE, "Ashfall", UNIVERSE)) }

        model.submit("draft")
        model.submit("draft")

        coVerify(exactly = 1) { write.startUniverse("Ashfall") }
        assertEquals("u1", model.state.value.form.universe?.id)
        assertEquals(listOf("u1"), model.state.value.universes.map { it.id })
    }

    @Test
    fun `writing kept on the phone is not written over while the offer to carry on is unanswered`() = runTest {
        val kept = KeptStory("2026-12-01T10:00:00Z", StoryForm(title = "Kept title"))
        coEvery { unsaved.read("story-s1") } returns Unsaved("2026-12-02T09:00:00Z", siteJson.encodeToString(kept))
        val model = model("s1")

        model.change { copy(title = "Typed over") }
        advanceTimeBy(PAUSE)
        coVerify(exactly = 0) { unsaved.keep(any(), any()) }

        model.carryOn()
        assertEquals("Kept title", model.state.value.form.title)
        model.change { copy(title = "Kept title, more") }
        advanceTimeBy(PAUSE)
        coVerify(exactly = 1) { unsaved.keep("story-s1", any()) }
    }

    @Test
    fun `the offer says when the story changed after the writing was kept, and unreadable writing is removed with a word`() {
        val older = KeptStory("2026-11-01T10:00:00Z", StoryForm(title = "Old"))
        coEvery { unsaved.read("story-s1") } returns Unsaved("2026-11-02T09:00:00Z", siteJson.encodeToString(older))
        assertEquals(
            words(R.string.write_kept_changed_since, words(R.string.write_kept_from, shortDay("2026-11-02T09:00:00Z")), words(R.string.write_what_story)),
            model("s1").state.value.kept,
        )

        coEvery { unsaved.read("story-s1") } returns Unsaved("2026-11-02T09:00:00Z", "{not json")
        assertEquals(words(R.string.write_kept_unreadable), model("s1").state.value.kept)
        assertEquals("The unsaved changes kept on this phone could not be read, so they were removed.", english(model("s1").state.value.kept))
        coVerify { unsaved.clear("story-s1") }
    }

    @Test
    fun `a story you may not edit is refused, a guest is told to log in, and a list that fails to load is a problem to retry`() {
        coEvery { stories.story("s1") } returns Result.success(draft.copy(canEdit = false))
        assertTrue(model("s1").state.value.denied)

        coEvery { account.known() } returns Result.success(Account.Guest)
        assertTrue(model().state.value.problem is ApiError.SignedOut)

        coEvery { account.known() } returns Result.success(Account.Member(wren))
        coEvery { write.genres() } returns Result.failure(ApiError.Offline())
        val failed = model().state.value
        assertTrue(failed.problem is ApiError.Offline)
        assertFalse(failed.loaded)
        assertNull(failed.saved)
    }
}
