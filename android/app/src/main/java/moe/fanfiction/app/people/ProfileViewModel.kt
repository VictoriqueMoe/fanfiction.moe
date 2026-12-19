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
import moe.fanfiction.app.ui.Choice

private const val PROFILE_STORIES = "profile-stories"
private const val WRITERS_ORDER = "profile"

enum class ProfileTab(val address: String) {
    Stories("stories"),
    Series("series"),
    Bookmarks("bookmarks"),
    Universes("universes"),
}

val profileSorts = listOf(
    Choice(StorySort(WRITERS_ORDER), "Writer's order"),
    Choice(StorySort(WRITERS_ORDER, ascending = true), "Writer's order, last first"),
    Choice(StorySort("updated"), "Newest update first"),
    Choice(StorySort("updated", ascending = true), "Oldest update first"),
)

fun openingTab(route: ProfileRoute, reader: Account): ProfileTab {
    val own = (reader as? Account.Member)?.user?.takeIf { it.username.equals(route.username, ignoreCase = true) }
    val asked = route.tab.ifEmpty { own?.private?.defaultProfileTab.orEmpty() }

    return ProfileTab.entries.firstOrNull { it.address == asked } ?: ProfileTab.Stories
}

class ProfileList<T>(scope: CoroutineScope, private val username: String, key: (T) -> Any, fetch: suspend (ShelfRequest) -> Result<Page<T>>) {
    private val _search = MutableStateFlow("")
    private val list = PagedList(scope, key) { limit, offset -> fetch(ShelfRequest(username, _search.value.ifEmpty { null }, limit, offset)) }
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

    fun loadMore() {
        list.loadMore()
    }

    fun retry() {
        list.retry()
    }
}

data class ProfileState(
    val profile: ProfileDto? = null,
    val memberId: String? = null,
    val blocking: Boolean = false,
    val follow: Following? = null,
    val sort: StorySort = StorySort(WRITERS_ORDER),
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
) : ViewModel() {
    private val route = saved.toRoute<ProfileRoute>()
    private val _state = MutableStateFlow(
        ProfileState(sort = choices.sortOf(PROFILE_STORIES, StorySort(WRITERS_ORDER), profileSorts.map { it.value.by })),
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
        _state.update { it.copy(sort = sort) }
        stories.restart()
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
