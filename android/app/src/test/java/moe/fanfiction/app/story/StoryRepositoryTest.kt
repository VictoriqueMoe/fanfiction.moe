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
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.net.ApiError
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
import moe.fanfiction.app.offline.DownloadRepository
import moe.fanfiction.app.offline.ReadingPlaces
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response

class StoryRepositoryTest {
    private val api = mockk<StoryApi>()
    private val shelf = ShelfChanges()
    private val current = CurrentAccount()
    private val downloads = mockk<DownloadRepository>()
    private val places = mockk<ReadingPlaces>()
    private val stories = StoryRepository(api, SiteCalls(mockk(), current), current, shelf, downloads, places)

    @Before
    fun setUp() {
        coEvery { downloads.story(any()) } returns null
        coEvery { downloads.chapter(any(), any(), any()) } returns null
        coJustRun { downloads.seen(any()) }
        coJustRun { downloads.gone(any()) }
        coEvery { places.caughtUp(any(), any()) } answers { secondArg() }
        coJustRun { places.learned(any(), any(), any()) }
        coJustRun { places.reset(any(), any()) }
        coEvery { places.opened(any(), any(), any()) } returns null
        coEvery { places.finished(any(), any(), any()) } returns null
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
        current.reader.value = Account.Member(UserDto(id = "1"))
        stories.story("a")
        stories.saveBookmark("a", BookmarkDto(notes = "<p>private</p>"))

        current.reader.value = Account.Member(UserDto(id = "2"))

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
        current.reader.value = Account.Member(UserDto(id = "1"))
        stories.chapter("a", 1)

        current.reader.value = Account.Member(UserDto(id = "2"))
        assertNull(stories.keptChapter("a", 1))

        current.reader.value = Account.Member(UserDto(id = "1"))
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
    fun `with no connection a downloaded story is shown from the phone`() = runTest {
        coEvery { api.story("a") } throws IOException()
        coEvery { downloads.story("a") } returns StoryDetailDto(id = "a", title = "Kept", readingProgress = 3)

        assertEquals("Kept", stories.story("a").getOrNull()?.title)
        assertEquals(3, stories.held("a")?.readingProgress)
        assertTrue(stories.isFromDownload("a"))
        assertTrue(stories.fromDownload("a").first())
    }

    @Test
    fun `with no connection a story that was never downloaded fails`() = runTest {
        coEvery { api.story("a") } throws IOException()

        assertTrue(stories.story("a").exceptionOrNull() is ApiError.Offline)
        assertFalse(stories.isFromDownload("a"))
    }

    @Test
    fun `once the site answers again the story stops being the phone's copy`() = runTest {
        coEvery { api.story("a") } throws IOException()
        coEvery { downloads.story("a") } returns StoryDetailDto(id = "a", title = "Kept")
        stories.story("a")

        coEvery { api.story("a") } returns StoryDetailDto(id = "a", title = "Live")
        stories.story("a")

        assertEquals("Live", stories.held("a")?.title)
        assertFalse(stories.isFromDownload("a"))
        coVerify { downloads.seen(match { it.title == "Live" }) }
    }

    @Test
    fun `a story the site no longer has loses its download`() = runTest {
        coEvery { api.story("a") } throws HttpException(Response.error<Unit>(404, "{}".toResponseBody()))

        assertTrue(stories.story("a").exceptionOrNull() is ApiError.NotFound)
        coVerify { downloads.gone("a") }
    }

    @Test
    fun `a place read offline and sent on opening shows on the story`() = runTest {
        coEvery { api.story("a") } returns StoryDetailDto(id = "a", title = "A", readingProgress = 2, readThrough = 1)
        coEvery { places.caughtUp("a", ReadingStateDto(2, 1)) } returns ReadingStateDto(5, 4)

        stories.story("a")

        assertEquals(5, stories.held("a")?.readingProgress)
        assertEquals(4, stories.held("a")?.readThrough)
    }

    @Test
    fun `a downloaded chapter is read from the phone when the story has not changed since`() = runTest {
        coEvery { api.story("a") } returns StoryDetailDto(id = "a", title = "A", editedAt = "2026-12-01T00:00:00Z")
        coEvery { downloads.chapter("a", 2, "2026-12-01T00:00:00Z") } returns ChapterDto("c2", 2, title = "Kept")
        stories.story("a")

        assertEquals("Kept", stories.chapter("a", 2).getOrNull()?.title)
        assertEquals("Kept", stories.keptChapter("a", 2)?.title)
        coVerify(exactly = 0) { api.chapter(any(), any()) }
    }

    @Test
    fun `a place that cannot be sent is kept on the phone when the story is downloaded`() = runTest {
        coEvery { api.story("a") } returns StoryDetailDto(id = "a", title = "A", chapters = listOf(ChapterSummaryDto("c3", 3), ChapterSummaryDto("fourth", 4)))
        coEvery { api.savePlace("a", PlaceDto(4)) } throws IOException()
        coEvery { api.markRead("a", PlaceDto(4)) } throws HttpException(Response.error<Unit>(502, "".toResponseBody()))
        coEvery { places.opened("a", "fourth", 4) } returns ReadingStateDto(4, 3)
        coEvery { places.finished("a", "fourth", 4) } returns ReadingStateDto(4, 4)
        stories.story("a")

        assertEquals(ReadingStateDto(4, 3), stories.savePlace("a", 4).getOrNull())
        assertEquals(4, stories.held("a")?.readingProgress)
        assertEquals(ReadingStateDto(4, 4), stories.markRead("a", 4).getOrNull())
        assertEquals(4, stories.held("a")?.readThrough)
        coVerify(exactly = 0) { places.learned(any(), any(), any()) }
    }

    @Test
    fun `a place that cannot be sent fails when the story is not downloaded or the chapter is not known`() = runTest {
        coEvery { api.markRead("a", PlaceDto(4)) } throws IOException()

        assertTrue(stories.markRead("a", 4).exceptionOrNull() is ApiError.Offline)

        stories.story("a")

        assertTrue(stories.markRead("a", 4).exceptionOrNull() is ApiError.Offline)
        coVerify(exactly = 0) { places.finished(any(), any(), any()) }
    }

    @Test
    fun `a place the site took is passed on to the phone's copy`() = runTest {
        coEvery { api.savePlace("a", PlaceDto(4)) } returns ReadingStateDto(4, 3)
        coEvery { api.markRead("a", PlaceDto(4)) } returns ReadingStateDto(4, 4)
        coEvery { api.markUnread("a", PlaceDto(2)) } returns ReadingStateDto(2, 1)

        stories.savePlace("a", 4)
        stories.markRead("a", 4)
        stories.markUnread("a", 2)

        coVerify { places.learned("a", ReadingStateDto(4, 3), newPlace = true) }
        coVerify { places.learned("a", ReadingStateDto(4, 4), newPlace = false) }
        coVerify { places.reset("a", ReadingStateDto(2, 1)) }
    }

    @Test
    fun `a downloaded story also opens from the phone while the site is down`() = runTest {
        coEvery { api.story("a") } throws HttpException(Response.error<Unit>(503, "{\"error\":\"site is under maintenance\"}".toResponseBody()))
        coEvery { downloads.story("a") } returns StoryDetailDto(id = "a", title = "Kept")

        assertEquals("Kept", stories.story("a").getOrNull()?.title)
        assertTrue(stories.isFromDownload("a"))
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
