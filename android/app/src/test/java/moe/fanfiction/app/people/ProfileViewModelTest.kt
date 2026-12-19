package moe.fanfiction.app.people

import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.map
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.ProfileRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.Audience
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.browse.StorySort
import moe.fanfiction.app.follow.FollowRepository
import moe.fanfiction.app.follow.FollowTools
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.settings.ListChoices
import moe.fanfiction.app.shelf.ShelfRepository
import moe.fanfiction.app.shelf.ShelfRequest
import moe.fanfiction.app.story.Placed
import moe.fanfiction.app.story.StoryRepository
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"

class ProfileViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val asked = mutableListOf<ShelfRequest>()
    private val sorts = mutableListOf<StorySort>()
    private val memberId = MutableStateFlow<String?>("me")
    private val people = mockk<PeopleRepository>()
    private val account = mockk<AccountRepository>()
    private val follows = mockk<FollowRepository>(relaxUnitFun = true)
    private val choices = mockk<ListChoices>(relaxUnitFun = true)
    private val audiences = mockk<Audiences>()
    private val shelf = mockk<ShelfRepository>()
    private val stories = mockk<StoryRepository>()

    private fun model(tab: String = ""): ProfileViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<ProfileRoute>() } returns ProfileRoute("wren", tab)

        return ProfileViewModel(saved, people, account, FollowTools(follows, account), choices, audiences, shelf, stories, ReportTools(people))
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { audiences.current } returns memberId.map { Audience(memberId = it) }
        every { account.reader } returns MutableStateFlow(Account.Guest)
        every { account.memberId } returns memberId
        coEvery { account.known() } returns Result.success(Account.Guest)
        every { choices.sortOf(any(), any(), any()) } answers { secondArg() }
        every { stories.placed } returns MutableSharedFlow<Placed>()
        every { follows.following(any()) } returns flowOf(false)
        coEvery { follows.refresh(any()) } returns Result.success(false)
        coEvery { people.profile("wren") } returns Result.success(ProfileDto(id = "wren-id", username = "wren"))
        coEvery { people.blocking("wren-id") } returns Result.success(false)
        coEvery { people.stories(capture(asked), capture(sorts)) } returns Result.success(Page(listOf(StoryDto("a", "A")), 1))
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `your own profile opens on the tab you chose, anyone else's on stories`() {
        val me = Account.Member(UserDto(id = "me", username = "Wren", private = PrivateDto(defaultProfileTab = "bookmarks")))

        assertEquals(ProfileTab.Bookmarks, openingTab(ProfileRoute("wren"), me))
        assertEquals(ProfileTab.Series, openingTab(ProfileRoute("wren", "series"), me))
        assertEquals(ProfileTab.Stories, openingTab(ProfileRoute("ink"), me))
        assertEquals(ProfileTab.Stories, openingTab(ProfileRoute("wren"), Account.Guest))
    }

    @Test
    fun `a tab asks for its list only when it is looked at`() {
        val model = model("bookmarks")

        assertEquals(ProfileTab.Bookmarks, model.firstTab)
        assertTrue(asked.isEmpty())

        model.stories.shown()
        model.stories.shown()

        assertEquals(listOf(ShelfRequest("wren", null, 20, 0)), asked)
    }

    @Test
    fun `another member can be followed and blocked, a guest and the owner cannot`() {
        assertTrue(model().state.value.follow != null)

        memberId.value = null
        assertNull(model().state.value.follow)

        memberId.value = "wren-id"
        val own = model().state.value
        assertNull(own.follow)
        assertTrue(own.mine)
        coVerify(exactly = 1) { people.blocking(any()) }
    }

    @Test
    fun `blocking reloads the profile and every list that was open`() {
        coEvery { people.block("wren-id", true) } returns Result.success(Unit)
        val model = model()
        model.stories.shown()
        coEvery { people.blocking("wren-id") } returns Result.success(true)
        coEvery { people.stories(any(), any()) } returns Result.success(Page(emptyList(), 0))

        model.block(true)

        assertTrue(model.state.value.blocking)
        assertTrue(model.stories.state.value.items.isEmpty())
        assertFalse(model.state.value.busy)
    }

    @Test
    fun `a block that failed says so and changes nothing`() {
        coEvery { people.block(any(), any()) } returns Result.failure(ApiError.Other(403, null, "cannot block staff members"))
        val model = model()

        model.block(true)

        assertEquals("cannot block staff members", model.state.value.actionProblem?.message)
        assertFalse(model.state.value.blocking)
    }

    @Test
    fun `the chosen order is remembered and loads the stories again`() {
        val model = model()
        model.stories.shown()

        model.sortBy(StorySort("updated"))

        assertEquals(StorySort("updated"), sorts.last())
        coVerify { choices.remember(any(), StorySort("updated")) }
    }

    @Test
    fun `a report is sent once and says whether it was new`() {
        coEvery { people.report(any()) } returns Result.success(false)
        val model = model()
        model.reporting.open(ReportTarget("user", "wren-id", "member"))

        model.reporting.send("Spam or advertising", "")

        assertEquals(false, model.reporting.state.value.sent)
        coVerify(exactly = 1) { people.report(any()) }
    }
}
