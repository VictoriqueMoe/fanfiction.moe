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
import androidx.compose.ui.res.stringResource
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
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.FandomRowDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.settings.ListChoices
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val FANDOMS = "fandoms"
private const val OTHER_SIGNS = "#"
private const val OTHER_KIND = "other"
private val letters = listOf("") + ('A'..'Z').map { "$it" } + OTHER_SIGNS
private val letterShape = RoundedCornerShape(10.dp)

private val fandomSorts = listOf(
    StorySort("popular") to R.string.browse_sort_most_stories,
    StorySort("popular", ascending = true) to R.string.browse_sort_fewest_stories,
    StorySort("followers") to R.string.browse_sort_most_followers,
    StorySort("followers", ascending = true) to R.string.browse_sort_fewest_followers,
    StorySort("name", ascending = true) to R.string.browse_sort_a_to_z,
    StorySort("name") to R.string.browse_sort_z_to_a,
    StorySort("created") to R.string.browse_sort_newest,
    StorySort("created", ascending = true) to R.string.browse_sort_oldest,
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
        KindState(sort = choices.sortOf(FANDOMS, StorySort("popular"), fandomSorts.map { it.first.by })),
    )
    val list = PagedList(viewModelScope, FandomRowDto::id) { limit, offset ->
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
    val empty = if (searched.isEmpty()) stringResource(R.string.browse_no_fandoms) else stringResource(R.string.browse_nothing_matches, searched)

    Column(Modifier.fillMaxSize()) {
        PageHead(kind?.name ?: stringResource(R.string.browse_fandoms), Site.colours.taro, onBack, crumb = stringResource(R.string.browse_title))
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
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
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
        SiteSheet(stringResource(R.string.browse_sort_by), { sorting = false }) {
            for ([value, label] in fandomSorts) {
                SiteRadio(stringResource(label), value == sort, {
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
                Text(stringResource(R.string.browse_other_kind_about), style = SiteText.small)
            }
            Text(
                text = textOf(
                    Joined(
                        listOf(pluralWords(R.plurals.fandoms, categoryCount), shownAndHidden(pluralWords(R.plurals.stories, storyCount), hiddenCount)),
                        ", ",
                    ),
                ),
                style = SiteText.hand,
            )
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            SearchBox(stringResource(R.string.browse_find_fandom), search, onSearch, Modifier.weight(1f))
            SiteButton(stringResource(R.string.browse_sort), { sorting = true }, Modifier.padding(top = 8.dp), primary = false)
        }
    }
}

@Composable
private fun Letters(chosen: String, onChoose: (String) -> Unit) {
    (val paper, val ink, val rule, val butter, val ice, val radish) = Site.colours
    val fills = listOf(butter, ice, radish)
    val otherSigns = stringResource(R.string.browse_other_signs)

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
                            contentDescription = otherSigns
                        }
                    }
                    .defaultMinSize(minWidth = 46.dp, minHeight = 46.dp)
                    .padding(8.dp),
            ) {
                Text(letter.ifEmpty { stringResource(R.string.browse_all_letters) })
            }
        }
    }
}

@Composable
private fun FandomRow(fandom: FandomRowDto, onClick: () -> Unit) {
    (val name, val status, val storyCount, val hiddenCount, val followerCount) = fandom
    (val ink, val muted, val rule, val ice) = Site.colours
    val stories = when {
        storyCount == 0 && hiddenCount > 0 -> words(R.string.browse_count_hidden, counted(hiddenCount))
        hiddenCount > 0 -> Joined(listOf(pluralWords(R.plurals.stories, storyCount), words(R.string.browse_count_hidden, counted(hiddenCount))), ", ")
        else -> pluralWords(R.plurals.stories, storyCount)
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
            Text(
                text = stringResource(R.string.browse_new_fandom),
                style = SiteText.small,
                color = ink,
                modifier = Modifier.background(ice, letterShape).padding(horizontal = 8.dp, vertical = 2.dp),
            )
        }
        Column(horizontalAlignment = Alignment.End) {
            Text(textOf(stories), style = SiteText.hand, color = muted)
            if (followerCount > 0) {
                Text(textOf(pluralWords(R.plurals.browse_followers, followerCount)), style = SiteText.hand, color = muted)
            }
        }
    }
}
