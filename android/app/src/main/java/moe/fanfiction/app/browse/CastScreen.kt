package moe.fanfiction.app.browse

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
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
import kotlinx.coroutines.launch
import moe.fanfiction.app.CastRoute
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.world.WorldWriting

data class CastState(
    val fandom: String = "",
    val cast: List<CastMemberDto> = emptyList(),
    val loading: Boolean = true,
    val problem: Throwable? = null,
)

fun castNamed(cast: List<CastMemberDto>, text: String): List<CastMemberDto> = cast.filter { (val name, val aliases) ->
    name.contains(text, ignoreCase = true) || aliases.any { it.contains(text, ignoreCase = true) }
}

@HiltViewModel
class CastViewModel @Inject constructor(saved: SavedStateHandle, private val browse: BrowseRepository, writing: WorldWriting) : ViewModel() {
    private val id = saved.toRoute<CastRoute>().fandomId
    private val _state = MutableStateFlow(CastState())

    val state: StateFlow<CastState> = _state

    init {
        load()
        viewModelScope.launch {
            writing.changed.collect { changed ->
                if (changed == id) {
                    load()
                }
            }
        }
    }

    fun load() {
        _state.value = CastState()
        viewModelScope.launch {
            val fandom = browse.fandom(id)
            val cast = browse.cast(id)

            _state.value = CastState(
                fandom = fandom.getOrNull()?.name.orEmpty(),
                cast = cast.getOrDefault(emptyList()),
                loading = false,
                problem = fandom.exceptionOrNull() ?: cast.exceptionOrNull(),
            )
        }
    }
}

@Composable
fun CastScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: CastViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val search = rememberTextFieldState()
    (val fandom, val cast, val loading, val problem) = state
    val shown = castNamed(cast, search.text.trim().toString())

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.browse_cast), Site.colours.mint, onBack, crumb = fandom)
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 8.dp, bottom = 20.dp), modifier = Modifier.fillMaxSize()) {
            when {
                problem != null -> item { ProblemView(problem, model::load, onLogIn) }
                loading -> item { Text(stringResource(R.string.loading), color = Site.colours.muted) }
                cast.isEmpty() -> item { Text(stringResource(R.string.browse_no_characters)) }
                else -> item(key = "top") {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.padding(bottom = 12.dp)) {
                        Text(textOf(pluralWords(R.plurals.characters, cast.size)), style = SiteText.hand)
                        SiteField(stringResource(R.string.browse_find_character), search)
                    }
                }
            }
            items(shown, key = { it.id }) { member ->
                Text(
                    text = textOf(castName(member)),
                    modifier = Modifier
                        .fillMaxWidth()
                        .dashedLine(Site.colours.rule)
                        .clickable { onOpen(destinationOf("/characters/${member.id}")) }
                        .defaultMinSize(minHeight = 50.dp)
                        .padding(vertical = 13.dp),
                )
            }
            if (cast.isNotEmpty() && shown.isEmpty()) {
                item { Text(stringResource(R.string.browse_no_character_named)) }
            }
        }
    }
}
