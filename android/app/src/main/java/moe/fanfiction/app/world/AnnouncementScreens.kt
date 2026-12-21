package moe.fanfiction.app.world

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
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
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.AnnouncementRoute
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentRepository
import moe.fanfiction.app.comment.Commented
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf

private val sides = Modifier.padding(horizontal = 16.dp)

fun withComments(announcement: AnnouncementDto, change: Commented): AnnouncementDto {
    (val target, val by) = change

    return if (target.kind == CommentKind.Announcement && target.id == announcement.id) {
        announcement.copy(commentCount = maxOf(0, announcement.commentCount + by))
    } else {
        announcement
    }
}

@HiltViewModel
class AnnouncementsViewModel @Inject constructor(private val world: WorldRepository, comments: CommentRepository) : ViewModel() {
    val list = PagedList(viewModelScope, AnnouncementDto::id, world::announcements)

    val announcements: StateFlow<PagedState<AnnouncementDto>> = list.state

    init {
        list.load()
        viewModelScope.launch { world.sawLatestAnnouncement() }
        viewModelScope.launch {
            comments.commented.collect { change -> list.change { rows -> rows.map { withComments(it, change) } } }
        }
    }
}

@Composable
fun AnnouncementsScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: AnnouncementsViewModel = hiltViewModel()) {
    val announcements by model.announcements.collectAsStateWithLifecycle()
    val empty = stringResource(R.string.world_nothing_announced)

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.world_announcements), Site.colours.butter, onBack)
        LazyColumn(
            contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 24.dp),
            modifier = Modifier.fillMaxSize().navigationBarsPadding(),
        ) {
            item(key = "about") {
                Text(stringResource(R.string.world_announcements_about), modifier = Modifier.padding(bottom = 12.dp))
            }
            pagedItems(
                state = announcements,
                key = { it.id },
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
                onLogIn = onLogIn,
            ) { announcement ->
                AnnouncementRow(announcement) { onOpen(Destination.Announcement(announcement.id)) }
            }
        }
    }
}

@Composable
private fun AnnouncementRow(announcement: AnnouncementDto, onClick: () -> Unit) {
    (val title, val excerpt, val pinned, val commentCount) = announcement
    (val muted, val rule) = Site.colours

    Column(
        verticalArrangement = Arrangement.spacedBy(4.dp),
        modifier = Modifier.fillMaxWidth().dashedLine(rule).clickable(onClick = onClick).padding(vertical = 12.dp),
    ) {
        if (pinned) {
            Stamp(stringResource(R.string.world_pinned))
        }
        Text(title, style = SiteText.body.copy(fontWeight = FontWeight.Bold))
        Text(textOf(Joined(listOf(announcedLine(announcement), pluralWords(R.plurals.comments, commentCount)), ", ")), style = SiteText.hand, color = muted)
        Text(excerpt, style = SiteText.small, maxLines = 3, overflow = TextOverflow.Ellipsis)
    }
}

data class AnnouncementState(val announcement: AnnouncementDto? = null, val body: List<Block> = emptyList(), val problem: Throwable? = null)

@HiltViewModel
class AnnouncementViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val world: WorldRepository,
    comments: CommentRepository,
) : ViewModel() {
    private val id = saved.toRoute<AnnouncementRoute>().id
    private val _state = MutableStateFlow(AnnouncementState())

    val state: StateFlow<AnnouncementState> = _state

    init {
        load()
        viewModelScope.launch {
            comments.commented.collect { change -> _state.update { it.copy(announcement = it.announcement?.let { shown -> withComments(shown, change) }) } }
        }
    }

    fun load() {
        _state.value = AnnouncementState()
        viewModelScope.launch {
            world.announcement(id)
                .onSuccess { announcement ->
                    val body = withContext(Dispatchers.Default) { richText(markdownHtml(announcement.body), BuildConfig.BASE_URL) }
                    _state.value = AnnouncementState(announcement, body)
                    world.sawAnnouncement(announcement)
                }
                .onFailure { _state.value = AnnouncementState(problem = it) }
        }
    }
}

@Composable
fun AnnouncementScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: AnnouncementViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val announcement, val body, val problem) = state

    Column(Modifier.fillMaxSize()) {
        PageHead(announcement?.title ?: stringResource(R.string.world_announcement), Site.colours.butter, onBack, crumb = stringResource(R.string.world_announcements))
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.fillMaxSize().navigationBarsPadding()) {
            when {
                problem != null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                announcement == null -> item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
                else -> {
                    item(key = "by") { Text(textOf(announcedLine(announcement)), style = SiteText.hand, color = Site.colours.muted, modifier = sides) }
                    items(body) { block -> BlockView(block, SiteText.body, sides) }
                    item(key = "comments") {
                        (val id, val title, val commentCount) = announcement

                        CommentsLink(stringResource(R.string.world_comments), commentCount, { onOpen(Destination.Comments(CommentKind.Announcement, id, title = title)) }, sides)
                    }
                }
            }
        }
    }
}
