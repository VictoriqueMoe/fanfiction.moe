package moe.fanfiction.app.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import java.time.LocalDate
import java.time.Period
import java.time.format.DateTimeParseException
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.inbox.InboxRepository
import moe.fanfiction.app.net.ReaderLanguages
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.ReadingItemDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.story.StoryRepository

private const val PANELS = 3
private const val ADULT_AGE = 18

data class HomeState(
    val reader: Reader = Reader.Unknown,
    val reading: List<ReadingItemDto> = emptyList(),
    val closing: Boolean = false,
    val closeProblem: Throwable? = null,
    val note: NotificationDto? = null,
    val recent: List<StoryDto> = emptyList(),
    val loading: Boolean = true,
    val problem: Throwable? = null,
)

fun shownRatings(reader: Reader, today: LocalDate): String {
    val birthday = try {
        (reader as? Reader.Member)?.user?.private?.dob?.takeIf { it.isNotEmpty() }?.let(LocalDate::parse)
    } catch (_: DateTimeParseException) {
        null
    }
    val underAge = birthday != null && Period.between(birthday, today).years < ADULT_AGE

    return if (reader !is Reader.Member || underAge) "general-teen" else "all"
}

@HiltViewModel
class HomeViewModel @Inject constructor(
    private val account: AccountRepository,
    private val stories: StoryRepository,
    private val inbox: InboxRepository,
    languages: ReaderLanguages,
) : ViewModel() {
    private val _state = MutableStateFlow(HomeState())
    private var loading: Job? = null

    val state: StateFlow<HomeState> = _state

    init {
        viewModelScope.launch {
            combine(account.reader, languages.chosen) { reader, chosen -> reader to chosen }
                .distinctUntilChanged()
                .collect { load() }
        }
    }

    fun load() {
        loading?.cancel()
        loading = viewModelScope.launch {
            val before = account.reader.value
            _state.update { it.copy(reader = before, loading = true, problem = null, closeProblem = null) }

            val reader = account.known().getOrElse { problem ->
                _state.update { it.copy(loading = false, problem = problem) }
                return@launch
            }

            if (reader != before) {
                return@launch
            }

            val recent = stories.recent(shownRatings(reader, LocalDate.now()))
            _state.update { it.copy(loading = false, recent = recent.getOrDefault(it.recent), problem = recent.exceptionOrNull()) }
            loadOwn()
        }
    }

    fun refreshOwn() {
        viewModelScope.launch { loadOwn() }
    }

    fun close(storyId: String) {
        if (_state.value.closing) {
            return
        }

        _state.update { it.copy(closing = true, closeProblem = null) }

        viewModelScope.launch {
            val closed = stories.forgetReading(storyId)

            if (closed.isFailure) {
                _state.update { it.copy(closing = false, closeProblem = closed.exceptionOrNull()) }
                return@launch
            }

            _state.update { state -> state.copy(closing = false, reading = state.reading.filter { it.fanfic.id != storyId }) }
            loadOwn()
        }
    }

    private suspend fun loadOwn() {
        if (account.reader.value !is Reader.Member) {
            _state.update { it.copy(reading = emptyList(), note = null) }
            return
        }

        stories.inProgress().onSuccess { items -> _state.update { it.copy(reading = items.take(PANELS)) } }
        inbox.newestUnread().onSuccess { note -> _state.update { it.copy(note = note) } }
    }
}
