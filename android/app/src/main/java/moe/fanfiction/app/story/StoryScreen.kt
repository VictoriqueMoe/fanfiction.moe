package moe.fanfiction.app.story

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsTopHeight
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil3.compose.AsyncImage
import java.text.NumberFormat
import java.util.Locale
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.ui.Panel
import moe.fanfiction.app.ui.RatingStamp
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Slant
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.StateScreen
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.ratingNames

@Composable
fun StoryScreen(onRead: (Int) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: StoryViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()

    when (val now = state) {
        StoryState.Loading -> BackPage(onBack) { Text("Loading story…", color = Site.colours.muted) }
        is StoryState.Failed -> BackPage(onBack) { ProblemView(now.problem, model::load, onLogIn) }
        is StoryState.AskAdult -> AdultQuestion(now.rating, model::answerAdult, onBack)
        is StoryState.Showing -> StoryPage(now.story, now.member, onRead, onBack)
    }
}

@Composable
fun BackPage(onBack: () -> Unit, content: @Composable () -> Unit) {
    Column(Modifier.statusBarsPadding().padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        SiteButton("Back", onBack, primary = false)
        content()
    }
}

@Composable
fun AdultQuestion(rating: String, onYes: () -> Unit, onBack: () -> Unit) {
    StateScreen(
        title = "This story is rated ${ratingNames[rating]}",
        text = "It may contain adult content. Only continue if you are old enough to read it where you live.",
    ) {
        SiteButton("I am an adult, show the story", onYes)
        SiteButton("Go back", onBack, primary = false)
    }
}

@Composable
private fun StoryPage(story: StoryDetailDto, member: Boolean, onRead: (Int) -> Unit, onBack: () -> Unit) {
    val started = member && story.readingProgress > 0
    val finished = started && story.chapterCount > 0 && story.readThrough >= story.chapterCount
    val next = if (started) chapterToRead(story.readingProgress, story.readThrough, story.chapterCount) else 1
    val list = rememberLazyListState()
    val notes = remember(story.notes) { chapterBlocks(story.notes, BuildConfig.BASE_URL) }

    Column(Modifier.fillMaxSize()) {
        Box(Modifier.weight(1f)) {
            LazyColumn(Modifier.fillMaxSize(), list, contentPadding = PaddingValues(bottom = 20.dp)) {
                item { StoryTop(story, onBack) }
                item { StoryAbout(story) }
                item {
                    FlowRow(
                        horizontalArrangement = Arrangement.SpaceBetween,
                        itemVerticalAlignment = Alignment.CenterVertically,
                        modifier = Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 20.dp, bottom = 8.dp),
                    ) {
                        Text("Chapters", style = SiteText.heading, modifier = Modifier.semantics { heading() })
                        if (started) {
                            Stamp(if (finished) "Read" else "up to ch. $next of ${story.chapterCount}")
                        }
                    }
                }
                items(story.chapters, key = { it.id }) { chapter ->
                    ChapterRow(
                        chapter = chapter,
                        isNext = started && !finished && chapter.chapterNumber == next,
                        isRead = started && chapter.chapterNumber <= story.readThrough,
                        onClick = { onRead(chapter.chapterNumber) },
                    )
                }
                if (notes.isNotEmpty()) {
                    item {
                        TapedNote(Modifier.padding(16.dp)) {
                            Text("A note from the writer", style = SiteText.hand)
                            for (block in notes) {
                                BlockView(block, SiteText.small)
                            }
                        }
                    }
                }
            }
            StatusBarCover(list, Site.colours.page)
        }
        Box(Modifier.background(Site.colours.paper).navigationBarsPadding().padding(horizontal = 16.dp, vertical = 12.dp)) {
            SiteButton(
                text = when {
                    finished -> "Read again from chapter 1"
                    started -> "Read chapter $next"
                    else -> "Start reading"
                },
                onClick = { onRead(if (finished) 1 else next) },
                modifier = Modifier.fillMaxWidth(),
                enabled = story.chapters.isNotEmpty(),
            )
        }
    }
}

