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
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText

@HiltViewModel
class UniversesViewModel @Inject constructor(private val world: WorldRepository, audiences: Audiences) : ViewModel() {
    private val _search = MutableStateFlow("")
    private val list = PagedList(viewModelScope, UniverseRowDto::id) { limit, offset -> world.universes(_search.value, limit, offset) }

    val search: StateFlow<String> = _search
    val universes: StateFlow<PagedState<UniverseRowDto>> = list.state

    init {
        viewModelScope.launch { audiences.current.collect { restart() } }
    }

    fun look(text: String) {
        if (text != _search.value) {
            _search.value = text
            restart()
        }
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
fun UniversesScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: UniversesViewModel = hiltViewModel()) {
    val universes by model.universes.collectAsStateWithLifecycle()
    val searched by model.search.collectAsStateWithLifecycle()
    val search = rememberTextFieldState(searched)

    Column(Modifier.fillMaxSize()) {
        PageHead("Original universes", Site.colours.mint, onBack, crumb = "Browse")
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("Worlds made here by writers on this site, most recently changed first.")
                    SearchBox("Search universes", search, model::look)
                    if (universes.next > 0) {
                        Text(countOf(universes.total, "universe", "universes"), style = SiteText.hand)
                    }
                }
            }
            pagedItems(
                state = universes,
                key = { it.id },
                empty = if (searched.isEmpty()) "No universes yet." else "Nothing matches “$searched”.",
                onMore = model::loadMore,
                onRetry = model::retry,
                onLogIn = onLogIn,
            ) { universe ->
                UniverseRow(universe, withOwner = true, { onOpen(Destination.Universe(universe.id)) })
            }
        }
    }
}
