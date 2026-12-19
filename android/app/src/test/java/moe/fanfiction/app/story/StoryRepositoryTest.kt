package moe.fanfiction.app.story

import io.mockk.coEvery
import io.mockk.coJustRun
import io.mockk.coVerify
import io.mockk.mockk
import java.io.IOException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.account.CurrentReader
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response

class StoryRepositoryTest {
    private val api = mockk<StoryApi>()
    private val shelf = ShelfChanges()
    private val current = CurrentReader()
    private val stories = StoryRepository(api, SiteCalls(mockk(), current), current, shelf)

    @Before
    fun setUp() {
        coEvery { api.story(any()) } answers {
            StoryDetailDto(id = firstArg(), title = "Story ${firstArg<String>()}", kudosCount = 4, bookmarkCount = 2)
        }
        coJustRun { api.giveKudos(any()) }
        coJustRun { api.takeBackKudos(any()) }
        coJustRun { api.saveBookmark(any(), any()) }
        coJustRun { api.removeBookmark(any()) }
    }

    @Test
    fun `opening a second story leaves the first one there to go back to`() = runTest {
        stories.story("a")
        stories.story("b")

        assertEquals("Story a", stories.open("a").first()?.title)
        assertEquals("Story b", stories.open("b").first()?.title)
    }

    @Test
    fun `the next person to log in never sees the last one's copy of a story`() = runTest {
        current.reader.value = Reader.Member(UserDto(id = "1"))
        stories.story("a")
        stories.saveBookmark("a", BookmarkDto(notes = "<p>private</p>"))

        current.reader.value = Reader.Member(UserDto(id = "2"))

        assertNull(stories.held("a"))
        assertNull(stories.open("a").first())
    }

    @Test
    fun `saving a place changes only that story`() = runTest {
        stories.story("a")
        stories.story("b")
        coEvery { api.savePlace("a", PlaceDto(4)) } returns ReadingStateDto(chapterNumber = 4, readThrough = 3)

        stories.savePlace("a", 4)

        assertEquals(4, stories.held("a")?.readingProgress)
        assertEquals(3, stories.held("a")?.readThrough)
        assertEquals(0, stories.held("b")?.readingProgress)
        assertEquals(1, shelf.version(ShelfPart.Reading))
    }

    @Test
    fun `a place saved in a story that is not open opens nothing`() = runTest {
        coEvery { api.savePlace("c", PlaceDto(1)) } returns ReadingStateDto(chapterNumber = 1)

        stories.savePlace("c", 1)

        assertNull(stories.held("c"))
    }

    @OptIn(ExperimentalCoroutinesApi::class)
    @Test
    fun `lists hear about a new place and mark that story`() = runTest(UnconfinedTestDispatcher()) {
        val place = ReadingStateDto(chapterNumber = 2, readThrough = 1)
        var list = listOf(StoryDto("a", "A"), StoryDto("b", "B"))
        coEvery { api.savePlace("a", PlaceDto(2)) } returns place
        val listening = launch { stories.placed.collect { list = withPlace(list, it) } }

        stories.savePlace("a", 2)
        listening.cancel()

        assertEquals(listOf(place, null), list.map { it.viewerReading })
    }

    @Test
    fun `kudos are counted once however often they are sent`() = runTest {
        stories.story("a")

        stories.leaveKudos("a", leave = true)
        stories.leaveKudos("a", leave = true)
        assertEquals(5, stories.held("a")?.kudosCount)

        stories.leaveKudos("a", leave = false)
        assertEquals(4, stories.held("a")?.kudosCount)
    }

    @Test
    fun `kudos that could not be sent change nothing`() = runTest {
        stories.story("a")
        coEvery { api.giveKudos("a") } throws IOException()

        assertTrue(stories.leaveKudos("a", leave = true).isFailure)
        assertEquals(4, stories.held("a")?.kudosCount)
        assertEquals(false, stories.held("a")?.viewerKudos)
    }

    @Test
    fun `editing a bookmark does not count it twice`() = runTest {
        stories.story("a")

        stories.saveBookmark("a", BookmarkDto(notes = "<p>one</p>"))
        stories.saveBookmark("a", BookmarkDto(notes = "<p>two</p>"))

        assertEquals(3, stories.held("a")?.bookmarkCount)
        assertEquals("<p>two</p>", stories.held("a")?.viewerBookmark?.notes)
        assertEquals(2, shelf.version(ShelfPart.Bookmarks))
    }

