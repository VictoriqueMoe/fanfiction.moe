package moe.fanfiction.app.browse

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.KindRoute
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.FandomRowDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.paging.storiesShown
import moe.fanfiction.app.settings.ListChoices
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.inkBorder

private const val FANDOMS = "fandoms"
private const val OTHER_SIGNS = "#"
private const val OTHER_KIND = "other"
private val letters = listOf("") + ('A'..'Z').map { "$it" } + OTHER_SIGNS
private val letterShape = RoundedCornerShape(10.dp)

private val fandomSorts = listOf(
    Choice(StorySort("popular"), "Most stories"),
    Choice(StorySort("popular", ascending = true), "Fewest stories"),
    Choice(StorySort("followers"), "Most followers"),
    Choice(StorySort("followers", ascending = true), "Fewest followers"),
    Choice(StorySort("name", ascending = true), "A to Z"),
    Choice(StorySort("name"), "Z to A"),
    Choice(StorySort("created"), "Newest"),
    Choice(StorySort("created", ascending = true), "Oldest"),
)

data class KindState(
    val kind: FandomKindDto? = null,
    val letter: String = "",
    val sort: StorySort = StorySort("popular"),
    val search: String = "",
)

@HiltViewModel
class KindViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val browse: BrowseRepository,
    private val choices: ListChoices,
    audiences: Audiences,
) : ViewModel() {
    private val slug = saved.toRoute<KindRoute>().slug
    private val _state = MutableStateFlow(
        KindState(sort = choices.sortOf(FANDOMS, StorySort("popular"), fandomSorts.map { it.value.by })),
    )
    private val list = PagedList(viewModelScope, FandomRowDto::id) { limit, offset ->
        (val letter, val sort, val search) = _state.value

        browse.fandoms(slug, letter, sort, search, limit, offset).map { (val kind, val categories, val total) ->
            _state.update { it.copy(kind = kind) }
            Page(categories, total)
        }
    }

    val state: StateFlow<KindState> = _state
    val fandoms: StateFlow<PagedState<FandomRowDto>> = list.state

    init {
        viewModelScope.launch { audiences.current.collect { restart() } }
    }

    fun search(text: String) {
        if (text != _state.value.search) {
            _state.update { it.copy(search = text) }
            restart()
        }
    }

    fun startingWith(letter: String) {
        _state.update { it.copy(letter = letter) }
        restart()
    }

    fun sortBy(sort: StorySort) {
        choices.remember(FANDOMS, sort)
        _state.update { it.copy(sort = sort) }
        restart()
    }

    fun loadMore() {
        list.loadMore()
    }

    fun retry() {
        list.retry()
    }

    private fun restart() {
        list.clear()
        list.load()
    }
}

@Composable
fun KindScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: KindViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val fandoms by model.fandoms.collectAsStateWithLifecycle()
    val search = rememberTextFieldState()
    (val kind, val letter, val sort, val searched = search) = state

    Column(Modifier.fillMaxSize()) {
        PageHead(kind?.name ?: "Fandoms", Site.colours.taro, onBack, crumb = "Browse")
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 8.dp, bottom = 20.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                KindTop(kind, sort, search, model::search, model::sortBy)
            }
            item(key = "letters") {
                Letters(letter, model::startingWith)
            }
            pagedItems(
                state = fandoms,
                key = { it.id },
                empty = if (searched.isEmpty()) "No fandoms here yet." else "Nothing matches “$searched”.",
                onMore = model::loadMore,
                onRetry = model::retry,
                onLogIn = onLogIn,
            ) { fandom ->
                FandomRow(fandom) { onOpen(Destination.Fandom(fandom.id)) }
            }
        }
    }
}

@Composable
private fun KindTop(
    kind: FandomKindDto?,
    sort: StorySort,
    search: TextFieldState,
    onSearch: (String) -> Unit,
    onSort: (StorySort) -> Unit,
) {
    var sorting by rememberSaveable { mutableStateOf(false) }

    if (sorting) {
        SiteSheet("Sort by", { sorting = false }) {
            for ((val value, val label) in fandomSorts) {
                SiteRadio(label, value == sort, {
                    sorting = false
                    onSort(value)
                })
            }
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        if (kind != null) {
            (val slug, val categoryCount, val storyCount, val hiddenCount) = kind

            if (slug == OTHER_KIND) {
                Text("Fandoms that fit none of the other kinds, such as podcasts, VTubers, myths and religions, and real people.", style = SiteText.small)
            }
            Text("${countOf(categoryCount, "fandom", "fandoms")}, ${storiesShown(storyCount, hiddenCount)}", style = SiteText.hand)
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            SearchBox("Find a fandom by any name", search, onSearch, Modifier.weight(1f))
            SiteButton("Sort", { sorting = true }, Modifier.padding(top = 8.dp), primary = false)
        }
    }
}

@Composable
private fun Letters(chosen: String, onChoose: (String) -> Unit) {
    (val paper, val ink, val rule, val butter, val ice, val radish) = Site.colours
    val fills = listOf(butter, ice, radish)

    LazyRow(horizontalArrangement = Arrangement.spacedBy(6.dp), contentPadding = PaddingValues(vertical = 10.dp, horizontal = 1.dp)) {
        itemsIndexed(letters) { index, letter ->
            val on = letter == chosen

            Box(
                contentAlignment = Alignment.Center,
                modifier = Modifier
                    .inkBorder(letterShape, if (on) ink else rule, if (on) 2.dp else 1.dp)
                    .clip(letterShape)
                    .background(if (on) paper else fills[index % fills.size])
                    .selectable(selected = on, role = Role.Tab) { onChoose(letter) }
                    .semantics {
                        if (letter == OTHER_SIGNS) {
                            contentDescription = "Names that do not start with A to Z"
                        }
                    }
                    .defaultMinSize(minWidth = 46.dp, minHeight = 46.dp)
                    .padding(8.dp),
            ) {
                Text(letter.ifEmpty { "All" })
            }
        }
    }
}

@Composable
private fun FandomRow(fandom: FandomRowDto, onClick: () -> Unit) {
    (val name, val status, val storyCount, val hiddenCount, val followerCount) = fandom
    (val ink, val muted, val rule, val ice) = Site.colours
    val stories = when {
        storyCount == 0 && hiddenCount > 0 -> "${counted(hiddenCount)} hidden"
        hiddenCount > 0 -> "${countOf(storyCount, "story", "stories")}, ${counted(hiddenCount)} hidden"
        else -> countOf(storyCount, "story", "stories")
    }

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .fillMaxWidth()
            .dashedLine(rule)
            .clickable(onClick = onClick)
            .defaultMinSize(minHeight = 52.dp)
            .padding(vertical = 10.dp),
    ) {
        Text(name, maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
        if (status == "unreviewed") {
            Text("new", style = SiteText.small, color = ink, modifier = Modifier.background(ice, letterShape).padding(horizontal = 8.dp, vertical = 2.dp))
        }
        Column(horizontalAlignment = Alignment.End) {
            Text(stories, style = SiteText.hand, color = muted)
            if (followerCount > 0) {
                Text(countOf(followerCount, "follower", "followers"), style = SiteText.hand, color = muted)
            }
        }
    }
}
