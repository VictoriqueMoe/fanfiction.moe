package moe.fanfiction.app.home

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil3.compose.AsyncImage
import java.time.Instant
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.AccountNotices
import moe.fanfiction.app.inbox.notificationDestination
import moe.fanfiction.app.inbox.notificationDetail
import moe.fanfiction.app.inbox.notificationSentence
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.ReadingItemDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.offline.DownloadedMark
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.story.chapterToRead
import moe.fanfiction.app.story.lengthLine
import moe.fanfiction.app.story.timeAgo
import moe.fanfiction.app.ui.LibraryLogo
import moe.fanfiction.app.ui.Panel
import moe.fanfiction.app.ui.RatingStamp
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Slant
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.update.UpdateNote

@Composable
fun HomeScreen(
    onOpen: (Destination) -> Unit,
    onLogIn: () -> Unit,
    onMenu: () -> Unit,
    newVersionUrl: String?,
    model: HomeViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    val now = Instant.now()

    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        model.refreshOwn()
    }

    PullToRefreshBox(isRefreshing = state.loading && state.recent.isNotEmpty(), onRefresh = model::load, modifier = Modifier.fillMaxSize()) {
        LazyColumn(contentPadding = PaddingValues(14.dp), modifier = Modifier.fillMaxSize()) {
            item { HomeTop(onMenu) }
            item { AccountNotices(Modifier.padding(bottom = 12.dp)) }
            if (newVersionUrl != null) {
                item { UpdateNote(newVersionUrl, Modifier.padding(bottom = 12.dp)) }
            }
            if (state.reading.isNotEmpty()) {
                item { ReadingPanels(state.reading, state.closing, onOpen, model::close) }
            }
            state.closeProblem?.let { problem ->
                item {
                    Text(
                        text = stringResource(R.string.home_story_not_closed, textOf(problemOf(problem).text)),
                        color = Site.colours.danger,
                        modifier = Modifier.padding(bottom = 10.dp),
                    )
                }
            }
            state.note?.let { note ->
                item { NewestNote(note, now) { onOpen(notificationDestination(note)) } }
            }
            item {
                Text(
                    text = stringResource(R.string.home_recently_updated),
                    style = SiteText.heading,
                    modifier = Modifier.padding(top = 14.dp, bottom = 10.dp).semantics { heading() },
                )
            }
            state.problem?.let { problem ->
                item { ProblemView(problem, model::load, onLogIn) }
            }
            if (state.recent.isEmpty() && state.problem == null) {
                item { Text(stringResource(if (state.loading) R.string.home_loading_stories else R.string.home_no_stories), color = Site.colours.muted) }
            }
            items(state.recent, key = { it.id }) { story ->
                StoryRow(story, now) { onOpen(Destination.Story(story.id)) }
            }
        }
    }
}

@Composable
private fun HomeTop(onMenu: () -> Unit) {
    FlowRow(
        horizontalArrangement = Arrangement.SpaceBetween,
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = Modifier.fillMaxWidth().padding(bottom = 12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            LibraryLogo()
            Text(stringResource(R.string.app_name), style = SiteText.heading, modifier = Modifier.semantics { heading() })
        }
        SiteButton(stringResource(R.string.menu), onMenu, primary = false)
    }
}

@Composable
private fun ReadingPanels(reading: List<ReadingItemDto>, closing: Boolean, onOpen: (Destination) -> Unit, onClose: (String) -> Unit) {
    (val butter, val mint) = Site.colours
    val fills = listOf(butter, mint)
    val rest = reading.drop(1)

    Column(Modifier.padding(end = 3.dp, bottom = 10.dp)) {
        FlowRow(
            horizontalArrangement = Arrangement.SpaceBetween,
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth().padding(bottom = 4.dp),
        ) {
            Text(stringResource(R.string.home_carry_on_reading), style = SiteText.heading, modifier = Modifier.semantics { heading() })
            TextButton(stringResource(R.string.home_see_all), { onOpen(Destination.Shelf(ShelfTab.InProgress.address)) })
        }
        LargePanel(reading.first(), slanted = rest.isNotEmpty(), closing, onOpen, onClose)

        if (rest.isNotEmpty()) {
            Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                for ([index, item] in rest.withIndex()) {
                    val shape = when {
                        rest.size == 1 -> Slant(topLeft = 12.dp)
                        index == 0 -> Slant(topLeft = 12.dp, bottomRightInset = 12.dp)
                        else -> Slant(topLeft = 12.dp, topLeftInset = 12.dp)
                    }

                    Panel(fills[index], Modifier.weight(1f).fillMaxHeight().heightIn(min = 140.dp), shape) {
                        SmallPanel(item, closing, onOpen, onClose)
                    }
                }
            }
        }
    }
}

