package moe.fanfiction.app.story

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.flow.filter
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.ui.BackPage
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Panel
import moe.fanfiction.app.ui.ReadingWave
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Slant
import moe.fanfiction.app.ui.StateScreen
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.handFont
import moe.fanfiction.app.ui.interfaceFont
import moe.fanfiction.app.ui.readingFont

fun readingStyle(settings: SettingsDto): TextStyle {
    val size = when (settings.readerSize) {
        "small" -> 15.2.sp
        "large" -> 19.5.sp
        "huge" -> 22.4.sp
        else -> 17.3.sp
    }
    val spacing = when (settings.readerLeading) {
        "compact" -> 1.5f
        "airy" -> 2.1f
        else -> 1.85f
    }
    val font = when (settings.readerTypeface) {
        "hand" -> handFont
        "sans" -> interfaceFont
        else -> readingFont
    }

    return SiteText.reading.copy(fontFamily = font, fontSize = size, lineHeight = size * spacing)
}

private fun LazyListState.fractionSeen(): Float {
    val total = layoutInfo.totalItemsCount
    val last = layoutInfo.visibleItemsInfo.lastOrNull()

    if (total == 0 || last == null) {
        return 0f
    }

    val shown = (layoutInfo.viewportEndOffset - last.offset).toFloat() / maxOf(1, last.size)

    return ((last.index + shown.coerceIn(0f, 1f)) / total).coerceIn(0f, 1f)
}

@Composable
fun ReaderScreen(
    onChapter: (Int) -> Unit,
    onStory: () -> Unit,
    onComments: (String) -> Unit,
    onLogIn: () -> Unit,
    model: ReaderViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()

    when (val now = state) {
        ReaderState.Loading -> BackPage(onStory) { Text("Loading chapter…", color = Site.colours.muted) }
        is ReaderState.Failed -> if (now.problem is ApiError.NotFound) {
            StateScreen("Chapter not found", "The writer may have moved or deleted it.") {
                SiteButton("See the story", onStory)
            }
        } else {
            BackPage(onStory) { ProblemView(now.problem, model::load, onLogIn) }
        }
        is ReaderState.AskAdult -> AdultQuestion(now.rating, model::answerAdult, onStory)
        is ReaderState.Showing -> ChapterPage(now, onChapter, onStory, onComments, model::reachedEnd)
    }
}

@Composable
private fun ChapterPage(
    state: ReaderState.Showing,
    onChapter: (Int) -> Unit,
    onStory: () -> Unit,
    onComments: (String) -> Unit,
    onEnd: () -> Unit,
) {
    val chapter = state.open.chapter
    val style = readingStyle(state.settings)
    val list = rememberLazyListState()
    val fraction by remember(list) { derivedStateOf { list.fractionSeen() } }

    LaunchedEffect(chapter.id) {
        snapshotFlow { !list.canScrollForward && list.layoutInfo.totalItemsCount > 0 }.filter { it }.collect { onEnd() }
    }

    Column(Modifier.fillMaxSize().background(Site.colours.paper)) {
        Box(Modifier.weight(1f)) {
            LazyColumn(
                state = list,
                contentPadding = PaddingValues(bottom = 28.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
                modifier = Modifier.fillMaxSize(),
            ) {
                item { ChapterTop(chapter.chapterNumber, chapterTitle(chapter.chapterNumber, chapter.title), state.story.title) }
                if (state.open.before.isNotEmpty()) {
                    item { WriterNote("A note from the writer", state.open.before) }
                }
                items(state.open.body) { block ->
                    BlockView(block, style, Modifier.padding(horizontal = 22.dp))
                }
                if (state.open.after.isNotEmpty()) {
                    item { WriterNote("A note at the end", state.open.after) }
                }
                if (state.story.status != DRAFT) {
                    item {
                        CommentsLink(
                            heading = CommentKind.Chapter.heading,
                            count = state.story.chapters.firstOrNull { it.id == chapter.id }?.commentCount,
                            onClick = { onComments(chapter.id) },
                            modifier = Modifier.padding(horizontal = 22.dp),
                        )
                    }
                }
                item {
                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(12.dp),
                        verticalArrangement = Arrangement.spacedBy(12.dp),
                        modifier = Modifier.padding(horizontal = 22.dp, vertical = 12.dp),
                    ) {
                        if (chapter.hasNext) {
                            SiteButton("Next chapter", { onChapter(chapter.chapterNumber + 1) })
                        } else {
                            SiteButton("Back to the story", onStory)
                        }
                        if (chapter.hasPrev) {
                            SiteButton("Previous chapter", { onChapter(chapter.chapterNumber - 1) }, primary = false)
                        }
                    }
                }
            }
            StatusBarCover(list, Site.colours.paper)
        }
        Column(Modifier.background(Site.colours.page).navigationBarsPadding().padding(start = 16.dp, end = 16.dp, top = 10.dp)) {
            ReadingWave(fraction)
            FlowRow(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, itemVerticalAlignment = Alignment.CenterVertically) {
                TextButton("Story", onStory)
                Text(
                    text = minutesLeft(chapter.wordCount, fraction).replaceFirstChar { it.uppercase() },
                    style = SiteText.small,
                    color = Site.colours.muted,
                    textAlign = TextAlign.End,
                )
            }
        }
    }
}

@Composable
private fun ChapterTop(number: Int, title: String, story: String) {
    Panel(Site.colours.taro, Modifier.fillMaxWidth(), Slant(bottomRight = 26.dp), dotted = true) {
        Column(Modifier.statusBarsPadding().padding(start = 22.dp, end = 22.dp, top = 14.dp, bottom = 40.dp)) {
            Text("Chapter $number of $story", style = SiteText.hand)
            Text(title, style = SiteText.title, modifier = Modifier.semantics { heading() })
        }
    }
}

@Composable
private fun WriterNote(label: String, blocks: List<Block>) {
    TapedNote(Modifier.padding(horizontal = 28.dp), tilt = 0.8f) {
        Text(label, style = SiteText.hand)
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for (block in blocks) {
                BlockView(block, SiteText.small)
            }
        }
    }
}
