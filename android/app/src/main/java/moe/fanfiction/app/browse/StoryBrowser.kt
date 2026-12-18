package moe.fanfiction.app.browse

import javax.inject.Inject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.settings.ListChoices
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.toPage
import moe.fanfiction.app.story.withPlace

private const val STORIES = "fandom-stories"

data class FilterOptions(
    val genres: List<String> = emptyList(),
    val languages: List<LanguageDto> = emptyList(),
    val cast: List<CastMemberDto> = emptyList(),
    val problem: Throwable? = null,
) {
    fun nameOf(character: String): String = cast.firstOrNull { it.id == character }?.name.orEmpty()

    fun languageOf(code: String): String = languages.firstOrNull { it.code == code }?.name ?: code
}

data class BrowsingState(
    val filters: StoryFilters = StoryFilters(),
    val sort: StorySort = StorySort(),
    val search: String = "",
    val audience: Audience = Audience(),
    val options: FilterOptions = FilterOptions(),
) {
    val chips: List<FilterChip>
        get() = filterChips(filters, audience.rating, options::nameOf, options::languageOf)

    val whyHidden: List<String>
        get() = hiddenReasons(audience, filters.rating, options::languageOf)
}

class StoryBrowser(
    private val scope: CoroutineScope,
    private val where: Map<String, String>,
    private val fandomId: String?,
    private val tools: StoryBrowsing,
    waits: Boolean,
) {
    private var wanted = !waits
    private val _state = MutableStateFlow(BrowsingState(sort = tools.choices.sortOf(STORIES, StorySort(), storySorts.map { it.value })))
    private val list = PagedList(scope, StoryDto::id) { limit, offset ->
        tools.account.known().fold(
            onSuccess = { tools.stories.list(query(), limit, offset).map { it.toPage() } },
            onFailure = { Result.failure(it) },
        )
    }

    val state: StateFlow<BrowsingState> = _state
    val stories: StateFlow<PagedState<StoryDto>> = list.state

    init {
        scope.launch {
            tools.audiences.current.collect(::shownTo)
        }
        scope.launch {
            tools.stories.placed.collect { placed -> list.change { withPlace(it, placed) } }
        }
    }

    fun shown() {
        if (!wanted) {
            wanted = true
            list.load()
        }
    }

    fun show(filters: StoryFilters, sort: StorySort) {
        tools.choices.remember(STORIES, sort)
        _state.update { it.copy(filters = filters, sort = sort) }
        restart()
    }

    fun search(text: String) {
        if (text != _state.value.search) {
            _state.update { it.copy(search = text) }
            restart()
        }
    }

    fun load() {
        list.load()
    }

    fun loadMore() {
        list.loadMore()
    }

    fun retry() {
        list.retry()
    }

    fun loadOptions() {
        scope.launch {
            val genres = tools.browse.genres()
            val languages = tools.browse.languages()
            val cast = if (fandomId == null) Result.success(emptyList()) else tools.browse.cast(fandomId)

            _state.update { state ->
                state.copy(
                    options = FilterOptions(
                        genres = genres.getOrDefault(state.options.genres),
                        languages = languages.getOrDefault(state.options.languages),
                        cast = cast.getOrDefault(state.options.cast),
                        problem = genres.exceptionOrNull() ?: languages.exceptionOrNull() ?: cast.exceptionOrNull(),
                    ),
                )
            }
        }
    }

    private fun shownTo(audience: Audience) {
        _state.update { state ->
            val usual = state.filters.rating == state.audience.rating
            val rating = if (usual) audience.rating else state.filters.rating

            state.copy(audience = audience, filters = state.filters.copy(rating = rating))
        }

        if (audience.languages.isNotEmpty()) {
            loadOptions()
        }
        restart()
    }

    private fun restart() {
        list.clear()
        if (wanted) {
            list.load()
        }
    }

    private fun query(): Map<String, String> = buildMap {
        (val filters, val sort, val search) = _state.value

        putAll(where)
        putAll(filters.toQuery())
        putAll(sort.toQuery())
        put("hidden", "1")
        if (search.isNotEmpty()) {
            put("search", search)
        }
    }
}

class StoryBrowsing @Inject constructor(
    val stories: StoryRepository,
    val browse: BrowseRepository,
    val account: AccountRepository,
    val audiences: Audiences,
    val choices: ListChoices,
) {
    fun of(scope: CoroutineScope, where: Map<String, String>, fandomId: String? = null, waits: Boolean = false) =
        StoryBrowser(scope, where, fandomId, this, waits)
}