@Composable
private fun LargePanel(item: ReadingItemDto, slanted: Boolean, closing: Boolean, onOpen: (Destination) -> Unit, onClose: (String) -> Unit) {
    (val paper, val taro) = Site.colours
    val severalChapters = item.fanfic.chapterCount > 1
    val number = chapterToRead(item.chapterNumber, item.readThrough, item.fanfic.chapterCount)
    var cover by remember(item.fanfic.coverImageUrl) { mutableStateOf(item.fanfic.coverImageUrl) }
    val closeLabel = stringResource(R.string.home_close_story, item.fanfic.title)

    Panel(taro, Modifier.fillMaxWidth(), Slant(bottomRight = if (slanted) 28.dp else 0.dp), dotted = true) {
        if (cover != null) {
            AsyncImage(
                model = "${BuildConfig.BASE_URL}$cover",
                contentDescription = null,
                onError = { cover = null },
                contentScale = ContentScale.Crop,
                modifier = Modifier.matchParentSize(),
            )
        }
        Column(
            verticalArrangement = Arrangement.SpaceBetween,
            modifier = Modifier
                .fillMaxWidth()
                .heightIn(min = if (cover == null) 190.dp else 290.dp)
                .clickable { onOpen(Destination.Story(item.fanfic.id)) }
                .padding(start = 14.dp, end = 14.dp, top = 14.dp, bottom = if (slanted) 42.dp else 16.dp),
        ) {
            Panel(paper, Modifier.padding(end = 50.dp, bottom = 20.dp)) {
                Text(item.fanfic.title, style = SiteText.title, modifier = Modifier.padding(horizontal = 14.dp, vertical = 10.dp))
            }
            FlowRow(
                horizontalArrangement = Arrangement.spacedBy(12.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
                itemVerticalAlignment = Alignment.CenterVertically,
            ) {
                SiteButton(
                    text = if (severalChapters) stringResource(R.string.home_read_chapter, number) else stringResource(R.string.home_carry_on),
                    onClick = { onOpen(Destination.Chapter(item.fanfic.id, number)) },
                )
                SiteButton(
                    text = stringResource(R.string.close),
                    onClick = { onClose(item.fanfic.id) },
                    modifier = Modifier.semantics { contentDescription = closeLabel },
                    primary = false,
                    enabled = !closing,
                )
                if (severalChapters) {
                    Stamp(stringResource(R.string.home_up_to_chapter, number, item.fanfic.chapterCount), onPaper = cover != null)
                }
                if (item.fanfic.id in LocalDownloaded.current) {
                    DownloadedMark()
                }
            }
        }
    }
}

@Composable
private fun SmallPanel(item: ReadingItemDto, closing: Boolean, onOpen: (Destination) -> Unit, onClose: (String) -> Unit) {
    val number = chapterToRead(item.chapterNumber, item.readThrough, item.fanfic.chapterCount)
    val closeLabel = stringResource(R.string.home_close_story, item.fanfic.title)

    Column(
        verticalArrangement = Arrangement.spacedBy(10.dp, Alignment.Bottom),
        modifier = Modifier
            .fillMaxSize()
            .clickable { onOpen(Destination.Chapter(item.fanfic.id, number)) }
            .padding(start = 16.dp, end = 18.dp, top = 24.dp, bottom = 16.dp),
    ) {
        Text(item.fanfic.title, style = SiteText.heading)
        if (item.fanfic.chapterCount > 1) {
            Stamp(stringResource(R.string.home_up_to_chapter, number, item.fanfic.chapterCount))
        }
        if (item.fanfic.id in LocalDownloaded.current) {
            DownloadedMark()
        }
        SiteButton(
            text = stringResource(R.string.close),
            onClick = { onClose(item.fanfic.id) },
            modifier = Modifier.semantics { contentDescription = closeLabel },
            primary = false,
            enabled = !closing,
        )
    }
}

@Composable
private fun NewestNote(note: NotificationDto, now: Instant, onClick: () -> Unit) {
    val detail = listOf(textOf(notificationDetail(note)), textOf(timeAgo(note.createdAt, now))).filter { it.isNotEmpty() }.joinToString(", ")

    TapedNote(Modifier.padding(top = 8.dp).clickable(onClick = onClick)) {
        Text(textOf(notificationSentence(note)))
        Text(detail, style = SiteText.hand)
    }
}

@Composable
private fun StoryRow(story: StoryDto, now: Instant, onClick: () -> Unit) {
    (val muted, val rule) = Site.colours
    val facts = listOf(
        story.categories.joinToString(", ") { it.name }.ifEmpty { stringResource(R.string.home_no_fandom) },
        textOf(lengthLine(story.wordCount, story.chapterCount, story.status, story.isOneshot)),
        textOf(timeAgo(story.updatedAt, now)),
    )

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .fillMaxWidth()
            .dashedLine(rule)
            .clickable(onClick = onClick)
            .padding(vertical = 12.dp),
    ) {
        Column(Modifier.weight(1f)) {
            Text(story.title, maxLines = 2, overflow = TextOverflow.Ellipsis)
            Text(facts.filter { it.isNotEmpty() }.joinToString(", "), style = SiteText.hand, color = muted)
            if (story.id in LocalDownloaded.current) {
                DownloadedMark(Modifier.padding(top = 4.dp))
            }
        }
        RatingStamp(story.rating)
    }
}
