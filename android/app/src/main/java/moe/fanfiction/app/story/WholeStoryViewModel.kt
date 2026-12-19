package moe.fanfiction.app.story

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.WholeStoryRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.settings.SettingsRepository

sealed interface ChapterLoad {
    data object Loading : ChapterLoad

    data class Failed(val problem: Throwable) : ChapterLoad

    data class Ready(val parts: List<Part>) : ChapterLoad
}

sealed interface WholeState {
    data object Loading : WholeState

    data class Failed(val problem: Throwable) : WholeState

    data class AskAdult(val rating: String) : WholeState

    data class Showing(
        val story: StoryDetailDto,
        val chapters: Map<Int, ChapterLoad>,
        val settings: SettingsDto,
        val member: Boolean,
    ) : WholeState
}

@HiltViewModel
class WholeStoryViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val stories: StoryRepository,
    private val account: AccountRepository,
    val adult: AdultAnswer,
    private val settings: SettingsRepository,
) : ViewModel() {
    private val storyId = saved.toRoute<WholeStoryRoute>().storyId
    private val chapters = MutableStateFlow<Map<Int, ChapterLoad>>(emptyMap())
    private val problem = MutableStateFlow<Throwable?>(null)
    private val _unsaved = MutableStateFlow<Throwable?>(null)
    private val loaded = combine(stories.open(storyId), chapters, problem, ::Triple)
    private var loading: Job? = null

    val unsaved: StateFlow<Throwable?> = _unsaved

    val state: StateFlow<WholeState> = combine(loaded, account.reader, adult.given, settings.settings) { [story, read, failed], reader, answered, chosen ->
        when {
            failed != null -> WholeState.Failed(failed)
            story == null -> WholeState.Loading
            asksForAdult(story.rating, reader, answered) -> WholeState.AskAdult(story.rating)
            else -> WholeState.Showing(story, read, chosen, reader is Account.Member)
        }
    }.stateIn(viewModelScope, SharingStarted.Eagerly, WholeState.Loading)

    init {
        viewModelScope.launch {
            account.known()
            account.memberId.collect { load() }
        }
    }

    fun load() {
        loading?.cancel()
        problem.value = null
        loading = viewModelScope.launch {
            account.known()

            if (stories.held(storyId) == null) {
                stories.story(storyId).onFailure { problem.value = it }
            }
        }
    }

    suspend fun need(number: Int) {
        if (chapters.value[number] != null) {
            return
        }

        chapters.update { it + (number to ChapterLoad.Loading) }

        try {
            val load = stories.chapter(storyId, number).fold(
                onSuccess = { ChapterLoad.Ready(partsOf(opened(it))) },
                onFailure = { ChapterLoad.Failed(it) },
            )

            chapters.update { it + (number to load) }
        } finally {
            chapters.update { if (it[number] == ChapterLoad.Loading) it - number else it }
        }
    }

    fun retry(number: Int) {
        chapters.update { if (it[number] is ChapterLoad.Failed) it - number else it }
    }

    fun choose(changed: SettingsDto) {
        _unsaved.value = null
        viewModelScope.launch {
            settings.change(changed).onFailure { _unsaved.value = it }
        }
    }

}
