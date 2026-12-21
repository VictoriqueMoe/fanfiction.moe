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
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.english
import moe.fanfiction.app.ProfileRoute
import moe.fanfiction.app.R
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
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.world.WorldWriting
import moe.fanfiction.app.write.WriteRepository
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
    private val profileChanged = MutableSharedFlow<Unit>()
    private val deleted = MutableSharedFlow<String>()
    private val people = mockk<PeopleRepository>()
    private val account = mockk<AccountRepository>()
    private val follows = mockk<FollowRepository>(relaxUnitFun = true)
    private val choices = mockk<ListChoices>(relaxUnitFun = true)
    private val audiences = mockk<Audiences>()
    private val shelf = mockk<ShelfRepository>()
    private val stories = mockk<StoryRepository>()
    private val write = mockk<WriteRepository>()
    private val world = mockk<WorldWriting>()

    private fun model(tab: String = ""): ProfileViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<ProfileRoute>() } returns ProfileRoute("wren", tab)

        return ProfileViewModel(saved, people, account, FollowTools(follows, account), choices, audiences, shelf, stories, ReportTools(people), write, world)
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { audiences.current } returns memberId.map { Audience(memberId = it) }
        every { account.reader } returns MutableStateFlow(Account.Guest)
        every { account.memberId } returns memberId
        every { account.profileChanged } returns profileChanged
        coEvery { account.known() } returns Result.success(Account.Guest)
        every { choices.sortOf(any(), any(), any()) } answers { secondArg() }
        every { stories.placed } returns MutableSharedFlow<Placed>()
        every { write.deleted } returns deleted
        every { world.changed } returns MutableSharedFlow<String>()
        every { write.saved } returns MutableSharedFlow<String>()
        every { write.seriesChanged } returns MutableSharedFlow<String>()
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
    fun `your own profile is read again after you edit it, and nobody else's is`() = runTest {
        memberId.value = "wren-id"
        val mine = model()

        profileChanged.emit(Unit)
        coVerify(exactly = 2) { people.profile("wren") }

        memberId.value = "me"
        profileChanged.emit(Unit)
        coVerify(exactly = 3) { people.profile("wren") }
        assertEquals(false, mine.state.value.mine)
    }

    @Test
    fun `a story is moved to the place asked for, and the list is only arrangeable in the writer's own order with no search`() {
        val three = listOf(StoryDto("a", "A"), StoryDto("b", "B"), StoryDto("c", "C"))

        assertEquals(listOf("c", "a", "b"), placedAt(three, "c", 1).map { it.id })
        assertEquals(listOf("b", "c", "a"), placedAt(three, "a", 3).map { it.id })
        assertEquals(three, placedAt(three, "missing", 1))
        assertTrue(canArrange(mine = true, StorySort("profile"), ""))
        assertFalse(canArrange(mine = false, StorySort("profile"), ""))
        assertFalse(canArrange(mine = true, StorySort("updated"), ""))
        assertFalse(canArrange(mine = true, StorySort("profile", ascending = true), ""))
        assertFalse(canArrange(mine = true, StorySort("profile"), "wren"))
    }

    @Test
    fun `moving a story tells the site its new place and says where it went, or that it could not be moved`() {
        coEvery { people.stories(any(), any()) } returns Result.success(Page(listOf(StoryDto("a", "A"), StoryDto("b", "B")), 2))
        coEvery { write.place("b", 1) } returns Result.success(Unit)
        coEvery { write.place("b", 2) } returns Result.failure(ApiError.Offline())
        val model = model()
        model.stories.shown()

        model.move(StoryDto("b", "B"), 0)
        assertEquals(listOf("b", "a"), model.stories.state.value.items.map { it.id })
        assertEquals(words(R.string.people_moved_to, "B", 1, 2), model.state.value.arranged)
        assertEquals("Moved “B” to position 1 of 2.", english(model.state.value.arranged))

        model.move(StoryDto("b", "B"), 2)
        assertEquals(listOf("b", "a"), model.stories.state.value.items.map { it.id })
        assertTrue(model.state.value.arrangeFailed)
        assertEquals(words(R.string.people_not_moved), model.state.value.arranged)
        assertEquals("The story could not be moved.", english(model.state.value.arranged))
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
        model.reporting.open(ReportTarget("user", "wren-id", R.string.people_what_member))

        model.reporting.send("Spam or advertising", "")

        assertEquals(false, model.reporting.state.value.sent)
        coVerify(exactly = 1) { people.report(any()) }
    }
}
