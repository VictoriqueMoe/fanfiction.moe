package moe.fanfiction.app.inbox

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState

fun withNewest(list: List<NotificationDto>, newest: NotificationDto): List<NotificationDto> =
    listOf(newest) + list.filter { it.id != newest.id }

@HiltViewModel
class InboxViewModel @Inject constructor(
    private val inbox: InboxRepository,
    private val account: AccountRepository,
    live: LiveConnection,
) : ViewModel() {
    private val _onlyUnread = MutableStateFlow(true)
    private val _problem = MutableStateFlow<Throwable?>(null)
    val list = PagedList(viewModelScope, NotificationDto::id) { limit, offset ->
        inbox.page(_onlyUnread.value, limit, offset).map { Page(it.notifications, it.total) }
    }

    val onlyUnread: StateFlow<Boolean> = _onlyUnread
    val problem: StateFlow<Throwable?> = _problem
    val notifications: StateFlow<PagedState<NotificationDto>> = list.state
    val unread: StateFlow<Int> = inbox.unread

    init {
        viewModelScope.launch {
            account.known()
            account.memberId.collect { member ->
                list.clear()

                if (member != null || account.reader.value == Account.Unknown) {
                    load()
                }
            }
        }
        viewModelScope.launch {
            live.notifications.collectLatest(::arrived)
        }
    }

    fun show(onlyUnread: Boolean) {
        _onlyUnread.value = onlyUnread
        list.clear()
        load()
    }

    fun load() {
        _problem.value = null
        list.load()
        viewModelScope.launch { inbox.refreshUnread() }
    }

    fun opened(notification: NotificationDto) {
        if (notification.read) {
            return
        }

        list.change { notes -> notes.map { if (it.id == notification.id) it.copy(read = true) else it } }

        viewModelScope.launch {
            inbox.markRead(notification.id).onSuccess {
                if (_onlyUnread.value) {
                    list.siteListGrew(by = -1)
                }
            }
            inbox.refreshUnread()
        }
    }

    fun markAllRead() {
        viewModelScope.launch {
            inbox.markAllRead()
                .onSuccess { load() }
                .onFailure { _problem.value = it }
        }
    }

    private fun arrived(newest: NotificationDto) {
        if (list.state.value.items.none { it.id == newest.id }) {
            list.siteListGrew(by = 1)
        }

        list.change { withNewest(it, newest) }
    }
}
