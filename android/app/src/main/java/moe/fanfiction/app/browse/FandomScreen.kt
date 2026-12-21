package moe.fanfiction.app.browse

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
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
import java.time.Instant
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.FandomRoute
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.follow.FollowButton
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowTools
import moe.fanfiction.app.follow.Following
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

private const val UNIVERSE = "universe"

data class FandomState(
    val fandom: FandomDto? = null,
    val kindName: String = "",
    val moved: Destination? = null,
    val problem: Throwable? = null,
)

fun movedTo(fandom: FandomDto): Destination? = when {
    fandom.mergedInto != null -> Destination.Fandom(fandom.mergedInto)
    fandom.kind == UNIVERSE -> Destination.Universe(fandom.id, "stories")
    else -> null
}

@HiltViewModel
class FandomViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val browse: BrowseRepository,
    browsing: StoryBrowsing,
    follows: FollowTools,
) : ViewModel() {
    private val id = saved.toRoute<FandomRoute>().id
    private val _state = MutableStateFlow(FandomState())

    val state: StateFlow<FandomState> = _state
    val follow: Following = follows.of(viewModelScope, FollowKind.Fandom, id)
    val browser: StoryBrowser = browsing.of(viewModelScope, mapOf("category" to id), id)

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }
        viewModelScope.launch {
            val fandom = browse.fandom(id).getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }

            _state.update { it.copy(fandom = fandom, moved = movedTo(fandom)) }
            browse.browse().onSuccess { (val kinds) ->
                _state.update { it.copy(kindName = kinds.firstOrNull { kind -> kind.slug == fandom.mediaType }?.name.orEmpty()) }
            }
        }
    }
}

@Composable
fun FandomScreen(
    onOpen: (Destination) -> Unit,
    onMoved: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    model: FandomViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    val browsing by model.browser.state.collectAsStateWithLifecycle()
    val stories by model.browser.stories.collectAsStateWithLifecycle()
    val search = rememberTextFieldState()
    (val fandom, val kindName, val moved, val problem) = state

    LaunchedEffect(moved) {
        moved?.let(onMoved)
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(fandom?.name ?: stringResource(R.string.browse_fandom), Site.colours.taro, onBack, crumb = kindName) {
            FollowButton(model.follow)
            if (fandom != null) {
                SiteButton(stringResource(R.string.browse_post_to, fandom.name), { onOpen(Destination.PostStory(fandom.id)) }, small = true)
            }
        }
        LazyColumn(
            contentPadding = PaddingValues(start = 14.dp, end = 14.dp, bottom = 20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp),
            modifier = Modifier.fillMaxSize(),
        ) {
            if (problem != null) {
                item(key = "problem") { ProblemView(problem, model::load, onLogIn) }
                return@LazyColumn
            }
            item(key = "about") { fandom?.let { AboutFandom(it) } }
            storyBrowser(model.browser, browsing, stories, search, Instant.now(), onOpen, onLogIn) {
                SiteButton(stringResource(R.string.browse_cast), { fandom?.let { onOpen(Destination.Cast(it.id)) } }, primary = false)
            }
        }
    }
}

@Composable
private fun AboutFandom(fandom: FandomDto) {
    (val aliases, val status) = fandom
    var naming by rememberSaveable { mutableStateOf(false) }

    if (aliases.isEmpty() && status != "unreviewed") {
        return
    }

    Column {
        if (status == "unreviewed") {
            TapedNote { Text(stringResource(R.string.browse_fandom_unreviewed)) }
        }
        if (aliases.isNotEmpty()) {
            TextButton(
                text = if (naming) stringResource(R.string.browse_hide_other_names) else textOf(pluralWords(R.plurals.browse_also_known_as, aliases.size)),
                onClick = { naming = !naming },
            )
            if (naming) {
                Text(aliases.joinToString(", "), style = SiteText.small)
            }
        }
    }
}

@HiltViewModel
class NoFandomViewModel @Inject constructor(browsing: StoryBrowsing) : ViewModel() {
    val browser: StoryBrowser = browsing.of(viewModelScope, mapOf("no_fandom" to "1"))
}

@Composable
fun NoFandomScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: NoFandomViewModel = hiltViewModel()) {
    val browsing by model.browser.state.collectAsStateWithLifecycle()
    val stories by model.browser.stories.collectAsStateWithLifecycle()
    val search = rememberTextFieldState()

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.browse_no_fandom), Site.colours.taro, onBack, crumb = stringResource(R.string.browse_title))
        LazyColumn(
            contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 8.dp, bottom = 20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp),
            modifier = Modifier.fillMaxSize(),
        ) {
            item(key = "about") { Text(stringResource(R.string.browse_no_fandom_about)) }
            storyBrowser(model.browser, browsing, stories, search, Instant.now(), onOpen, onLogIn)
        }
    }
}
