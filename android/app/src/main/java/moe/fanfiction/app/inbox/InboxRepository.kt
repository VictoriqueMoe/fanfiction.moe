package moe.fanfiction.app.inbox

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import moe.fanfiction.app.net.NotificationApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.NotificationListDto

const val INBOX_PAGE = 20

@Singleton
class InboxRepository @Inject constructor(private val api: NotificationApi, private val calls: SiteCalls) {
    private val _unread = MutableStateFlow(0)

    val unread: StateFlow<Int> = _unread

    suspend fun page(onlyUnread: Boolean, offset: Int): Result<NotificationListDto> =
        calls.call { api.notifications(if (onlyUnread) "unread" else "all", INBOX_PAGE, offset) }

    suspend fun newestUnread(): Result<NotificationDto?> = calls.call { api.notifications("unread", 1, 0).notifications.firstOrNull() }

    suspend fun refreshUnread(): Result<Int> = calls.call { api.unreadCount().count }.onSuccess { _unread.value = it }

    suspend fun markRead(id: Long): Result<Unit> = calls.call { api.markRead(id) }

    suspend fun markAllRead(): Result<Unit> = calls.call { api.markAllRead() }.onSuccess { _unread.value = 0 }

    fun setUnread(count: Int) {
        _unread.value = count
    }
}
