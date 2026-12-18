package moe.fanfiction.app.shelf

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowRepository
import moe.fanfiction.app.follow.Followed
import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.net.dto.BookmarkItemDto
import moe.fanfiction.app.net.dto.FollowedItemDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.withPlace

private const val IN_PROGRESS = "in-progress"
private const val FINISHED = "finished"

@HiltViewModel
class BookmarksViewModel @Inject constructor(stories: StoryRepository, tools: ShelfTools) : ViewModel() {
    val list = ShelfList(viewModelScope, ShelfPart.Bookmarks, tools, { it.fanfic.id }, tools.shelf::bookmarks)
    val bookmarking = Bookmarking(viewModelScope, stories, ::changed)

    init {
        viewModelScope.launch {
            stories.placed.collect { placed ->
                list.change { items -> items.map { it.copy(fanfic = withPlace(listOf(it.fanfic), placed).single()) } }
            }
        }
    }

    private fun changed(storyId: String, bookmark: BookmarkDto?) {
        if (bookmark == null) {
            list.changedHere(grewBy = -1) { items -> items.filter { it.fanfic.id != storyId } }
        } else {
            list.changedHere(grewBy = 0) { items -> items.map { if (it.fanfic.id == storyId) it.copy(bookmark = bookmark) else it } }
        }
    }
}

@HiltViewModel
class ReadingShelfViewModel @Inject constructor(tools: ShelfTools) : ViewModel() {
    val inProgress = reading(IN_PROGRESS, tools)
    val finished = reading(FINISHED, tools)

    private fun reading(shelf: String, tools: ShelfTools) =
        ShelfList(viewModelScope, ShelfPart.Reading, tools, StoryDto::id) { tools.shelf.reading(shelf, it) }
}

data class FollowingState(
    val kind: FollowKind = FollowKind.Story,
    val counts: Map<String, Int>? = null,
    val busy: Boolean = false,
    val problem: Throwable? = null,
)

@HiltViewModel
class FollowingViewModel @Inject constructor(private val follows: FollowRepository, tools: ShelfTools) : ViewModel() {
    private val _state = MutableStateFlow(FollowingState())

    val state: StateFlow<FollowingState> = _state
    val list = ShelfList(viewModelScope, ShelfPart.Following, tools, FollowedItemDto::id) { request ->
        val kind = _state.value.kind

        tools.shelf.followed(kind, request).map { (val subscriptions, val counts, val total, val hiddenCount) ->
            _state.update { it.copy(counts = counts) }
            for (item in subscriptions) {
                follows.learned(Followed(kind, item.id), following = true)
            }
            Page(subscriptions, total, hiddenCount)
        }
    }

    fun show(kind: FollowKind) {
        _state.update { it.copy(kind = kind) }
        list.restart()
    }

    fun following(id: String): Flow<Boolean> = follows.following(Followed(_state.value.kind, id)).map { it ?: true }

    fun toggle(id: String, follow: Boolean) {
        if (_state.value.busy) {
            return
        }

        val kind = _state.value.kind
        val grewBy = if (follow) 1 else -1

        _state.update { it.copy(busy = true) }
        viewModelScope.launch {
            follows.change(Followed(kind, id), follow)
                .onSuccess {
                    _state.update { state ->
                        state.copy(busy = false, counts = state.counts?.let { it + (kind.path to (it[kind.path] ?: 0) + grewBy) })
                    }
                    if (_state.value.kind == kind) {
                        list.siteListGrew(grewBy)
                    }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, problem = problem) } }
        }
    }

    fun problemSeen() {
        _state.update { it.copy(problem = null) }
    }
}

@HiltViewModel
class YourSeriesViewModel @Inject constructor(tools: ShelfTools) : ViewModel() {
    val list = ShelfList(viewModelScope, ShelfPart.Series, tools, SeriesDto::id, tools.shelf::series)
}
