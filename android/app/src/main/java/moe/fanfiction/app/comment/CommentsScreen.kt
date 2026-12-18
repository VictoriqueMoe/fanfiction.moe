package moe.fanfiction.app.comment

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import java.time.Instant
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemDialog
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.net.dto.MediaDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.people.ReportSheet
import moe.fanfiction.app.story.AdultQuestion
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.BackPage
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.PictureViewer
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.inkBorder

private const val ROWS_ABOVE = 1
private val linkShape = RoundedCornerShape(12.dp)
private val storyKinds = setOf(CommentKind.Story, CommentKind.Chapter)

@Composable
fun CommentsLink(heading: String, count: Int?, onClick: () -> Unit, modifier: Modifier = Modifier) {
    (val ink, val ice) = Site.colours

    FlowRow(
        horizontalArrangement = Arrangement.SpaceBetween,
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = modifier
            .fillMaxWidth()
            .inkBorder(linkShape, ink)
            .clip(linkShape)
            .background(ice)
            .clickable(role = Role.Button, onClick = onClick)
            .defaultMinSize(minHeight = 50.dp)
            .padding(horizontal = 14.dp, vertical = 12.dp),
    ) {
        Text(heading)
        if (count != null) {
            Text(counted(count), style = SiteText.hand)
        }
    }
}

@Composable
fun CommentsScreen(
    onOpen: (Destination) -> Unit,
    onPage: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    model: CommentsViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()

    when (val now = state) {
        CommentsState.Loading -> BackPage(onBack) { Text("Loading comments…", color = Site.colours.muted) }
        is CommentsState.Failed -> BackPage(onBack) { ProblemView(now.problem, model::load, onLogIn) }
        is CommentsState.AskAdult -> AdultQuestion(now.rating, model::answerAdult, onBack)
        is CommentsState.Showing -> CommentsPage(now, model, onOpen, onPage, onBack, onLogIn)
    }
}

@Composable
private fun CommentsPage(
    showing: CommentsState.Showing,
    model: CommentsViewModel,
    onOpen: (Destination) -> Unit,
    onPage: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
) {
    (val kind, val crumb, val page, val memberId, val canWrite) = showing
    val threads by model.threads.collectAsStateWithLifecycle()
    val shown by model.shown.collectAsStateWithLifecycle()
    val action by model.action.collectAsStateWithLifecycle()
    val previews by model.previews.collectAsStateWithLifecycle()
    val looking by model.looking.collectAsStateWithLifecycle()
    val marked by model.marked.collectAsStateWithLifecycle()
    val scrollTo by model.scrollTo.collectAsStateWithLifecycle()
    val writing by model.writing.collectAsStateWithLifecycle()
    val list = rememberLazyListState()
    val now = remember { Instant.now() }
    var deleting by rememberSaveable { mutableStateOf("") }
    var viewing by rememberSaveable { mutableStateOf("") }
    val doomed = shown.firstOrNull { it.reply.comment.id == deleting }?.reply?.comment
    val opened = shown.firstNotNullOfOrNull { row -> row.reply.comment.media.firstOrNull { it.mediaUrl == viewing } }
    val buttons = remember(model) {
        CommentActions(
            onLike = model::toggleLike,
            onLikers = model::showLikers,
            onReply = { model.write(it) },
            onEdit = model::edit,
            onDelete = { deleting = it.id },
            onReport = model::report,
            onPicture = { viewing = it.mediaUrl },
            onPreview = model::preview,
        )
    }
    val drafting = writing

    LaunchedEffect(scrollTo, shown) {
        val row = shown.indexOfFirst { it.reply.comment.id == scrollTo }

        if (row >= 0) {
            list.animateScrollToItem(row + ROWS_ABOVE)
            model.scrolled()
        }
    }

    if (drafting != null) {
        WritePage(showing, drafting, shown, threads.loading, model, onLogIn)
        return
    }

    action.problem?.let { (val what, val error) -> ProblemDialog(what, error, model::problemSeen) }
    ReportSheet(model.reporting)
    LikersSheet(model, onLogIn) { username ->
        model.hideLikers()
        onOpen(Destination.Profile(username))
    }
    if (opened != null) {
        PictureViewer(viewing, pictureName(opened)) { viewing = "" }
    }
    if (doomed != null) {
        ConfirmDialog(
            text = if (doomed.replies.isEmpty()) "Delete this comment?" else "Delete this comment? Every reply to it is deleted too.",
            yes = "Delete it",
            no = "Keep it",
            onYes = {
                deleting = ""
                model.delete(doomed)
            },
            onNo = { deleting = "" },
        )
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(kind.heading, Site.colours.ice, onBack, crumb = crumb) {
            SiteButton("See the ${kind.page}", { onPage(page) }, primary = false)
        }
        PullToRefreshBox(isRefreshing = threads.refreshing, onRefresh = model::reload, modifier = Modifier.weight(1f)) {
            LazyColumn(
                state = list,
                contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp),
                modifier = Modifier.fillMaxSize(),
            ) {
                item(key = "count") { AboveThreads(threads, looking) }
                items(shown, key = { it.reply.comment.id }) { row ->
                    CommentCard(row, now, memberId, canWrite, row.reply.comment.id == marked, previews, buttons)
                }
                listEnd(
                    state = threads,
                    empty = if (kind in storyKinds) "No comments yet. Tell the writer what you thought." else "No comments yet.",
                    onMore = model::loadMore,
                    onRetry = model::retry,
                    onLogIn = onLogIn,
                )
            }
        }
        WriteBar(memberId != null, canWrite, { model.write() }, onLogIn)
    }
}

