package moe.fanfiction.app.story

import androidx.compose.ui.graphics.ImageBitmap
import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import moe.fanfiction.app.ChapterRoute
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.settings.SettingsRepository
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"
private const val STORY = "story-1"
private const val WAIT = 5_000L

class ReaderViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val reader = MutableStateFlow<Account>(Account.Member(UserDto(id = "me")))
    private val memberId = MutableStateFlow<String?>("me")
    private val held = MutableStateFlow<StoryDetailDto?>(story())
    private val stories = mockk<StoryRepository>()
    private val account = mockk<AccountRepository>()
    private val settings = mockk<SettingsRepository>()
    private val handoff = TurnHandoff()

    private fun story(rating: String = "general", readThrough: Int = 1) = StoryDetailDto(
        id = STORY,
        title = "The Lamplighter",
        rating = rating,
        chapterCount = 3,
        readThrough = readThrough,
        chapters = (1..3).map { ChapterSummaryDto("c$it", it) },
    )

    private fun chapter(number: Int) =
        ChapterDto("c$number", number, body = "<p>Chapter $number</p>", notesBefore = "<p>Hello</p>", hasPrev = number > 1, hasNext = number < 3)

    private fun model(number: Int = 2, fromEnd: Boolean = false): ReaderViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<ChapterRoute>() } returns ChapterRoute(STORY, number, fromEnd)

        return ReaderViewModel(saved, stories, account, AdultAnswer(), settings, handoff, ReportTools(mockk()))
    }

    private fun opened(model: ReaderViewModel) = runBlocking {
        withTimeout(WAIT) { model.state.first { it is ReaderState.Showing && it.open != null } } as ReaderState.Showing
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { account.reader } returns reader
        every { account.memberId } returns memberId
        coEvery { account.known() } answers { Result.success(reader.value) }
        every { settings.settings } returns MutableStateFlow(SettingsDto())
        every { stories.open(STORY) } returns held
        every { stories.held(STORY) } answers { held.value }
        every { stories.keptChapter(STORY, any()) } returns null
        coEvery { stories.chapter(STORY, any()) } answers { Result.success(chapter(secondArg())) }
        coEvery { stories.savePlace(STORY, any()) } returns Result.success(ReadingStateDto())
        coEvery { stories.markRead(STORY, any()) } returns Result.success(ReadingStateDto())
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `a chapter opens with its notes and text, saves the member's place, and loads the chapters either side`() {
        val showing = opened(model())

        assertEquals("c2", showing.open?.chapter?.id)
        assertEquals(1, showing.open?.before?.size)
        assertEquals(1, showing.open?.body?.size)
        assertEquals("me", showing.memberId)
        coVerify(timeout = WAIT) { stories.savePlace(STORY, 2) }
        coVerify(timeout = WAIT) { stories.chapter(STORY, 3) }
        coVerify(timeout = WAIT) { stories.chapter(STORY, 1) }
    }

    @Test
    fun `a guest's place is not saved`() {
        reader.value = Account.Guest
        memberId.value = null

        assertNull(opened(model()).memberId)
        coVerify(timeout = WAIT) { stories.chapter(STORY, 1) }
        coVerify(exactly = 0) { stories.savePlace(any(), any()) }
    }

    @Test
    fun `the last chapter has nothing after it to load`() {
        opened(model(3))

        coVerify(timeout = WAIT) { stories.chapter(STORY, 2) }
        coVerify(exactly = 0) { stories.chapter(STORY, 4) }
    }

    @Test
    fun `the page shows the story while its chapter is still on the way`() {
        val arriving = CompletableDeferred<Result<ChapterDto>>()
        coEvery { stories.chapter(STORY, 2) } coAnswers { arriving.await() }
        val model = model()

        val waiting = model.state.value as ReaderState.Showing
        assertEquals(2, waiting.number)
        assertNull(waiting.open)

        arriving.complete(Result.success(chapter(2)))

        assertEquals("c2", opened(model).open?.chapter?.id)
    }

    @Test
    fun `a chapter that cannot be loaded says so, and trying again loads it`() {
        coEvery { stories.chapter(STORY, 2) } returns Result.failure(ApiError.Offline())
        val model = model()

        assertTrue((model.state.value as ReaderState.Failed).problem is ApiError.Offline)

        coEvery { stories.chapter(STORY, 2) } returns Result.success(chapter(2))
        model.load()

        assertEquals("c2", opened(model).open?.chapter?.id)
    }

    @Test
    fun `reaching the end marks the chapter read once`() {
        val model = model()
        opened(model)

        model.reachedEnd()
        model.reachedEnd()

        coVerify(exactly = 1, timeout = WAIT) { stories.markRead(STORY, 2) }
    }

    @Test
    fun `a chapter already read, or read by a guest, is not marked again`() {
        held.value = story(readThrough = 2)
        val read = model()
        opened(read)
        read.reachedEnd()

        held.value = story()
        reader.value = Account.Guest
        memberId.value = null
        val guest = model()
        opened(guest)
        guest.reachedEnd()

        coVerify(exactly = 0) { stories.markRead(any(), any()) }
    }

    @Test
    fun `the page turned away from is handed to the chapter it turns to, once`() {
        val page = mockk<ImageBitmap>()

        model(2).leave(page, forward = true)
        val next = model(3)

        assertEquals(Entrance(STORY, 3, page, forward = true), next.entering())
        assertNull(next.entering())
    }

    @Test
    fun `turning back opens the chapter before from its end, and no other chapter takes the page`() {
        val page = mockk<ImageBitmap>()

        model(2).leave(page, forward = false)

        assertNull(model(3).entering())
        assertNull(model(1, fromEnd = true).entering())
    }

    @Test
    fun `a chapter reached by turning back starts at its end, until the reader has a place of their own`() {
        val model = model(1, fromEnd = true)
        assertTrue(model.startsAtEnd)

        model.placed()

        assertFalse(model.startsAtEnd)
        assertFalse(model(1).startsAtEnd)
    }

    @Test
    fun `a chapter loaded ahead shows at once, then the site's newer text replaces it`() {
        val arriving = CompletableDeferred<Result<ChapterDto>>()
        every { stories.keptChapter(STORY, 2) } returns chapter(2)
        coEvery { stories.chapter(STORY, 2) } coAnswers { arriving.await() }
        val model = model()

        assertEquals("", opened(model).open?.chapter?.title)

        arriving.complete(Result.success(chapter(2).copy(title = "Edited")))

        val edited = runBlocking {
            withTimeout(WAIT) { model.state.first { it is ReaderState.Showing && it.open?.chapter?.title == "Edited" } }
        }
        assertTrue(edited is ReaderState.Showing)
    }

    @Test
    fun `a chapter loaded ahead stays readable with no connection, and its neighbours are not asked for twice`() {
        every { stories.keptChapter(STORY, any()) } answers { chapter(secondArg()) }
        coEvery { stories.chapter(STORY, 2) } returns Result.failure(ApiError.Offline())

        assertEquals("c2", opened(model()).open?.chapter?.id)

        every { stories.keptChapter(STORY, any()) } answers { chapter(secondArg()) }
        coEvery { stories.chapter(STORY, 2) } answers { Result.success(chapter(2)) }
        opened(model())

        coVerify(timeout = WAIT) { stories.savePlace(STORY, 2) }
        coVerify(exactly = 0) { stories.chapter(STORY, 1) }
        coVerify(exactly = 0) { stories.chapter(STORY, 3) }
    }

    @Test
    fun `a chapter loaded ahead that the writer has since deleted says it is gone`() {
        every { stories.keptChapter(STORY, 2) } returns chapter(2)
        coEvery { stories.chapter(STORY, 2) } returns Result.failure(ApiError.NotFound())
        val model = model()

        val failed = runBlocking { withTimeout(WAIT) { model.state.first { it is ReaderState.Failed } } }

        assertTrue((failed as ReaderState.Failed).problem is ApiError.NotFound)
    }

    @Test
    fun `a change to how it reads is saved, and a failure to save is kept to show`() {
        val model = model()
        coEvery { settings.change(SettingsDto(readerSize = "large")) } returns Result.failure(ApiError.Offline())
        coEvery { settings.change(SettingsDto(readerLayout = SCROLL)) } returns Result.success(Unit)

        model.choose(SettingsDto(readerSize = "large"))
        assertNotNull(model.unsaved.value)

        model.choose(SettingsDto(readerLayout = SCROLL))
        assertNull(model.unsaved.value)
    }

    @Test
    fun `a guest is asked before an adult story's chapter is shown`() {
        held.value = story(rating = "explicit")
        reader.value = Account.Guest
        memberId.value = null
        val model = model()

        assertEquals(ReaderState.AskAdult("explicit"), model.state.value)

        model.answerAdult()

        assertEquals("c2", opened(model).open?.chapter?.id)
    }
}
