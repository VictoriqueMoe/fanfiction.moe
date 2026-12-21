package moe.fanfiction.app.offline

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.justRun
import io.mockk.mockk
import io.mockk.verify
import java.io.IOException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.account.LastMember
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.ChapterRefDto
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.UserDto
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response

class ReadingPlacesTest {
    private val api = mockk<StoryApi>()
    private val member = mockk<LastMember>()
    private val sender = mockk<PlaceSender>()
    private val current = CurrentAccount()
    private val dao = FakeOfflineDao()
    private val accountApi = mockk<AccountApi> { coEvery { session() } throws IOException() }
    private val places = ReadingPlaces(api, SiteCalls(accountApi, current), dao, member, current, sender)
    private val download = DownloadRow("a", "{}", "", "public", "", "1", 0, 0, changed = false)
    private val dropped = PlaceRow("a", "m", "c5", 5, 4, unsentPlace = false, unsentRead = "")

    private fun place(number: Int, readThrough: Int, unsentPlace: Boolean = false, unsentRead: String = "") =
        PlaceRow("a", "m", if (unsentPlace) "c$number" else "", number, readThrough, unsentPlace, unsentRead)

    private fun refused(status: Int) = HttpException(Response.error<Unit>(status, "{}".toResponseBody()))

    @Before
    fun setUp() {
        current.reader.value = Account.Member(UserDto(id = "m"))
        every { member.id() } returns "m"
        justRun { sender.later() }
        dao.rows.value = listOf(download)
        coEvery { api.chapterRef(any()) } answers { ChapterRefDto("a", firstArg<String>().removePrefix("c").toInt()) }
    }

    @Test
    fun `opening a chapter offline moves the place and marks the ones before it read`() {
        assertEquals(place(5, 4, unsentPlace = true), openedOffline(null, "a", "m", "c5", 5))
        assertEquals(place(2, 4, unsentPlace = true, unsentRead = "c4"), openedOffline(place(5, 4, unsentRead = "c4"), "a", "m", "c2", 2))
    }

    @Test
    fun `finishing a chapter offline raises how far was read and leaves the place`() {
        assertEquals(place(3, 3, unsentRead = "c3"), finishedOffline(null, "a", "m", "c3", 3))
        assertEquals(place(2, 3, unsentPlace = true, unsentRead = "c3"), finishedOffline(place(2, 1, unsentPlace = true), "a", "m", "c3", 3))
        assertNull(finishedOffline(place(5, 4), "a", "m", "c3", 3))
    }

    @Test
    fun `an answer about how far was read leaves a waiting place waiting`() {
        val waitingPlace = place(5, 4, unsentPlace = true, unsentRead = "c4")

        assertEquals(place(5, 5, unsentPlace = true), afterAnswer(waitingPlace, place(2, 5), newPlace = false))
        assertEquals(place(5, 4, unsentPlace = true, unsentRead = "c4"), afterAnswer(waitingPlace, place(2, 1), newPlace = false))
    }

    @Test
    fun `an answer about a newly opened chapter replaces a waiting place but keeps a waiting read`() {
        val waitingPlace = place(5, 4, unsentPlace = true, unsentRead = "c4")

        assertEquals(place(1, 4, unsentRead = "c4"), afterAnswer(waitingPlace, place(1, 1), newPlace = true))
        assertEquals(place(6, 5), afterAnswer(waitingPlace, place(6, 5), newPlace = true))
        assertEquals(place(2, 1), afterAnswer(null, place(2, 1), newPlace = true))
    }

    @Test
    fun `a place made offline is kept on the phone and queued for sending`() = runTest {
        assertEquals(ReadingStateDto(5, 4), places.opened("a", "c5", 5))
        assertEquals(ReadingStateDto(5, 5), places.finished("a", "c5", 5))

        assertEquals(place(5, 5, unsentPlace = true, unsentRead = "c5"), dao.kept.value.single())
        assertEquals(mapOf("a" to ReadingStateDto(5, 5)), places.of("m").first())
        assertEquals(ReadingStateDto(5, 5), places.kept("a"))
        verify(exactly = 2) { sender.later() }
    }

