package moe.fanfiction.app.gif

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil3.compose.AsyncImage
import javax.inject.Inject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.GifFavouriteDto
import moe.fanfiction.app.R
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SiteToggle
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.textOf

private const val COLUMNS = 2
private val tileShape = RoundedCornerShape(10.dp)
private val shelves = listOf(GifShelf.Find to R.string.gif_find, GifShelf.Favourites to R.string.gif_favourites)

enum class GifShelf {
    Find,
    Favourites,
}

data class GifState(
    val open: Boolean = false,
    val shelf: GifShelf = GifShelf.Find,
    val found: List<GifFavouriteDto>? = null,
    val favourites: List<GifFavouriteDto> = emptyList(),
    val problem: Throwable? = null,
    val keeping: Set<String> = emptySet(),
    val keepProblem: Throwable? = null,
)

class GifPicking(private val scope: CoroutineScope, private val gifs: GifRepository) {
    private val _state = MutableStateFlow(GifState())
    private var finding: Job? = null

    val state: StateFlow<GifState> = _state

    fun open() {
        _state.value = GifState(open = true)
        find("")
        scope.launch {
            gifs.favourites().onSuccess { favourites -> _state.update { it.copy(favourites = favourites) } }
        }
    }

    fun close() {
        finding?.cancel()
        _state.value = GifState()
    }

    fun show(shelf: GifShelf) {
        _state.update { it.copy(shelf = shelf) }
    }

    fun find(text: String) {
        finding?.cancel()
        _state.update { it.copy(problem = null) }
        finding = scope.launch {
            gifs.find(text)
                .onSuccess { found -> _state.update { it.copy(found = found) } }
                .onFailure { problem -> _state.update { it.copy(found = null, problem = problem) } }
        }
    }

    fun toggle(gif: GifFavouriteDto) {
        val kept = _state.value.favourites.any { it.giphyId == gif.giphyId }

        if (gif.giphyId in _state.value.keeping) {
            return
        }

        _state.update { it.copy(keeping = it.keeping + gif.giphyId, keepProblem = null) }
        scope.launch {
            val changed = gifs.keep(gif, !kept)

            _state.update { state ->
                val favourites = when {
                    changed.isFailure -> state.favourites
                    kept -> state.favourites.filter { it.giphyId != gif.giphyId }
                    else -> listOf(gif) + state.favourites
                }

                state.copy(favourites = favourites, keeping = state.keeping - gif.giphyId, keepProblem = changed.exceptionOrNull())
            }
        }
    }
}

class GifTools @Inject constructor(private val gifs: GifRepository) {
    fun of(scope: CoroutineScope) = GifPicking(scope, gifs)
}

@Composable
fun GifSheet(picking: GifPicking, onPick: (String) -> Unit) {
    val state by picking.state.collectAsStateWithLifecycle()
    (val open, val shelf, val found, val favourites, val problem, val keeping, val keepProblem) = state

    if (!open) {
        return
    }

    val typed = rememberTextFieldState()
    val finding = shelf == GifShelf.Find
    val gifs = if (finding) found.orEmpty() else favourites
    val kept = favourites.map { it.giphyId }.toSet()
    (val muted, val danger) = Site.colours

    SiteSheet(stringResource(R.string.gif_add), picking::close) {
        SiteChoices(shelves.map { [value, label] -> Choice(value, stringResource(label)) }, shelf, picking::show)
        if (finding) {
            SearchBox(stringResource(R.string.gif_search), typed, picking::find)
            Text(stringResource(R.string.gif_search_hint), style = SiteText.small, color = muted)
        }
        when {
            finding && problem is ApiError.NotFound -> Text(stringResource(R.string.gif_not_set_up))
            finding && problem != null -> Text(stringResource(R.string.gif_not_loaded), color = danger)
            finding && found == null -> Text(stringResource(R.string.loading), color = muted)
            finding && gifs.isEmpty() -> Text(stringResource(R.string.gif_none_match))
            gifs.isEmpty() -> Text(stringResource(R.string.gif_no_favourites))
        }
        if (keepProblem != null) {
            Text(stringResource(R.string.gif_favourite_not_changed, textOf(problemOf(keepProblem).text)), color = danger)
        }
        for (row in gifs.chunked(COLUMNS)) {
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                for (gif in row) {
                    (val giphyId, val url) = gif

                    GifTile(
                        gif = gif,
                        kept = giphyId in kept,
                        busy = giphyId in keeping,
                        onPick = {
                            picking.close()
                            onPick(url)
                        },
                        onKeep = { picking.toggle(gif) },
                        modifier = Modifier.weight(1f),
                    )
                }
                if (row.size < COLUMNS) {
                    Spacer(Modifier.weight(1f))
                }
            }
        }
        Text(stringResource(R.string.gif_from_giphy), style = SiteText.small, color = muted)
    }
}

@Composable
private fun GifTile(gif: GifFavouriteDto, kept: Boolean, busy: Boolean, onPick: () -> Unit, onKeep: () -> Unit, modifier: Modifier) {
    (val title, val previewUrl, val width, val height) = gif
    val shaped = if (width > 0 && height > 0) Modifier.aspectRatio(width.toFloat() / height) else Modifier.aspectRatio(1f)

    Column(modifier, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        AsyncImage(
            model = previewUrl,
            contentDescription = if (title.isEmpty()) stringResource(R.string.gif_use_this) else stringResource(R.string.gif_use_named, title),
            contentScale = ContentScale.Crop,
            modifier = Modifier
                .fillMaxWidth()
                .then(shaped)
                .inkBorder(tileShape, Site.colours.ink)
                .clip(tileShape)
                .clickable(role = Role.Button, onClick = onPick),
        )
        SiteToggle(stringResource(R.string.gif_favourite), kept, onKeep, Modifier.fillMaxWidth(), enabled = !busy)
    }
}
