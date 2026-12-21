package moe.fanfiction.app.story

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.times
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.ui.BackPage
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.ruledPaper
import moe.fanfiction.app.ui.textOf

private val betweenChapters = 48.dp
private val betweenParts = 16.dp

@Composable
fun WholeStoryScreen(
    onChapter: (Int) -> Unit,
    onStory: () -> Unit,
    onOpen: (Destination) -> Unit,
    onLogIn: () -> Unit,
    model: WholeStoryViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()

    when (val now = state) {
        WholeState.Loading -> BackPage(onStory) { Text(stringResource(R.string.story_loading_story), color = Site.colours.muted) }
        is WholeState.Failed -> BackPage(onStory) { ProblemView(now.problem, model::load, onLogIn) }
        is WholeState.AskAdult -> AdultQuestion(now.rating, model.adult::give, onStory)
        is WholeState.Showing -> WholePage(now, model, onChapter, onStory, onOpen, onLogIn)
    }
}

@Composable
private fun WholePage(
    showing: WholeState.Showing,
    model: WholeStoryViewModel,
    onChapter: (Int) -> Unit,
    onStory: () -> Unit,
    onOpen: (Destination) -> Unit,
    onLogIn: () -> Unit,
) {
    (val story, val chapters, val settings, val member) = showing
    val unsaved by model.unsaved.collectAsStateWithLifecycle()
    val muted = Site.colours.muted
    val look = lookOf(settings)
    val style = readingStyle(look, windowWidth() > WIDE_SCREEN.dp)
    val lineWidth = lineWidthOf(look)?.let { ems -> with(LocalDensity.current) { (ems * style.fontSize).toDp() } }
    val column = if (lineWidth == null) Modifier else Modifier.widthIn(max = lineWidth)
    val below = WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()
    val comments = ReaderComments(stringResource(R.string.story_comments_on_story), story.commentCount - story.chapters.sumOf { it.commentCount }) {
        onOpen(Destination.Comments(CommentKind.Story, story.id))
    }
    var sheet by rememberSaveable { mutableStateOf(ReaderSheet.None) }

    Column(Modifier.fillMaxSize().background(Site.colours.page)) {
        ReaderBar(story.title, stringResource(R.string.story_whole_story), onStory) { sheet = ReaderSheet.Menu }

        if (story.status == DRAFT) {
            DraftNote()
        }

        LazyColumn(
            contentPadding = PaddingValues(start = paperStart, top = paperTop, end = paperEnd, bottom = below + 28.dp),
            verticalArrangement = Arrangement.spacedBy(betweenParts),
            horizontalAlignment = Alignment.CenterHorizontally,
            modifier = Modifier.weight(1f).fillMaxWidth().ruledPaper(margin = paperMargin, top = false, bottom = false),
        ) {
            item(key = "title") {
                Text(story.title, style = titleStyle(style), modifier = column.fillMaxWidth().semantics { heading() })
            }
            if (story.chapters.isEmpty()) {
                item(key = "empty") { Text(stringResource(R.string.story_no_chapters), modifier = column.fillMaxWidth()) }
            }
            for ((val id, val chapterNumber, val title) in story.chapters) {
                item(key = "head $id") {
                    Text(
                        text = textOf(chapterLabel(chapterNumber, title)),
                        style = SiteText.heading,
                        modifier = column.fillMaxWidth().padding(top = betweenChapters - betweenParts).semantics { heading() },
                    )
                }
                when (val load = chapters[chapterNumber]) {
                    null, ChapterLoad.Loading -> item(key = "wait $id") {
                        LaunchedEffect(chapterNumber) {
                            model.need(chapterNumber)
                        }
                        Text(stringResource(R.string.story_loading_chapter), color = muted, modifier = column.fillMaxWidth())
                    }
                    is ChapterLoad.Failed -> item(key = "failed $id") {
                        ProblemView(load.problem, { model.retry(chapterNumber) }, onLogIn, column)
                    }
                    is ChapterLoad.Ready -> itemsIndexed(load.parts, key = { index, _ -> "$id $index" }) { _, part ->
                        PartView(part, style, column)
                    }
                }
            }
            if (story.status != DRAFT) {
                item(key = "comments") {
                    CommentsLink(stringResource(R.string.story_comments), comments.count, comments.open, column)
                }
            }
        }
    }

    ReaderSheets(
        sheet = sheet,
        onSheet = { sheet = it },
        story = story,
        current = null,
        settings = settings,
        member = member,
        unsaved = unsaved,
        comments = comments,
        onChapter = onChapter,
        onChoose = model::choose,
        onReport = null,
        onOpen = onOpen,
    )
}
