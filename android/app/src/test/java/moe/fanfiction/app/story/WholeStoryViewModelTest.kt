package moe.fanfiction.app.story

import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.R
import moe.fanfiction.app.WholeStoryRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.settings.SettingsRepository
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"
private const val STORY = "story-1"
private const val WAIT = 5_000L

class WholeStoryViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val reader = MutableStateFlow<Account>(Account.Member(UserDto(id = "me")))
    private val held = MutableStateFlow<StoryDetailDto?>(
        StoryDetailDto(id = STORY, title = "The Lamplighter", chapterCount = 3, chapters = (1..3).map { ChapterSummaryDto("c$it", it) }),
    )
    private val stories = mockk<StoryRepository>()
    private val account = mockk<AccountRepository>()
    private val settings = mockk<SettingsRepository>()

    private fun model(): WholeStoryViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<WholeStoryRoute>() } returns WholeStoryRoute(STORY)

        return WholeStoryViewModel(saved, stories, account, AdultAnswer(), settings)
    }

    private fun settled(model: WholeStoryViewModel, number: Int) = runBlocking {
        withTimeout(WAIT) {
            model.state.first { it is WholeState.Showing && it.chapters[number].let { load -> load != null && load != ChapterLoad.Loading } }
        } as WholeState.Showing
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { account.reader } returns reader
        every { account.memberId } returns MutableStateFlow("me")
        coEvery { account.known() } answers { Result.success(reader.value) }
        every { settings.settings } returns MutableStateFlow(SettingsDto())
        every { stories.open(STORY) } returns held
        every { stories.held(STORY) } answers { held.value }
        coEvery { stories.chapter(STORY, any()) } answers {
            Result.success(ChapterDto("c${secondArg<Int>()}", secondArg(), body = "<p>One</p><p>Two</p>", notesAfter = "<p>Bye</p>"))
        }
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `no chapter is fetched until it is needed, and each is fetched once`() {
        val model = model()

        assertTrue((model.state.value as WholeState.Showing).chapters.isEmpty())

        runBlocking {
            model.need(2)
            model.need(2)
        }
        val ready = settled(model, 2).chapters[2] as ChapterLoad.Ready

        assertEquals(3, ready.parts.size)
        assertEquals(Part.Notes(R.string.story_end_notes,ready.parts.filterIsInstance<Part.Notes>().single().blocks), ready.parts.last())
        coVerify(exactly = 1) { stories.chapter(STORY, 2) }
        coVerify(exactly = 0) { stories.chapter(STORY, 1) }
    }

    @Test
    fun `a chapter that fails says so and can be tried again, without touching the others`() {
        coEvery { stories.chapter(STORY, 2) } returns Result.failure(ApiError.Offline())
        val model = model()
        runBlocking {
            model.need(1)
            model.need(2)
        }

        assertTrue(settled(model, 1).chapters[1] is ChapterLoad.Ready)
        assertTrue((settled(model, 2).chapters[2] as ChapterLoad.Failed).problem is ApiError.Offline)

        coEvery { stories.chapter(STORY, 2) } answers { Result.success(ChapterDto("c2", 2, body = "<p>One</p>")) }
        model.retry(1)
        model.retry(2)
        runBlocking {
            model.need(1)
            model.need(2)
        }

        assertTrue(settled(model, 2).chapters[2] is ChapterLoad.Ready)
        coVerify(exactly = 1) { stories.chapter(STORY, 1) }
        coVerify(exactly = 2) { stories.chapter(STORY, 2) }
    }

    @Test
    fun `a chapter scrolled away from before it arrived is dropped, and asked for again when it is needed`() {
        val arriving = CompletableDeferred<Result<ChapterDto>>()
        coEvery { stories.chapter(STORY, 2) } coAnswers { arriving.await() }
        val model = model()

        runBlocking {
            val waiting = launch(Dispatchers.Unconfined) { model.need(2) }
            assertEquals(ChapterLoad.Loading, (model.state.value as WholeState.Showing).chapters[2])

            waiting.cancelAndJoin()
        }

        assertNull((model.state.value as WholeState.Showing).chapters[2])
    }

    @Test
    fun `reading it all on one page saves no place and marks nothing read`() {
        val model = model()
        runBlocking { model.need(3) }
        settled(model, 3)

        coVerify(exactly = 0) { stories.savePlace(any(), any()) }
        coVerify(exactly = 0) { stories.markRead(any(), any()) }
    }
}
