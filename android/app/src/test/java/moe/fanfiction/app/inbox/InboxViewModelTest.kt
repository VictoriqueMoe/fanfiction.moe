package moe.fanfiction.app.inbox

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.NotificationListDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class InboxViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val inbox = mockk<InboxRepository>()
    private val live = mockk<LiveConnection>()
    private val arriving = MutableSharedFlow<NotificationDto>()

    private fun note(id: Long, count: Int = 1) = NotificationDto(id = id, type = "comment_liked", count = count)

    private fun ids(model: InboxViewModel) = model.state.value.notifications.map { it.id }

    @Before
    fun setUp() {
        every { inbox.unread } returns MutableStateFlow(0)
        every { live.notifications } returns arriving
        coEvery { inbox.refreshUnread() } returns Result.success(0)
        coEvery { inbox.page(true, 0) } returns Result.success(NotificationListDto(listOf(note(5), note(4)), total = 3))
    }

    @Test
    fun `the next page follows on and repeats nothing`() {
        coEvery { inbox.page(true, 2) } returns Result.success(NotificationListDto(listOf(note(4), note(3)), total = 3))
        val model = InboxViewModel(inbox, live)

        model.loadMore()

        assertEquals(listOf(5L, 4L, 3L), ids(model))
    }

    @Test
    fun `nothing more is asked for at the end`() {
        coEvery { inbox.page(true, 0) } returns Result.success(NotificationListDto(listOf(note(5)), total = 1))
        val model = InboxViewModel(inbox, live)

        model.loadMore()

        coVerify(exactly = 1) { inbox.page(any(), any()) }
    }

    @Test
    fun `a new one appears at the top, and an updated one moves there`() = runTest {
        val model = InboxViewModel(inbox, live)

        arriving.emit(note(6))
        arriving.emit(note(4, count = 2))

        assertEquals(listOf(4L, 6L, 5L), ids(model))
        assertEquals(4, model.state.value.total)
    }

    @Test
    fun `opening one marks it read here and on the site`() {
        coEvery { inbox.markRead(5) } returns Result.success(Unit)
        val model = InboxViewModel(inbox, live)

        model.opened(note(5))

        assertTrue(model.state.value.notifications.first { it.id == 5L }.read)
        coVerify { inbox.markRead(5) }
    }

    @Test
    fun `a failure keeps what was already shown`() {
        coEvery { inbox.page(true, 2) } returns Result.failure(ApiError.Offline())
        val model = InboxViewModel(inbox, live)

        model.loadMore()

        assertEquals(listOf(5L, 4L), ids(model))
        assertTrue(model.state.value.problem is ApiError.Offline)
    }
}
