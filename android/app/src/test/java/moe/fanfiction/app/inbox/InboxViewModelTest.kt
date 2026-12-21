package moe.fanfiction.app.inbox

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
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
    private val account = mockk<AccountRepository>()
    private val live = mockk<LiveConnection>()
    private val arriving = MutableSharedFlow<NotificationDto>()
    private val member = MutableStateFlow<String?>("1")
    private val reader = MutableStateFlow<Account>(Account.Guest)

    private fun note(id: Long, count: Int = 1) = NotificationDto(id = id, type = "comment_liked", count = count)

    private fun page(vararg ids: Long, total: Int) = Result.success(NotificationListDto(ids.map(::note), total = total))

    private fun model() = InboxViewModel(inbox, account, live)

    private fun ids(model: InboxViewModel) = model.notifications.value.items.map { it.id }

    @Before
    fun setUp() {
        every { inbox.unread } returns MutableStateFlow(0)
        every { account.memberId } returns member
        every { account.reader } returns reader
        coEvery { account.known() } answers { Result.success(reader.value) }
        every { live.notifications } returns arriving
        coEvery { inbox.refreshUnread() } returns Result.success(0)
        coEvery { inbox.page(true, any(), 0) } returns page(5, 4, total = 3)
    }

    @Test
    fun `the next page follows on and repeats nothing`() {
        coEvery { inbox.page(true, any(), 2) } returns page(4, 3, total = 3)
        val model = model()

        model.list.loadMore()

        assertEquals(listOf(5L, 4L, 3L), ids(model))
    }

    @Test
    fun `nothing more is asked for at the end`() {
        coEvery { inbox.page(true, any(), 0) } returns page(5, total = 1)
        val model = model()

        model.list.loadMore()

        coVerify(exactly = 1) { inbox.page(any(), any(), any()) }
    }

    @Test
    fun `a new one appears at the top, and an updated one moves there`() = runTest {
        val model = model()

        arriving.emit(note(6))
        arriving.emit(note(4, count = 2))

        assertEquals(listOf(4L, 6L, 5L), ids(model))
        assertEquals(4, model.notifications.value.total)
    }

    @Test
    fun `opening one marks it read here and on the site, and the next page skips nobody`() {
        coEvery { inbox.markRead(5) } returns Result.success(Unit)
        coEvery { inbox.page(true, any(), 1) } returns page(3, total = 2)
        val model = model()

        model.opened(note(5))
        model.list.loadMore()

        assertTrue(model.notifications.value.items.first { it.id == 5L }.read)
        assertEquals(listOf(5L, 4L, 3L), ids(model))
        coVerify { inbox.markRead(5) }
    }

    @Test
    fun `a failure keeps what was already shown`() {
        coEvery { inbox.page(true, any(), 2) } returns Result.failure(ApiError.Offline())
        val model = model()

        model.list.loadMore()

        assertEquals(listOf(5L, 4L), ids(model))
        assertTrue(model.notifications.value.problem is ApiError.Offline)
    }

    @Test
    fun `the next person to log in never sees the last person's notes`() {
        val model = model()
        assertEquals(listOf(5L, 4L), ids(model))

        member.value = null
        assertEquals(emptyList<Long>(), ids(model))

        coEvery { inbox.page(true, any(), 0) } returns page(9, total = 1)
        member.value = "2"
        assertEquals(listOf(9L), ids(model))
    }

    @Test
    fun `while nobody knows who is logged in, the inbox says why it is empty and does not load for ever`() {
        member.value = null
        reader.value = Account.Unknown
        coEvery { account.known() } returns Result.failure(ApiError.Offline())
        coEvery { inbox.page(true, any(), 0) } returns Result.failure(ApiError.Offline())

        val model = model()

        assertTrue(model.notifications.value.problem is ApiError.Offline)
    }

    @Test
    fun `a guest's inbox asks the site for nothing`() {
        member.value = null

        model()

        coVerify(exactly = 0) { inbox.page(any(), any(), any()) }
    }
}
