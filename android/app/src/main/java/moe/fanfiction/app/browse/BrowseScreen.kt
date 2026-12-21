package moe.fanfiction.app.browse

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.BrowseDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.hardShadow
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

private val drawerShape = RoundedCornerShape(12.dp)
private val handleShape = RoundedCornerShape(bottomStart = 20.dp, bottomEnd = 20.dp)

data class BrowseState(val browse: BrowseDto? = null, val loading: Boolean = true, val problem: Throwable? = null)

@HiltViewModel
class BrowseViewModel @Inject constructor(private val browse: BrowseRepository, audiences: Audiences) : ViewModel() {
    private val _state = MutableStateFlow(BrowseState())
    private var loading: Job? = null

    val state: StateFlow<BrowseState> = _state

    init {
        viewModelScope.launch { audiences.current.collect { load() } }
    }

    fun load() {
        loading?.cancel()
        _state.update { it.copy(loading = true, problem = null) }
        loading = viewModelScope.launch {
            browse.browse()
                .onSuccess { _state.value = BrowseState(it, loading = false) }
                .onFailure { problem -> _state.update { it.copy(loading = false, problem = problem) } }
        }
    }
}

@Composable
fun BrowseScreen(onOpen: (Destination) -> Unit, onMenu: () -> Unit, onLogIn: () -> Unit, model: BrowseViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val browse, val loading, val problem) = state
    (val taro, val muted) = Site.colours

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.browse_title), taro, onBack = null) { SiteButton(stringResource(R.string.menu), onMenu, primary = false) }
        LazyVerticalGrid(
            columns = GridCells.Adaptive(150.dp),
            contentPadding = PaddingValues(start = 14.dp, end = 17.dp, top = 12.dp, bottom = 20.dp),
            horizontalArrangement = Arrangement.spacedBy(12.dp),
            verticalArrangement = Arrangement.spacedBy(13.dp),
            modifier = Modifier.fillMaxSize(),
        ) {
            item(span = { GridItemSpan(maxLineSpan) }) {
                SearchOpener { onOpen(Destination.Search()) }
            }
            if (problem != null) {
                item(span = { GridItemSpan(maxLineSpan) }) { ProblemView(problem, model::load, onLogIn) }
            } else if (browse == null && loading) {
                item(span = { GridItemSpan(maxLineSpan) }) { Text(stringResource(R.string.loading), color = muted) }
            }
            if (browse != null) {
                (val kinds, val universes, val noFandom) = browse

                itemsIndexed(kinds, key = { _, kind -> kind.slug }) { index, kind ->
                    Drawer(kind.name, textOf(pluralWords(R.plurals.fandoms, kind.categoryCount)), index) { onOpen(Destination.Kind(kind.slug)) }
                }
                item {
                    Drawer(
                        name = noFandom.name.ifEmpty { stringResource(R.string.browse_no_fandom) },
                        count = textOf(shownAndHidden(pluralWords(R.plurals.stories, noFandom.storyCount), noFandom.hiddenCount)),
                        position = kinds.size,
                    ) {
                        onOpen(Destination.NoFandom)
                    }
                }
                item(span = { GridItemSpan(maxLineSpan) }) {
                    Universes(universes) { onOpen(Destination.Universes) }
                }
            }
        }
    }
}

@Composable
private fun SearchOpener(onClick: () -> Unit) {
    (val paper, val ink, val muted) = Site.colours

    Text(
        text = stringResource(R.string.browse_search_everything),
        color = muted,
        modifier = Modifier
            .fillMaxWidth()
            .inkBorder(drawerShape, ink)
            .clip(drawerShape)
            .background(paper)
            .clickable(role = Role.Button, onClick = onClick)
            .defaultMinSize(minHeight = 52.dp)
            .padding(horizontal = 16.dp, vertical = 14.dp),
    )
}

@Composable
private fun Drawer(name: String, count: String, position: Int, onClick: () -> Unit) {
    (val paper, val ink, val hardShadow, val radish, val ice, val butter, val taro, val mint) = Site.colours
    val fills = listOf(radish, ice, butter, taro, mint)

    Column(
        horizontalAlignment = Alignment.CenterHorizontally,
        modifier = Modifier
            .fillMaxWidth()
            .hardShadow(drawerShape, hardShadow)
            .inkBorder(drawerShape, ink)
            .clip(drawerShape)
            .background(fills[position % fills.size])
            .clickable(role = Role.Button, onClick = onClick)
            .padding(horizontal = 10.dp, vertical = 16.dp),
    ) {
        Text(
            text = name,
            textAlign = TextAlign.Center,
            modifier = Modifier.inkBorder(RoundedCornerShape(0.dp), ink, 1.dp).background(paper).padding(horizontal = 10.dp, vertical = 3.dp),
        )
        Box(Modifier.padding(top = 3.dp, bottom = 6.dp).size(40.dp, 13.dp).inkBorder(handleShape, ink).background(paper, handleShape))
        Text(count, style = SiteText.hand, textAlign = TextAlign.Center)
    }
}

@Composable
private fun Universes(universes: FandomKindDto, onClick: () -> Unit) {
    (val categoryCount, val storyCount, val hiddenCount) = universes

    TapedNote(Modifier.padding(top = 10.dp).clickable(role = Role.Button, onClick = onClick), fill = Site.colours.mint) {
        Text(stringResource(R.string.browse_original_universes), style = SiteText.heading, modifier = Modifier.semantics { heading() })
        Text(
            stringResource(
                R.string.browse_universes_made,
                textOf(pluralWords(R.plurals.browse_worlds, categoryCount)),
                textOf(shownAndHidden(pluralWords(R.plurals.stories, storyCount), hiddenCount)),
            ),
        )
    }
}