    @OptIn(ExperimentalCoroutinesApi::class)
    @Test
    fun `opening a chapter and reaching its end at the same moment keeps both`() = runTest {
        val gate = CompletableDeferred<Unit>()
        val slow = object : FakeOfflineDao() {
            override suspend fun place(storyId: String, memberId: String): PlaceRow? {
                gate.await()

                return super.place(storyId, memberId)
            }
        }
        val together = ReadingPlaces(api, SiteCalls(mockk(), current), slow, member, current, sender)
        slow.rows.value = dao.rows.value

        val opening = async(UnconfinedTestDispatcher(testScheduler)) { together.opened("a", "c5", 5) }
        val ending = async(UnconfinedTestDispatcher(testScheduler)) { together.finished("a", "c5", 5) }
        gate.complete(Unit)
        opening.await()
        ending.await()

        assertEquals(place(5, 5, unsentPlace = true, unsentRead = "c5"), slow.kept.value.single())
    }

    @Test
    fun `nothing is kept for a guest or for a story that is not downloaded`() = runTest {
        assertNull(places.opened("b", "c2", 2))

        every { member.id() } returns null

        assertNull(places.opened("a", "c2", 2))
        assertNull(places.kept("a"))
        assertTrue(dao.kept.value.isEmpty())
    }

    @Test
    fun `an offline place is sent when it is further on than the site's`() = runTest {
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.markRead("a", PlaceDto(4)) } returns ReadingStateDto(2, 4)
        coEvery { api.savePlace("a", PlaceDto(5)) } returns ReadingStateDto(5, 4)

        assertTrue(places.send())

