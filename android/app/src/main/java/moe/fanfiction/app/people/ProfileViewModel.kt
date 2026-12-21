package moe.fanfiction.app.people

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.ProfileRoute
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.browse.StorySort
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowTools
import moe.fanfiction.app.follow.Following
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.settings.ListChoices
import moe.fanfiction.app.shelf.ShelfRepository
import moe.fanfiction.app.shelf.ShelfRequest
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.withPlace
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.world.WorldWriting
import moe.fanfiction.app.write.WriteRepository

private const val PROFILE_STORIES = "profile-stories"
private const val WRITERS_ORDER = "profile"

enum class ProfileTab(val address: String) {
    Stories("stories"),
    Series("series"),
    Bookmarks("bookmarks"),
    Universes("universes"),
}

val profileSorts = listOf(
    StorySort(WRITERS_ORDER) to R.string.people_sort_writers_order,
    StorySort(WRITERS_ORDER, ascending = true) to R.string.people_sort_writers_order_last_first,
    StorySort("updated") to R.string.people_sort_newest_update,
    StorySort("updated", ascending = true) to R.string.people_sort_oldest_update,
)

fun openingTab(route: ProfileRoute, reader: Account): ProfileTab {
    val own = (reader as? Account.Member)?.user?.takeIf { it.username.equals(route.username, ignoreCase = true) }
    val asked = route.tab.ifEmpty { own?.private?.defaultProfileTab.orEmpty() }

    return ProfileTab.entries.firstOrNull { it.address == asked } ?: ProfileTab.Stories
}

class ProfileList<T>(scope: CoroutineScope, private val username: String, key: (T) -> Any, fetch: suspend (ShelfRequest) -> Result<Page<T>>) {
    private val _search = MutableStateFlow("")
    val list = PagedList(scope, key) { limit, offset -> fetch(ShelfRequest(username, _search.value.ifEmpty { null }, limit, offset)) }
    private var wanted = false

    val search: StateFlow<String> = _search
    val state: StateFlow<PagedState<T>> = list.state

    fun shown() {
        if (!wanted) {
            wanted = true
            list.load()
        }
    }

    fun look(text: String) {
        if (text != _search.value) {
            _search.value = text
            restart()
        }
    }

    fun restart() {
        list.clear()
        if (wanted) {
            list.load()
        }
    }

    fun change(edit: (List<T>) -> List<T>) {
        list.change(edit)
    }
}

fun placedAt(stories: List<StoryDto>, storyId: String, position: Int): List<StoryDto> {
    val story = stories.firstOrNull { it.id == storyId } ?: return stories
    val rest = stories - story

    return rest.take(position - 1) + story + rest.drop(position - 1)
}

fun canArrange(mine: Boolean, sort: StorySort, searched: String): Boolean = mine && sort == StorySort(WRITERS_ORDER) && searched.isEmpty()

data class ProfileState(
    val profile: ProfileDto? = null,
    val memberId: String? = null,
    val blocking: Boolean = false,
    val follow: Following? = null,
    val sort: StorySort = StorySort(WRITERS_ORDER),
    val arranged: Words? = null,
    val arrangeFailed: Boolean = false,
    val busy: Boolean = false,
    val actionProblem: Throwable? = null,
    val problem: Throwable? = null,
) {
    val mine: Boolean
        get() = profile != null && profile.id == memberId
}

@HiltViewModel
class ProfileViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val people: PeopleRepository,
    account: AccountRepository,
    private val followTools: FollowTools,
    private val choices: ListChoices,
    audiences: Audiences,
    shelf: ShelfRepository,
    storyPlaces: StoryRepository,
    reports: ReportTools,
    private val write: WriteRepository,
    private val world: WorldWriting,
) : ViewModel() {
    private val route = saved.toRoute<ProfileRoute>()
    private val _state = MutableStateFlow(
        ProfileState(sort = choices.sortOf(PROFILE_STORIES, StorySort(WRITERS_ORDER), profileSorts.map { it.first.by })),
    )
    private var loading: Job? = null

    val username = route.username
    val firstTab = openingTab(route, account.reader.value)
    val state: StateFlow<ProfileState> = _state
    val stories = ProfileList(viewModelScope, username, StoryDto::id) { people.stories(it, _state.value.sort) }
    val series = ProfileList(viewModelScope, username, { it.id }, shelf::series)
    val bookmarks = ProfileList(viewModelScope, username, { it.fanfic.id }, shelf::bookmarks)
    val universes = ProfileList(viewModelScope, username, { it.id }, people::universes)
    val reporting = reports.of(viewModelScope)

    init {
        viewModelScope.launch {
            audiences.current.collect { audience ->
                _state.update { it.copy(memberId = audience.memberId) }
                load()
            }
        }
        viewModelScope.launch {
            account.profileChanged.collect {
                if (_state.value.mine) {
                    load()
                }
            }
        }
        viewModelScope.launch {
            write.deleted.collect { storyId ->
                stories.change { items -> items.filter { it.id != storyId } }
                bookmarks.change { items -> items.filter { it.fanfic.id != storyId } }
                series.restart()
            }
        }
        viewModelScope.launch {
            write.saved.collect { stories.restart() }
        }
        viewModelScope.launch {
            write.seriesChanged.collect { series.restart() }
        }
        viewModelScope.launch {
            world.changed.collect { universes.restart() }
        }
        viewModelScope.launch {
            storyPlaces.placed.collect { placed ->
                stories.change { withPlace(it, placed) }
                bookmarks.change { items -> items.map { it.copy(fanfic = withPlace(listOf(it.fanfic), placed).single()) } }
            }
        }
    }

    fun load() {
        loading?.cancel()
        _state.update { it.copy(problem = null) }
        loading = viewModelScope.launch {
            val profile = people.profile(username).getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }
            val member = _state.value.memberId
            val other = member != null && member != profile.id
            val blocking = if (other) people.blocking(profile.id).getOrDefault(false) else false

            _state.update { state ->
                state.copy(
                    profile = profile,
                    blocking = blocking,
                    follow = if (other) state.follow ?: followTools.of(viewModelScope, FollowKind.Member, profile.id) else null,
                )
            }
            for (list in listOf(stories, series, bookmarks, universes)) {
                list.restart()
            }
        }
    }

    fun sortBy(sort: StorySort) {
        choices.remember(PROFILE_STORIES, sort)
        _state.update { it.copy(sort = sort, arranged = null, arrangeFailed = false) }
        stories.restart()
    }

    fun move(story: StoryDto, position: Int) {
        (val items, val total) = stories.state.value
        val place = position.coerceIn(1, maxOf(1, total))

        if (_state.value.busy || place == items.indexOfFirst { it.id == story.id } + 1) {
            return
        }

        _state.update { it.copy(busy = true, arranged = null, arrangeFailed = false) }

        viewModelScope.launch {
            val failed = write.place(story.id, place).isFailure

            if (!failed && place <= items.size) {
                stories.change { placedAt(it, story.id, place) }
            } else if (!failed) {
                stories.restart()
            }

            _state.update {
                it.copy(
                    busy = false,
                    arranged = if (failed) words(R.string.people_not_moved) else words(R.string.people_moved_to, story.title, place, total),
                    arrangeFailed = failed,
                )
            }
        }
    }

    fun block(block: Boolean) {
        val profile = _state.value.profile ?: return

        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true) }
        viewModelScope.launch {
            people.block(profile.id, block)
                .onSuccess {
                    _state.update { it.copy(busy = false) }
                    load()
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, actionProblem = problem) } }
        }
    }

    fun problemSeen() {
        _state.update { it.copy(actionProblem = null) }
    }
}