    @Test
    fun `a new or deleted comment changes the story's count, and its chapter's`() = runTest {
        coEvery { api.story("a") } returns StoryDetailDto(
            id = "a",
            title = "A",
            commentCount = 5,
            chapters = listOf(ChapterSummaryDto("c1", 1, commentCount = 2), ChapterSummaryDto("c2", 2, commentCount = 1)),
        )
        stories.story("a")

        stories.commented("a", null, 1)
        stories.commented("a", "c2", -3)

        assertEquals(3, stories.held("a")?.commentCount)
        assertEquals(listOf(2, 0), stories.held("a")?.chapters?.map { it.commentCount })
    }

    @Test
    fun `a fetched chapter is kept to show at once, and asking again asks the site again`() = runTest {
        coEvery { api.chapter("a", any()) } answers { ChapterDto("c${secondArg<Int>()}", secondArg()) }
        assertNull(stories.keptChapter("a", 2))

        stories.chapter("a", 2)
        stories.chapter("a", 3)

        assertEquals("c2", stories.keptChapter("a", 2)?.id)
        assertEquals("c3", stories.keptChapter("a", 3)?.id)

        coEvery { api.chapter("a", 2) } returns ChapterDto("c2", 2, title = "Edited")

        assertEquals("Edited", stories.chapter("a", 2).getOrNull()?.title)
        assertEquals("Edited", stories.keptChapter("a", 2)?.title)
    }

    @OptIn(ExperimentalCoroutinesApi::class)
    @Test
    fun `two askers of one chapter at the same moment cost one read`() = runTest {
        val gate = CompletableDeferred<Unit>()
        coEvery { api.chapter("a", 2) } coAnswers {
            gate.await()
            ChapterDto("c2", 2)
        }

        val first = async(UnconfinedTestDispatcher(testScheduler)) { stories.chapter("a", 2) }
        val second = async(UnconfinedTestDispatcher(testScheduler)) { stories.chapter("a", 2) }
        gate.complete(Unit)

        assertEquals("c2", first.await().getOrNull()?.id)
        assertEquals("c2", second.await().getOrNull()?.id)
        coVerify(exactly = 1) { api.chapter("a", 2) }
    }

    @Test
    fun `chapters are kept for one story and one person at a time`() = runTest {
        coEvery { api.chapter(any(), any()) } answers { ChapterDto("${firstArg<String>()}${secondArg<Int>()}", secondArg()) }
        current.reader.value = Reader.Member(UserDto(id = "1"))
        stories.chapter("a", 1)

        current.reader.value = Reader.Member(UserDto(id = "2"))
        assertNull(stories.keptChapter("a", 1))

        current.reader.value = Reader.Member(UserDto(id = "1"))
        assertEquals("a1", stories.keptChapter("a", 1)?.id)

        stories.chapter("b", 1)
        assertNull(stories.keptChapter("a", 1))
    }

    @Test
    fun `kept chapters are dropped once the story has been edited`() = runTest {
        coEvery { api.chapter("a", 1) } returns ChapterDto("c1", 1)
        coEvery { api.story("a") } returns StoryDetailDto(id = "a", title = "A", editedAt = "2026-12-01T00:00:00Z")
        stories.story("a")
        stories.chapter("a", 1)

        stories.story("a")
        assertEquals("c1", stories.keptChapter("a", 1)?.id)

        coEvery { api.story("a") } returns StoryDetailDto(id = "a", title = "A", editedAt = "2026-12-02T00:00:00Z")
        stories.story("a")

        assertNull(stories.keptChapter("a", 1))
    }

    @Test
    fun `a chapter that could not be fetched is not kept, and the last good copy stays`() = runTest {
        coEvery { api.chapter("a", 1) } returns ChapterDto("c1", 1)
        stories.chapter("a", 1)

        coEvery { api.chapter("a", 1) } throws IOException()

        assertTrue(stories.chapter("a", 1).isFailure)
        assertEquals("c1", stories.keptChapter("a", 1)?.id)
    }

    @Test
    fun `a bookmark already removed somewhere else counts as removed`() = runTest {
        stories.story("a")
        stories.saveBookmark("a", BookmarkDto())
        coEvery { api.removeBookmark("a") } throws HttpException(Response.error<Unit>(404, "{}".toResponseBody()))

        assertTrue(stories.removeBookmark("a").isSuccess)
        assertNull(stories.held("a")?.viewerBookmark)
        assertEquals(2, stories.held("a")?.bookmarkCount)
    }
}
