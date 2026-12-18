package moe.fanfiction.app.search

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.ALL_RATINGS
import moe.fanfiction.app.browse.Audience
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.browse.hiddenReasons
import moe.fanfiction.app.net.dto.FacetsDto
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.toPage
import moe.fanfiction.app.story.withPlace

private const val ENOUGH_LETTERS = 2
private const val SHOWN = "shown"

data class SearchState(
    val asked: SearchRoute = SearchRoute(),
    val shown: Boolean = false,
    val typed: String = "",
    val suggestions: List<SearchResultDto> = emptyList(),
    val problem: Throwable? = null,
    val places: List<SearchResultDto> = emptyList(),
    val facets: FacetsDto = FacetsDto(),
    val languages: List<LanguageDto> = emptyList(),
    val audience: Audience = Audience(),
) {
    val typing: Boolean
        get() = !shown || typed != asked.q

    val chips: List<SearchChip>
        get() = searchChips(asked, facets, ::languageOf)

    val narrowings: List<Narrowing>
        get() = narrowings(asked, facets, ::languageOf)

    val whyHidden: List<String>
        get() = hiddenReasons(audience.copy(rating = ALL_RATINGS), asked.rating.ifEmpty { ALL_RATINGS }, ::languageOf)

    fun languageOf(code: String): String = languages.firstOrNull { it.code == code }?.name ?: code
}

@HiltViewModel
class SearchViewModel @Inject constructor(
    private val saved: SavedStateHandle,
    private val browse: BrowseRepository,
    private val stories: StoryRepository,
    private val account: AccountRepository,
    audiences: Audiences,
) : ViewModel() {
    private val first = saved.toRoute<SearchRoute>()
    private val _state = MutableStateFlow(
        SearchState(asked = first, shown = saved.get<Boolean>(SHOWN) ?: first.chosen().isNotEmpty(), typed = first.q),
    )
    private var suggesting: Job? = null
    private var placing: Job? = null

    private val list = PagedList(viewModelScope, StoryDto::id) { limit, offset ->
        account.known().fold(
            onSuccess = {
                stories.list(_state.value.asked.toQuery(), limit, offset).map { found ->
                    if (offset == 0) {
                        _state.update { it.copy(facets = found.facets ?: FacetsDto()) }
                    }
                    found.toPage()
                }
            },
            onFailure = { Result.failure(it) },
        )
    }

    val state: StateFlow<SearchState> = _state
    val results: StateFlow<PagedState<StoryDto>> = list.state

    init {
        viewModelScope.launch {
            browse.languages().onSuccess { languages -> _state.update { it.copy(languages = languages) } }
        }
        viewModelScope.launch {
            stories.placed.collect { placed -> list.change { withPlace(it, placed) } }
        }
        viewModelScope.launch {
            audiences.current.collect { audience ->
                _state.update { it.copy(audience = audience) }
                if (_state.value.shown) {
                    find()
                }
            }
        }
    }

    fun type(text: String) {
        _state.update { it.copy(typed = text, problem = null) }
        suggesting?.cancel()

        if (text.length < ENOUGH_LETTERS || !_state.value.typing) {
            _state.update { it.copy(suggestions = emptyList()) }
            return
        }

        suggesting = viewModelScope.launch {
            browse.suggestions(text)
                .onSuccess { found -> _state.update { it.copy(suggestions = found) } }
                .onFailure { problem -> _state.update { it.copy(suggestions = emptyList(), problem = problem) } }
        }
    }

    fun ask(asked: SearchRoute) {
        for ([name, value] in asked.fields()) {
            saved[name] = value
        }
        saved[SHOWN] = true
        suggesting?.cancel()
        _state.update { it.copy(asked = asked, shown = true, typed = asked.q, suggestions = emptyList(), problem = null) }
        find()
    }

    fun loadMore() {
        list.loadMore()
    }

    fun retry() {
        list.retry()
    }

    private fun find() {
        val words = _state.value.asked.q

        list.clear()
        list.load()
        placing?.cancel()
        _state.update { it.copy(places = emptyList()) }

        if (words.length >= ENOUGH_LETTERS) {
            placing = viewModelScope.launch {
                browse.places(words).onSuccess { found -> _state.update { it.copy(places = found) } }
            }
        }
    }
}