        assertEquals(place(5, 4), dao.kept.value.single())
    }

    @Test
    fun `an offline place never moves someone back from where the site has them`() = runTest {
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.markRead("a", PlaceDto(4)) } returns ReadingStateDto(6, 5)

        assertTrue(places.send())

        assertEquals(place(6, 5), dao.kept.value.single())
        coVerify(exactly = 0) { api.savePlace(any(), any()) }
    }

    @Test
    fun `a chapter finished offline is sent as read`() = runTest {
        dao.save(place(3, 3, unsentRead = "c3"))
        coEvery { api.markRead("a", PlaceDto(3)) } returns ReadingStateDto(3, 3)

        assertTrue(places.send())

        assertEquals(place(3, 3), dao.kept.value.single())
    }

    @Test
    fun `a chapter that moved is sent under its new number`() = runTest {
        dao.save(place(5, 5, unsentPlace = true, unsentRead = "c5"))
        coEvery { api.chapterRef("c5") } returns ChapterRefDto("a", 4)
        coEvery { api.markRead("a", PlaceDto(4)) } returns ReadingStateDto(2, 4)
        coEvery { api.savePlace("a", PlaceDto(4)) } returns ReadingStateDto(4, 4)

        places.send()

        assertEquals(place(4, 4), dao.kept.value.single())
    }

    @Test
    fun `a place in a chapter the writer deleted, or in another story, is dropped`() = runTest {
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.chapterRef("c5") } throws refused(404)

        assertTrue(places.send())
        assertEquals(dropped, dao.kept.value.single())

        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.chapterRef("c5") } returns ChapterRefDto("other", 5)

        assertTrue(places.send())
        assertEquals(dropped, dao.kept.value.single())
        coVerify(exactly = 0) { api.savePlace(any(), any()) }
    }

    @Test
    fun `a place in chapter 1 waits until the site's place is known`() = runTest {
        dao.save(place(1, 0, unsentPlace = true))

        assertTrue(places.send())

        assertEquals(place(1, 0, unsentPlace = true), dao.kept.value.single())
        coVerify(exactly = 0) { api.savePlace(any(), any()) }
    }

    @Test
    fun `opening the story sends a waiting chapter 1 place only when the site has none`() = runTest {
        dao.save(place(1, 0, unsentPlace = true))
        coEvery { api.savePlace("a", PlaceDto(1)) } returns ReadingStateDto(1, 0)

        assertEquals(ReadingStateDto(1, 0), places.caughtUp("a", ReadingStateDto(0, 0)))
        assertEquals(place(1, 0), dao.kept.value.single())

        dao.save(place(1, 0, unsentPlace = true))

        assertEquals(ReadingStateDto(3, 2), places.caughtUp("a", ReadingStateDto(3, 2)))
        coVerify(exactly = 1) { api.savePlace(any(), any()) }
    }

    @Test
    fun `opening a story with nothing waiting takes the site's place`() = runTest {
        dao.save(place(2, 1))

        assertEquals(ReadingStateDto(4, 3), places.caughtUp("a", ReadingStateDto(4, 3)))
        assertEquals(place(4, 3), dao.kept.value.single())

        assertEquals(ReadingStateDto(0, 0), places.caughtUp("a", ReadingStateDto(0, 0)))
        assertTrue(dao.kept.value.isEmpty())
    }

    @Test
    fun `opening a story whose download was removed still shows the place that was just sent`() = runTest {
        dao.rows.value = emptyList()
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.savePlace("a", PlaceDto(5)) } returns ReadingStateDto(5, 4)

        assertEquals(ReadingStateDto(5, 4), places.caughtUp("a", ReadingStateDto(2, 1)))
        assertTrue(dao.kept.value.isEmpty())
    }

    @Test
    fun `opening a story while the site cannot be reached shows the phone's place and keeps it waiting`() = runTest {
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.chapterRef("c5") } throws IOException()

        assertEquals(ReadingStateDto(5, 4), places.caughtUp("a", ReadingStateDto(2, 1)))
        assertEquals(place(5, 4, unsentPlace = true), dao.kept.value.single())
    }

    @Test
    fun `while the site cannot be reached a waiting place stays waiting`() = runTest {
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.chapterRef("c5") } throws IOException()

        assertFalse(places.send())
        assertEquals(place(5, 4, unsentPlace = true), dao.kept.value.single())

        coEvery { api.chapterRef("c5") } throws refused(503)

        assertFalse(places.send())
        assertEquals(place(5, 4, unsentPlace = true), dao.kept.value.single())
    }

    @Test
    fun `a place the site refuses stops waiting`() = runTest {
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.markRead("a", PlaceDto(4)) } throws refused(403)

        assertTrue(places.send())

        assertEquals(dropped, dao.kept.value.single())
    }

    @Test
    fun `a place for a download that was removed is forgotten once sent`() = runTest {
        dao.rows.value = emptyList()
        dao.save(place(5, 4, unsentPlace = true))
        coEvery { api.markRead("a", PlaceDto(4)) } returns ReadingStateDto(2, 4)
        coEvery { api.savePlace("a", PlaceDto(5)) } returns ReadingStateDto(5, 4)

        places.send()

        assertTrue(dao.kept.value.isEmpty())
    }

    @Test
    fun `only the logged-in member's places are sent`() = runTest {
        dao.save(place(5, 4, unsentPlace = true).copy(memberId = "other"))

        assertTrue(places.send())

        current.reader.value = Account.Unknown
        dao.save(place(5, 4, unsentPlace = true))

        assertTrue(places.send())
        coVerify(exactly = 0) { api.chapterRef(any()) }
    }

    @Test
    fun `what the site answers is kept for a downloaded story, without losing what still waits`() = runTest {
        dao.save(place(5, 4, unsentPlace = true))

        places.learned("a", ReadingStateDto(2, 5), newPlace = false)
        places.learned("b", ReadingStateDto(2, 1), newPlace = false)

        assertEquals(listOf(place(5, 5, unsentPlace = true)), dao.kept.value)
        verify(exactly = 1) { sender.later() }

        places.learned("a", ReadingStateDto(3, 5), newPlace = true)

        assertEquals(listOf(place(3, 5)), dao.kept.value)
    }

    @Test
    fun `marking a story unread clears what was waiting`() = runTest {
        dao.save(place(5, 4, unsentPlace = true, unsentRead = "c4"))

        places.reset("a", ReadingStateDto(2, 1))
        assertEquals(listOf(place(2, 1)), dao.kept.value)

        places.reset("a", ReadingStateDto(0, 0))
        assertTrue(dao.kept.value.isEmpty())
    }
}
