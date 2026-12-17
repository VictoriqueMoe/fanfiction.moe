package moe.fanfiction.app.home

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import java.time.LocalDate
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.inbox.InboxRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.ReaderLanguages
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.ReadingItemDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.story.StoryRepository
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class HomeViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val today = LocalDate.of(2026, 12, 16)
    private val reader = MutableStateFlow<Reader>(Reader.Unknown)
    private val chosen = MutableStateFlow(emptyList<String>())
    private val account = mockk<AccountRepository>()
    private val stories = mockk<StoryRepository>()
    private val inbox = mockk<InboxRepository>()
    private val languages = mockk<ReaderLanguages>()

    private fun story(id: String) = StoryDto(id = id, title = id)

    private fun member(dob: String = "1990-01-01") = Reader.Member(UserDto(id = "1", private = PrivateDto(dob = dob)))

    private fun model() = HomeViewModel(account, stories, inbox, languages)

    @Before
    fun setUp() {
        every { account.reader } returns reader
        coEvery { account.known() } answers { Result.success(reader.value) }
        every { languages.chosen } returns chosen
        coEvery { stories.recent(any()) } returns Result.success(listOf(story("a")))
        coEvery { stories.inProgress() } returns Result.success(List(5) { ReadingItemDto(story("r$it")) })
        coEvery { inbox.newestUnread() } returns Result.success(NotificationDto(id = 1, type = "mention"))
    }

    @Test
    fun `who sees every rating follows the site`() {
        assertEquals("general-teen", shownRatings(Reader.Guest, today))
        assertEquals("general-teen", shownRatings(member("2008-12-17"), today))
        assertEquals("all", shownRatings(member("2008-12-16"), today))
        assertEquals("all", shownRatings(member(""), today))
    }

    @Test
    fun `opening without a connection shows the problem, and trying again finds the member`() {
        coEvery { account.known() } returns Result.failure(ApiError.Offline())
        val model = model()

        assertTrue(model.state.value.problem is ApiError.Offline)
        coVerify(exactly = 0) { stories.recent(any()) }

        coEvery { account.known() } answers {
            reader.value = member()
            Result.success(reader.value)
        }
        model.load()

        assertNull(model.state.value.problem)
        assertEquals(3, model.state.value.reading.size)
        coVerify(exactly = 1) { stories.recent("all") }
    }

    @Test
    fun `a guest sees stories and nothing personal is asked for`() {
        reader.value = Reader.Guest
        val model = model()

        assertEquals(1, model.state.value.recent.size)
        assertNull(model.state.value.note)
        coVerify(exactly = 0) { stories.inProgress() }
    }

    @Test
    fun `a member sees up to three stories in progress and their newest notification`() {
        reader.value = member()
        val model = model()

        assertEquals(listOf("r0", "r1", "r2"), model.state.value.reading.map { it.fanfic.id })
        assertEquals(1L, model.state.value.note?.id)
    }

    @Test
    fun `closing a story takes it off the page and brings in the next one`() {
        reader.value = member()
        val model = model()
        coEvery { stories.forgetReading("r0") } returns Result.success(Unit)
        coEvery { stories.inProgress() } returns Result.success(List(4) { ReadingItemDto(story("r${it + 1}")) })

        model.close("r0")

        assertEquals(listOf("r1", "r2", "r3"), model.state.value.reading.map { it.fanfic.id })
        assertEquals(false, model.state.value.closing)
    }

    @Test
    fun `a closed story stays off the page when the list cannot be loaded again`() {
        reader.value = member()
        val model = model()
        coEvery { stories.forgetReading("r0") } returns Result.success(Unit)
        coEvery { stories.inProgress() } returns Result.failure(ApiError.Offline())

        model.close("r0")

        assertEquals(listOf("r1", "r2"), model.state.value.reading.map { it.fanfic.id })
    }

    @Test
    fun `a story that could not be closed stays and says why`() {
        reader.value = member()
        val model = model()
        coEvery { stories.forgetReading("r0") } returns Result.failure(ApiError.Offline())

        model.close("r0")

        assertEquals(listOf("r0", "r1", "r2"), model.state.value.reading.map { it.fanfic.id })
        assertTrue(model.state.value.closeProblem is ApiError.Offline)
        assertEquals(false, model.state.value.closing)
    }

    @Test
    fun `choosing languages loads the list again`() {
        reader.value = Reader.Guest
        model()

        chosen.value = listOf("ja")

        coVerify(exactly = 2) { stories.recent("general-teen") }
    }

    @Test
    fun `losing the connection keeps the stories already there`() {
        reader.value = Reader.Guest
        val model = model()
        coEvery { stories.recent(any()) } returns Result.failure(ApiError.Offline())

        model.load()

        assertEquals(1, model.state.value.recent.size)
        assertTrue(model.state.value.problem is ApiError.Offline)
    }
}
