package moe.fanfiction.app.search

import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.flowOf
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.Audience
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.FacetsDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.StoryListDto
import moe.fanfiction.app.story.StoryRepository
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"

class SearchViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val asked = mutableListOf<Map<String, String>>()
    private val browse = mockk<BrowseRepository>()
    private val stories = mockk<StoryRepository>()
    private val account = mockk<AccountRepository>()
    private val audiences = mockk<Audiences>()

    private fun model(route: SearchRoute = SearchRoute()): SearchViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<SearchRoute>() } returns route

        return SearchViewModel(saved, browse, stories, account, audiences)
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { audiences.current } returns flowOf(Audience())
        coEvery { account.known() } returns Result.success(Account.Guest)
        coEvery { browse.languages() } returns Result.success(emptyList())
        coEvery { browse.suggestions(any()) } returns Result.success(listOf(SearchResultDto("fandom", "1", title = "Lampwick")))
        coEvery { browse.places(any()) } returns Result.success(listOf(SearchResultDto("user", "2", title = "lamp_demo")))
        every { stories.placed } returns MutableSharedFlow()
        coEvery { stories.list(capture(asked), any(), any()) } returns
            Result.success(StoryListDto(listOf(StoryDto("a", "A")), total = 1, facets = FacetsDto(genre = mapOf("Fantasy" to 1))))
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `opening search asks for nothing until there is something to look for`() {
        val model = model()

        model.type("l")

        assertTrue(model.state.value.typing)
        assertTrue(asked.isEmpty())
        coVerify(exactly = 0) { browse.suggestions(any()) }
    }

    @Test
    fun `a search shows its stories, its counts and the places it names`() {
        val model = model()
        model.type("lamp")

        model.ask(SearchRoute(q = "lamp"))

        assertFalse(model.state.value.typing)
        assertTrue(model.state.value.suggestions.isEmpty())
        assertEquals(mapOf("Fantasy" to 1), model.state.value.facets.genre)
        assertEquals("lamp_demo", model.state.value.places.single().title)
    }

    @Test
    fun `typing over a result goes back to suggestions, and the same words bring the result back`() {
        val model = model(SearchRoute(q = "lamp"))

        model.type("lampw")
        assertTrue(model.state.value.typing)
        assertEquals("Lampwick", model.state.value.suggestions.single().title)

        model.type("lamp")
        assertFalse(model.state.value.typing)
        assertEquals(1, asked.size)
    }

    @Test
    fun `a link to a tag opens on its stories`() {
        model(SearchRoute(tag = "slow burn"))

        assertEquals("slow burn", asked.single()["tag"])
        coVerify(exactly = 0) { browse.places(any()) }
    }

    @Test
    fun `suggestions that fail say so`() {
        coEvery { browse.suggestions(any()) } returns Result.failure(ApiError.Offline())
        val model = model()

        model.type("lamp")

        assertTrue(model.state.value.problem is ApiError.Offline)
    }
}
