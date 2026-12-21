package moe.fanfiction.app.shelf

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.flowOf
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.SiteVisits
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowRepository
import moe.fanfiction.app.follow.Followed
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.net.dto.BookmarkItemDto
import moe.fanfiction.app.net.dto.FollowedItemDto
import moe.fanfiction.app.net.dto.FollowedListDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.story.Placed
import moe.fanfiction.app.story.StoryRepository
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class ShelfViewModelsTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val asked = mutableListOf<ShelfRequest>()
    private val memberId = MutableStateFlow<String?>("1")
    private val account = mockk<AccountRepository>()
    private val stories = mockk<StoryRepository>()
    private val follows = mockk<FollowRepository>(relaxUnitFun = true)
    private val shelf = mockk<ShelfRepository>()
    private val changes = ShelfChanges()
    private val visits = SiteVisits()
    private val tools = ShelfTools(account, changes, shelf, visits)

    private fun item(id: String) = BookmarkItemDto(StoryDto(id, id), BookmarkDto(notes = "<p>$id</p>"))

    private fun bookmarks() = BookmarksViewModel(stories, tools)

    private fun ids(model: BookmarksViewModel) = model.list.state.value.items.map { it.fanfic.id }

    @Before
    fun setUp() {
        every { account.memberId } returns memberId
        coEvery { account.known() } returns Result.success(Account.Member(UserDto(id = "1", username = "wren")))
        every { stories.placed } returns MutableSharedFlow<Placed>()
        coEvery { shelf.bookmarks(capture(asked)) } returns Result.success(Page(listOf(item("a"), item("b")), 2))
    }

    @Test
    fun `a tab asks for nothing until it is looked at, and only again when something changed`() {
        val model = bookmarks()
        assertTrue(asked.isEmpty())

        model.list.shown()
        model.list.shown()
        assertEquals(listOf(ShelfRequest("wren", null, 20, 0)), asked)

        changes.changed(ShelfPart.Reading)
        model.list.shown()
        assertEquals(1, asked.size)

        changes.changed(ShelfPart.Bookmarks)
        model.list.shown()
        assertEquals(2, asked.size)
    }

    @Test
    fun `coming back from the website loads the tab again, and coming back from elsewhere does not`() {
        val model = bookmarks()
        model.list.shown()

        visits.returned()
        model.list.shown()
        assertEquals(1, asked.size)

        visits.opened()
        visits.returned()
        model.list.shown()
        assertEquals(2, asked.size)
    }

    @Test
    fun `a reload that failed is what trying again repeats`() {
        val model = bookmarks()
        model.list.shown()
        coEvery { shelf.bookmarks(any()) } returns Result.failure(ApiError.Offline())
        model.list.refresh()
        assertEquals(listOf("a", "b"), ids(model))

        coEvery { shelf.bookmarks(capture(asked)) } returns Result.success(Page(listOf(item("c")), 1))
        model.list.list.retry()

        assertEquals(0, asked.last().offset)
        assertEquals(listOf("c"), ids(model))
    }

    @Test
    fun `the sheet stays until a save is answered`() {
        val answer = CompletableDeferred<Result<Unit>>()
        coEvery { stories.saveBookmark("a", any()) } coAnswers { answer.await() }
        val model = bookmarks()
        model.bookmarking.open(BookmarkTarget("a", "a", null))
        model.bookmarking.save(BookmarkDto())

        model.bookmarking.close()
        assertEquals("a", model.bookmarking.state.value.open?.storyId)

        answer.complete(Result.success(Unit))
        assertNull(model.bookmarking.state.value.open)
    }

    @Test
    fun `finding out who is reading while a tab is open does not leave it empty`() {
        memberId.value = null
        val model = bookmarks()
        model.list.shown()

        memberId.value = "1"

        assertEquals(listOf("a", "b"), ids(model))
    }

    @Test
    fun `logging out empties the shelf`() {
        val model = bookmarks()
        model.list.shown()

        memberId.value = null

        assertTrue(ids(model).isEmpty())
    }

    @Test
    fun `a bookmark edited here changes in place without loading the list again`() {
        coEvery { stories.saveBookmark("a", any()) } answers {
            changes.changed(ShelfPart.Bookmarks)
            Result.success(Unit)
        }
        val model = bookmarks()
        model.list.shown()

        model.bookmarking.open(BookmarkTarget("a", "a", item("a").bookmark))
        model.bookmarking.save(BookmarkDto(notes = "<p>new</p>"))
        model.list.shown()

        assertEquals("<p>new</p>", model.list.state.value.items.first().bookmark.notes)
        assertNull(model.bookmarking.state.value.open)
        assertEquals(1, asked.size)
    }

    @Test
    fun `a removed bookmark leaves the list and its count`() {
        coEvery { stories.removeBookmark("a") } returns Result.success(Unit)
        val model = bookmarks()
        model.list.shown()

        model.bookmarking.open(BookmarkTarget("a", "a", item("a").bookmark))
        model.bookmarking.remove()

        assertEquals(listOf("b"), ids(model))
        assertEquals(1, model.list.state.value.total)
    }

    @Test
    fun `a note that could not be saved stays open to try again`() {
        coEvery { stories.saveBookmark(any(), any()) } returns Result.failure(ApiError.Offline())
        val model = bookmarks()
        model.bookmarking.open(BookmarkTarget("a", "a", null))

        model.bookmarking.save(BookmarkDto(notes = "<p>long note</p>"))

        assertEquals("a", model.bookmarking.state.value.open?.storyId)
        assertTrue(model.bookmarking.state.value.problem is ApiError.Offline)
    }

    @Test
    fun `unfollowing keeps the row to follow again, and the counts follow`() {
        coEvery { shelf.followed(any(), any()) } returns
            Result.success(FollowedListDto(listOf(FollowedItemDto("fandom", "x", "Harbour")), mapOf("fandom" to 1), total = 1))
        every { follows.following(any()) } returns flowOf(true)
        coEvery { follows.change(any(), any()) } returns Result.success(Unit)
        val model = FollowingViewModel(follows, tools)
        model.show(FollowKind.Fandom)

        model.toggle("x", follow = false)

        assertEquals(mapOf("fandom" to 0), model.state.value.counts)
        assertEquals(0, model.list.state.value.total)
        assertEquals(1, model.list.state.value.items.size)
        coVerify { follows.change(Followed(FollowKind.Fandom, "x"), false) }
    }

    @Test
    fun `who can see a bookmark survives being saved`() {
        for (choice in SeenBy.entries) {
            assertEquals(choice, seenBy(bookmarkOf("", choice)))
        }
    }
}
