package moe.fanfiction.app.inbox

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.dto.NotificationDto

data class InboxState(
    val onlyUnread: Boolean = true,
    val notifications: List<NotificationDto> = emptyList(),
    val total: Int = 0,
    val loading: Boolean = true,
    val problem: Throwable? = null,
)

fun withNewest(list: List<NotificationDto>, newest: NotificationDto): List<NotificationDto> =
    listOf(newest) + list.filter { it.id != newest.id }

@HiltViewModel
class InboxViewModel @Inject constructor(private val inbox: InboxRepository, live: LiveConnection) : ViewModel() {
    private val _state = MutableStateFlow(InboxState())
    private var loading: Job? = null

    val state: StateFlow<InboxState> = _state
    val unread: StateFlow<Int> = inbox.unread

    init {
        load()
        viewModelScope.launch {
            live.notifications.collectLatest { newest ->
                _state.update { state ->
                    val known = state.notifications.any { it.id == newest.id }
                    state.copy(
                        notifications = withNewest(state.notifications, newest),
                        total = if (known) state.total else state.total + 1,
                    )
                }
            }
        }
    }

    fun show(onlyUnread: Boolean) {
        _state.value = InboxState(onlyUnread = onlyUnread)
        load()
    }

    fun load() {
        fetch(offset = 0)
    }

    fun loadMore() {
        val state = _state.value

        if (!state.loading && state.problem == null && state.notifications.size < state.total) {
            fetch(offset = state.notifications.size)
        }
    }

    fun opened(notification: NotificationDto) {
        if (notification.read) {
            return
        }

        _state.update { state ->
            state.copy(notifications = state.notifications.map { if (it.id == notification.id) it.copy(read = true) else it })
        }
        viewModelScope.launch {
            inbox.markRead(notification.id)
            inbox.refreshUnread()
        }
    }

    fun markAllRead() {
        viewModelScope.launch {
            inbox.markAllRead()
                .onSuccess { load() }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }

    private fun fetch(offset: Int) {
        loading?.cancel()
        _state.update { it.copy(loading = true, problem = null) }
        loading = viewModelScope.launch {
            inbox.page(_state.value.onlyUnread, offset)
                .onSuccess { page ->
                    _state.update { state ->
                        val before = if (offset == 0) emptyList() else state.notifications
                        state.copy(
                            notifications = (before + page.notifications).distinctBy { it.id },
                            total = page.total,
                            loading = false,
                        )
                    }
                }
                .onFailure { problem -> _state.update { it.copy(loading = false, problem = problem) } }
            inbox.refreshUnread()
        }
    }
}
