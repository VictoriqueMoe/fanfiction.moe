package moe.fanfiction.app.world

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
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
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.SeriesRoute
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.follow.FollowButton
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowTools
import moe.fanfiction.app.follow.Following
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.story.StoryCard
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.linked
import moe.fanfiction.app.story.withPlace
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.richText

private val sides = Modifier.padding(horizontal = 14.dp)

data class SeriesState(val series: SeriesDto? = null, val memberId: String? = null, val problem: Throwable? = null)

@HiltViewModel
class SeriesViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val world: WorldRepository,
    audiences: Audiences,
    stories: StoryRepository,
    follows: FollowTools,
) : ViewModel() {
    private val id = saved.toRoute<SeriesRoute>().id
    private val _state = MutableStateFlow(SeriesState())
    private var loading: Job? = null

    val state: StateFlow<SeriesState> = _state
    val follow: Following = follows.of(viewModelScope, FollowKind.Series, id)

    init {
        viewModelScope.launch {
            audiences.current.collect { audience ->
                _state.update { it.copy(memberId = audience.memberId) }
                load()
            }
        }
        viewModelScope.launch {
            stories.placed.collect { placed ->
                _state.update { state -> state.copy(series = state.series?.let { it.copy(stories = withPlace(it.stories, placed)) }) }
            }
        }
    }

    fun load() {
        loading?.cancel()
        _state.update { it.copy(problem = null) }
        loading = viewModelScope.launch {
            world.series(id)
                .onSuccess { series -> _state.update { it.copy(series = series) } }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }
}

@Composable
fun SeriesScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: SeriesViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val series, val memberId, val problem) = state
    val now = Instant.now()

    Column(Modifier.fillMaxSize()) {
        PageHead(series?.title ?: "Series", Site.colours.taro, onBack, crumb = series?.let { "A series by ${writerName(it.author)}" }.orEmpty()) {
            if (series != null && series.author.id != memberId) {
                FollowButton(model.follow)
            }
        }
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.fillMaxSize()) {
            when {
                problem != null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                series == null -> item { Text("Loading…", color = Site.colours.muted, modifier = sides) }
                else -> {
                    item(key = "about") { AboutSeries(series) }
                    itemsIndexed(series.stories, key = { _, story -> story.id }) { index, story ->
                        Column(sides, verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            Text("Part ${index + 1}", style = SiteText.heading, modifier = Modifier.semantics { heading() })
                            StoryCard(story, now, index, onOpen)
                        }
                    }
                    if (series.stories.isEmpty() && series.hiddenCount == 0) {
                        item { Text("No parts yet.", modifier = sides) }
                    }
                }
            }
        }
    }
}

@Composable
private fun AboutSeries(series: SeriesDto) {
    (val title, val author, val summary, val coverImageUrl, val coverCaption) = series
    val about = remember(summary) { richText(summary, BuildConfig.BASE_URL, findLinks = true) }

    Column(sides, verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            if (!coverImageUrl.isNullOrEmpty()) {
                Portrait(coverImageUrl, title, 110.dp)
            }
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(linked(listOf(Word("By "), Word(writerName(author), "/users/${author.username}"))))
                Text(partsLine(series), style = SiteText.hand, color = Site.colours.muted)
                if (!coverImageUrl.isNullOrEmpty()) {
                    Text(linked(captionWords(coverCaption, title)), style = SiteText.hand)
                }
            }
        }
        for (block in about) {
            BlockView(block, SiteText.body)
        }
    }
}