@Composable
private fun AboveThreads(threads: PagedState<*>, looking: Looking) {
    (val muted, val danger) = Site.colours

    Column {
        if (threads.total > 0) {
            Text(countOf(threads.total, "thread", "threads"), style = SiteText.hand, color = muted)
        }
        when (looking) {
            Looking.Searching -> Text("Looking for the comment you opened…", color = muted)
            Looking.Missing -> Text("The comment you opened could not be found. It may have been deleted.", color = danger)
            Looking.TooFar -> Text("The comment you opened is further down than this list can go.", color = danger)
            Looking.No -> Unit
        }
    }
}

@Composable
private fun WriteBar(member: Boolean, canWrite: Boolean, onWrite: () -> Unit, onLogIn: () -> Unit) {
    (val paper, val ink, val muted) = Site.colours

    if (member && !canWrite) {
        Box(Modifier.navigationBarsPadding())
        return
    }

    Box(Modifier.fillMaxWidth().background(paper).navigationBarsPadding().padding(start = 16.dp, end = 19.dp, top = 12.dp, bottom = 12.dp)) {
        if (member) {
            Box(
                contentAlignment = Alignment.CenterStart,
                modifier = Modifier
                    .fillMaxWidth()
                    .inkBorder(linkShape, ink)
                    .clip(linkShape)
                    .clickable(role = Role.Button, onClick = onWrite)
                    .defaultMinSize(minHeight = 48.dp)
                    .padding(horizontal = 14.dp, vertical = 10.dp),
            ) {
                Text("Write a comment", color = muted)
            }
        } else {
            FlowRow(
                horizontalArrangement = Arrangement.spacedBy(12.dp),
                itemVerticalAlignment = Alignment.CenterVertically,
            ) {
                Text("Log in to leave a comment.")
                SiteButton("Log in", onLogIn)
            }
        }
    }
}

@Composable
private fun LikersSheet(model: CommentsViewModel, onLogIn: () -> Unit, onPerson: (String) -> Unit) {
    val open by model.likedComment.collectAsStateWithLifecycle()
    val likers by model.likers.collectAsStateWithLifecycle()
    (val items, val loading, val problem, val hasMore) = likers

    if (open == null) {
        return
    }

    SiteSheet("Liked by", model::hideLikers) {
        Column {
            for ((val username, val displayName) in items) {
                MenuRow(displayName.ifEmpty { username }, "@$username") { onPerson(username) }
            }
        }
        when {
            problem != null -> ProblemView(problem, model::retryLikers, onLogIn)
            loading -> Text("Loading who liked this comment…", color = Site.colours.muted)
            items.isEmpty() -> Text("No one you can see has liked this comment.")
            hasMore -> TextButton("Show more people", model::moreLikers)
        }
    }
}