@Composable
private fun StoryTop(story: StoryDetailDto, onBack: () -> Unit) {
    val colours = Site.colours
    var cover by remember(story.coverImageUrl) { mutableStateOf(story.coverImageUrl) }

    Panel(colours.taro, Modifier.fillMaxWidth().padding(bottom = 16.dp), Slant(bottomRight = 30.dp), dotted = true) {
        if (cover != null) {
            AsyncImage(
                model = "${BuildConfig.BASE_URL}$cover",
                contentDescription = null,
                onError = { cover = null },
                contentScale = ContentScale.Crop,
                modifier = Modifier.matchParentSize(),
            )
            Box(Modifier.fillMaxWidth().windowInsetsTopHeight(WindowInsets.statusBars).background(colours.page.copy(alpha = 0.85f)))
        }
        Column(Modifier.statusBarsPadding().padding(start = 14.dp, end = 50.dp, top = 8.dp, bottom = 46.dp)) {
            SiteButton("Back", onBack, primary = false)
            Spacer(Modifier.height(if (cover == null) 40.dp else 140.dp))
            Panel(colours.paper) {
                Text(story.title, style = SiteText.title, modifier = Modifier.padding(horizontal = 14.dp, vertical = 10.dp).semantics { heading() })
            }
        }
    }
}

@Composable
private fun StoryAbout(story: StoryDetailDto) {
    val colours = Site.colours
    val summary = remember(story.summary) { chapterBlocks(story.summary, BuildConfig.BASE_URL) }

    Column(Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Column(Modifier.weight(1f)) {
                Text("by ${writerName(story.author)}")
                Text(story.categories.joinToString(", ") { it.name }.ifEmpty { "No fandom" }, style = SiteText.hand, color = colours.muted)
            }
            RatingStamp(story.rating, large = true)
        }
        for (block in summary) {
            BlockView(block, SiteText.body)
        }
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            for (fact in storyFacts(story)) {
                Row(Modifier.semantics(mergeDescendants = true) {}, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(fact.label, style = SiteText.small, color = colours.muted, modifier = Modifier.widthIn(min = 92.dp))
                    Text(
                        text = fact.names,
                        style = SiteText.small,
                        color = if (fact.label == "Warnings") colours.accent else colours.ink,
                        modifier = Modifier.weight(1f),
                    )
                }
            }
        }
    }
}

private fun storyFacts(story: StoryDetailDto): List<CastLine> {
    val rest = listOf(
        CastLine("Warnings", story.warnings.joinToString(", ") { warningNames[it] ?: it }),
        CastLine("Genres", story.genres.joinToString(", ")),
        CastLine("Size", lengthLine(story.wordCount, story.chapterCount, story.status, story.isOneshot)),
    )

    return castLines(story.characters, story.pairings) + rest.filter { it.names.isNotEmpty() }
}

@Composable
private fun ChapterRow(chapter: ChapterSummaryDto, isNext: Boolean, isRead: Boolean, onClick: () -> Unit) {
    val colours = Site.colours

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .fillMaxWidth()
            .background(if (isNext) colours.butter else colours.page)
            .clickable(onClick = onClick)
            .heightIn(min = 50.dp)
            .padding(horizontal = 16.dp, vertical = 10.dp),
    ) {
        Text("${chapter.chapterNumber}", modifier = Modifier.widthIn(min = 24.dp))
        Text(chapterTitle(chapter.chapterNumber, chapter.title), modifier = Modifier.weight(1f))
        Text(
            text = when {
                isNext -> "Next"
                isRead -> "Read"
                else -> "${NumberFormat.getIntegerInstance(Locale.UK).format(chapter.wordCount)} words"
            },
            style = SiteText.hand,
            color = if (isNext) colours.ink else colours.muted,
        )
    }
}
