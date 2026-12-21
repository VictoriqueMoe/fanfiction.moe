package moe.fanfiction.app.browse

import io.mockk.coEvery
import io.mockk.every
import io.mockk.mockk
import io.mockk.verify
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.ReaderLanguages
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.StoryListDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.settings.ListChoices
import moe.fanfiction.app.story.Placed
import moe.fanfiction.app.story.StoryRepository
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class StoryBrowserTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val asked = mutableListOf<Map<String, String>>()
    private val reader = MutableStateFlow<Account>(Account.Guest)
    private val chosen = MutableStateFlow(emptyList<String>())
    private val placed = MutableSharedFlow<Placed>()
    private val stories = mockk<StoryRepository>()
    private val browse = mockk<BrowseRepository>()
    private val account = mockk<AccountRepository>()
    private val languages = mockk<ReaderLanguages>()
    private val choices = mockk<ListChoices>(relaxUnitFun = true)

    private fun member(settings: SettingsDto = SettingsDto()) =
        Account.Member(UserDto(id = "1", private = PrivateDto(dob = "1990-01-01", settings = settings)))

    private fun browser() = StoryBrowsing(stories, browse, account, Audiences(account, languages), choices)
        .of(CoroutineScope(Dispatchers.Main), mapOf("category" to "harbour"), "harbour")

    @Before
    fun setUp() {
        every { account.reader } returns reader
        coEvery { account.known() } answers { Result.success(reader.value) }
        every { languages.chosen } returns chosen
        every { choices.sortOf(any(), any(), any()) } returns StorySort()
        every { stories.placed } returns placed
        coEvery { stories.list(capture(asked), any(), any()) } returns Result.success(StoryListDto(listOf(StoryDto("a", "A")), total = 1, hiddenCount = 2))
        coEvery { browse.genres() } returns Result.success(listOf("Fantasy"))
        coEvery { browse.languages() } returns Result.success(emptyList())
        coEvery { browse.cast("harbour") } returns Result.success(emptyList())
    }

    @Test
    fun `stories are asked for once, with the reader's own rating and the hidden count`() {
        val browser = browser()

        assertEquals(listOf(mapOf("category" to "harbour", "rating" to GENERAL_TO_TEEN, "sort" to "updated", "hidden" to "1")), asked)
        assertEquals(2, browser.stories.value.hidden)
    }

    @Test
    fun `filters and sort go out together in one request`() {
        val browser = browser()

        browser.show(browser.state.value.filters.copy(length = "over-10k", genres = listOf("Fantasy")), StorySort("words", ascending = true))

        assertEquals(2, asked.size)
        assertEquals("over-10k", asked.last()["length"])
        assertEquals("asc", asked.last()["dir"])
        verify { choices.remember(any(), StorySort("words", ascending = true)) }
    }

    @Test
    fun `logging in moves the usual rating but keeps one picked by hand`() {
        val untouched = browser()
        val picked = browser()
        picked.show(picked.state.value.filters.copy(rating = "teen"), StorySort())

        reader.value = member()

        assertEquals(ALL_RATINGS, untouched.state.value.filters.rating)
        assertEquals("teen", picked.state.value.filters.rating)
    }

    @Test
    fun `changing a setting that hides nothing does not load the list again`() {
        reader.value = member()
        browser()

        reader.value = member(SettingsDto(colourScheme = "dark"))

        assertEquals(1, asked.size)
    }

    @Test
    fun `not knowing who is reading is shown as the problem it is`() {
        coEvery { account.known() } returns Result.failure(ApiError.Offline())

        val browser = browser()

        assertTrue(browser.stories.value.problem is ApiError.Offline)
        assertTrue(asked.isEmpty())
    }

    @Test
    fun `choices that could not be loaded are owned up to`() {
        coEvery { browse.genres() } returns Result.failure(ApiError.Offline())
        val browser = browser()

        browser.loadOptions()

        assertTrue(browser.state.value.options.problem is ApiError.Offline)
    }
}
