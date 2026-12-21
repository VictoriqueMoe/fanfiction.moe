package moe.fanfiction.app.world

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

@HiltViewModel
class UniversesViewModel @Inject constructor(private val world: WorldRepository, audiences: Audiences, writing: WorldWriting) : ViewModel() {
    private val _search = MutableStateFlow("")
    private val _member = MutableStateFlow(false)
    val list = PagedList(viewModelScope, UniverseRowDto::id) { limit, offset -> world.universes(_search.value, limit, offset) }

    val search: StateFlow<String> = _search
    val member: StateFlow<Boolean> = _member
    val universes: StateFlow<PagedState<UniverseRowDto>> = list.state

    init {
        viewModelScope.launch {
            audiences.current.collect { audience ->
                _member.value = audience.memberId != null
                restart()
            }
        }
        viewModelScope.launch { writing.changed.collect { restart() } }
    }

    fun look(text: String) {
        if (text != _search.value) {
            _search.value = text
            restart()
        }
    }

    private fun restart() {
        list.clear()
        list.load()
    }
}

@Composable
fun UniversesScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: UniversesViewModel = hiltViewModel()) {
    val universes by model.universes.collectAsStateWithLifecycle()
    val searched by model.search.collectAsStateWithLifecycle()
    val search = rememberTextFieldState(searched)
    val member by model.member.collectAsStateWithLifecycle()
    val empty = when {
        searched.isNotEmpty() -> stringResource(R.string.world_nothing_matches, searched)
        member -> stringResource(R.string.world_no_universes_member)
        else -> stringResource(R.string.world_no_universes)
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.world_original_universes), Site.colours.mint, onBack, crumb = stringResource(R.string.world_browse)) {
            if (member) {
                SiteButton(stringResource(R.string.world_start_universe), { onOpen(Destination.StartUniverse) }, small = true)
            }
        }
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(stringResource(R.string.world_universes_about))
                    SearchBox(stringResource(R.string.world_search_universes), search, model::look)
                    if (universes.next > 0) {
                        Text(textOf(pluralWords(R.plurals.world_universes, universes.total)), style = SiteText.hand)
                    }
                }
            }
            pagedItems(
                state = universes,
                key = { it.id },
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
                onLogIn = onLogIn,
            ) { universe ->
                UniverseRow(universe, withOwner = true, { onOpen(Destination.Universe(universe.id)) })
            }
        }
    }
}
