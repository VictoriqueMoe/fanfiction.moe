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
import kotlinx.coroutines.launch
import moe.fanfiction.app.StoryRoute
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.net.dto.StoryDetailDto

sealed interface StoryState {
    data object Loading : StoryState

    data class Failed(val problem: Throwable) : StoryState

    data class AskAdult(val rating: String) : StoryState

    data class Showing(val story: StoryDetailDto, val member: Boolean) : StoryState
}

@HiltViewModel
class StoryViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val stories: StoryRepository,
    private val adult: AdultAnswer,
    private val account: AccountRepository,
) : ViewModel() {
    private val id = saved.toRoute<StoryRoute>().id
    private val problem = MutableStateFlow<Throwable?>(null)
    private var loading: Job? = null

    val state: StateFlow<StoryState> = combine(stories.open(id), problem, account.reader, adult.given) { story, failed, reader, answered ->
        when {
            failed != null -> StoryState.Failed(failed)
            story == null -> StoryState.Loading
            asksForAdult(story.rating, reader, answered) -> StoryState.AskAdult(story.rating)
            else -> StoryState.Showing(story, reader is Reader.Member)
        }
    }.stateIn(viewModelScope, SharingStarted.Eagerly, StoryState.Loading)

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
            stories.story(id).onFailure { problem.value = it }
        }
    }

    fun answerAdult() {
        adult.give()
    }
}
