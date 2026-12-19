package moe.fanfiction.app.offline

import android.text.format.Formatter
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemDialog
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.LastMember
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.Polaroid
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.dashedLine

data class DownloadItem(val download: Download, val place: ReadingStateDto?, val busy: Boolean, val problem: Throwable?)

data class DownloadsState(val loaded: Boolean = false, val items: List<DownloadItem> = emptyList())

@HiltViewModel
class DownloadsViewModel @Inject constructor(
    val downloads: DownloadRepository,
    places: ReadingPlaces,
    account: AccountRepository,
    member: LastMember,
) : ViewModel() {
    @OptIn(ExperimentalCoroutinesApi::class)
    private val placed = account.reader.flatMapLatest { member.id()?.let(places::of) ?: flowOf(emptyMap()) }

    val state: StateFlow<DownloadsState> = combine(downloads.all, placed, downloads.busy, downloads.failed) { all, places, busy, failed ->
        DownloadsState(loaded = true, items = all.map { DownloadItem(it, places[it.story.id], it.story.id in busy, failed[it.story.id]) })
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(), DownloadsState())

    fun update(storyId: String) {
        downloads.start(storyId, known = null)
    }

    fun remove(storyId: String) {
        viewModelScope.launch { downloads.remove(storyId) }
    }
}

@Composable
fun DownloadsTab(onOpen: (Destination) -> Unit, model: DownloadsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    var removing by rememberSaveable { mutableStateOf<String?>(null) }
    val context = LocalContext.current
    (val loaded, val items) = state
    val leaving = items.firstOrNull { it.download.story.id == removing }
    val failed = items.firstOrNull { it.problem != null }

    if (leaving != null) {
        ConfirmDialog(
            text = "Remove “${leaving.download.story.title}” from this phone? You can download it again for as long as the writer allows it.",
            yes = "Remove",
            no = "Keep it",
            onYes = {
                removing = null
                model.remove(leaving.download.story.id)
            },
            onNo = { removing = null },
        )
    }
    if (failed?.problem != null) {
        ProblemDialog("“${failed.download.story.title}” could not be updated.", failed.problem) { model.downloads.failureSeen(failed.download.story.id) }
    }

    LazyColumn(
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 20.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
        modifier = Modifier.fillMaxSize(),
    ) {
        if (loaded) {
            item(key = "top") {
                val size = Formatter.formatShortFileSize(context, items.sumOf { it.download.bytes })

                Text(
                    text = if (items.isEmpty()) {
                        "Nothing downloaded yet."
                    } else {
                        "You can read these with no connection. ${countOf(items.size, "story", "stories")}, $size."
                    },
                    style = SiteText.hand,
                )
            }
            items(items, key = { it.download.story.id }) { item ->
                DownloadedStory(item, onOpen, model::update) { removing = item.download.story.id }
            }
            item(key = "how") {
                TapedNote(Modifier.padding(horizontal = 8.dp)) {
                    Text("Writers choose whether a story can be downloaded. Look for Download on the story's page.", style = SiteText.small)
                }
            }
        }
    }
}

@Composable
private fun DownloadedStory(item: DownloadItem, onOpen: (Destination) -> Unit, onUpdate: (String) -> Unit, onRemove: () -> Unit) {
    (val download, val place, val busy) = item
    (val story, val downloadedAt, val changed) = download
    (val muted, val rule, val stamp) = Site.colours

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        modifier = Modifier.fillMaxWidth().dashedLine(rule).clickable { onOpen(Destination.Story(story.id)) }.padding(top = 12.dp),
    ) {
        story.coverThumbnailUrl?.let { Polaroid(it, 46.dp, tilt = -2f) }
        Column(Modifier.weight(1f)) {
            Text(story.title)
            Text(downloadLine(story, place), style = SiteText.hand, color = muted)
            Text(
                text = if (changed) "Changed since you downloaded it" else "Downloaded ${downloadedOn(downloadedAt)}",
                style = SiteText.hand,
                color = if (changed) stamp else muted,
            )
        }
        Column(verticalArrangement = Arrangement.spacedBy(8.dp), horizontalAlignment = Alignment.End) {
            if (busy) {
                SiteButton("Updating…", {}, primary = false, enabled = false)
            } else {
                if (changed) {
                    SiteButton("Update", { onUpdate(story.id) }, primary = false)
                }
                SiteButton("Remove", onRemove, primary = false)
            }
        }
    }
}
