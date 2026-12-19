package moe.fanfiction.app.shelf

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import java.time.Instant
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemDialog
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.net.dto.FollowedItemDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.offline.DownloadedMark
import moe.fanfiction.app.offline.DownloadsTab
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countLine
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.paging.storiesShown
import moe.fanfiction.app.story.StoryCard
import moe.fanfiction.app.story.chapterToRead
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FolderTabs
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SiteToggle
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.plainText
import moe.fanfiction.app.ui.richText

enum class ShelfTab(val address: String, val label: String) {
    Bookmarks("", "Bookmarks"),
    Downloads("downloads", "Downloads"),
    InProgress("reading", "In progress"),
    Finished("finished", "Finished"),
    Following("following", "Following"),
    Series("series", "Your series"),
}

private data class FollowWords(val one: String, val plural: String, val told: String)

private val followWords = mapOf(
    FollowKind.Story to FollowWords("story", "Stories", "You are told about new chapters of the stories you follow."),
    FollowKind.Member to FollowWords("writer", "Writers", "You are told when a writer you follow posts a new story."),
    FollowKind.Series to FollowWords("series", "Series", "You are told when a series you follow gets a new part."),
    FollowKind.Fandom to FollowWords("fandom", "Fandoms", "You are told here, not by email, when a fandom you follow gets a new story."),
    FollowKind.Universe to FollowWords("universe", "Universes", "You are told when a universe you follow gets a new story, lore page or character."),
    FollowKind.Character to FollowWords("character", "Characters", "You are told here, not by email, when a story with a character you follow is posted."),
    FollowKind.Pairing to FollowWords("relationship", "Relationships", "You are told here, not by email, when a story with a relationship you follow is posted."),
)

fun followedPath(kind: FollowKind, item: FollowedItemDto): String? = when (kind) {
    FollowKind.Story -> "/stories/${item.id}"
    FollowKind.Member -> "/users/${item.username}"
    FollowKind.Series -> "/series/${item.id}"
    FollowKind.Fandom -> "/categories/${item.id}"
    FollowKind.Universe -> "/universes/${item.id}"
    FollowKind.Character -> "/characters/${item.id}"
    FollowKind.Pairing -> null
}

@Composable
fun ShelfScreen(first: ShelfTab, member: Boolean, onOpen: (Destination) -> Unit, onMenu: () -> Unit, onLogIn: () -> Unit) {
    var chosen by rememberSaveable { mutableStateOf(first) }
    val places = rememberSaveableStateHolder()
    val tabs = if (member) ShelfTab.entries else listOf(ShelfTab.Downloads)
    val tab = if (chosen in tabs) chosen else ShelfTab.Downloads

    Column(Modifier.fillMaxSize()) {
        PageHead("Your shelf", Site.colours.radish, onBack = null) { SiteButton("Menu", onMenu, primary = false) }
        FolderTabs(tabs.map { Choice(it, it.label) }, tab, { chosen = it })
        places.SaveableStateProvider(tab) {
            when (tab) {
                ShelfTab.Bookmarks -> Bookmarks(onOpen, onLogIn)
                ShelfTab.Downloads -> DownloadsTab(onOpen)
                ShelfTab.InProgress -> Reading(finished = false, onOpen, onLogIn)
                ShelfTab.Finished -> Reading(finished = true, onOpen, onLogIn)
                ShelfTab.Following -> FollowingList(onOpen, onLogIn)
                ShelfTab.Series -> YourSeries(onOpen, onLogIn)
            }
        }
    }
}

@Composable
private fun <T> ShelfPage(list: ShelfList<T>, content: LazyListScope.(PagedState<T>, TextFieldState, String) -> Unit) {
    val state by list.state.collectAsStateWithLifecycle()
    val searched by list.search.collectAsStateWithLifecycle()
    val search = rememberTextFieldState(searched)

    LaunchedEffect(list) {
        list.look(search.text.trim().toString())
        list.shown()
    }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        list.shown()
    }

    PullToRefreshBox(isRefreshing = state.refreshing, onRefresh = list::refresh, modifier = Modifier.fillMaxSize()) {
        LazyColumn(
            contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp),
            modifier = Modifier.fillMaxSize(),
        ) {
            content(state, search, searched)
        }
    }
}

private fun <T> LazyListScope.shelfTop(
    list: ShelfList<T>,
    state: PagedState<T>,
    search: TextFieldState,
    label: String,
    one: String,
    many: String,
) {
    item(key = "top") {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SearchBox(label, search, list::look)
            if (state.next > 0) {
                Text(countLine(state, one, many), style = SiteText.hand)
            }
        }
    }
}

private fun <T> LazyListScope.shelfEnd(list: ShelfList<T>, state: PagedState<T>, searched: String, empty: String, onLogIn: () -> Unit) {
    listEnd(
        state = state,
        empty = if (searched.isEmpty()) empty else "Nothing matches “$searched”.",
        onMore = list::loadMore,
        onRetry = list::retry,
        onLogIn = onLogIn,
    )
}

@Composable
private fun Bookmarks(onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: BookmarksViewModel = hiltViewModel()) {
    val now = Instant.now()

    BookmarkSheet(model.bookmarking)
    ShelfPage(model.list) { state, search, searched ->
        shelfTop(model.list, state, search, "Search your bookmarks", "bookmark", "bookmarks")
        itemsIndexed(state.items, key = { _, item -> item.fanfic.id }) { index, item ->
            (val fanfic, val bookmark) = item

            Column {
                StoryCard(fanfic, now, index, onOpen)
                BookmarkNote(bookmark) { model.bookmarking.open(BookmarkTarget(fanfic.id, fanfic.title, bookmark)) }
            }
        }
        shelfEnd(model.list, state, searched, "Nothing kept yet. Bookmark a story from its page to keep it here.", onLogIn)
    }
}

@Composable
private fun BookmarkNote(bookmark: BookmarkDto, onEdit: () -> Unit) {
    val notes = remember(bookmark.notes) { richText(bookmark.notes, BuildConfig.BASE_URL, findLinks = true) }

    TapedNote(Modifier.padding(start = 24.dp, end = 10.dp), tilt = 0.5f) {
        for (block in notes) {
            BlockView(block, SiteText.small)
        }
        FlowRow(
            horizontalArrangement = Arrangement.SpaceBetween,
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Text(
                text = when (seenBy(bookmark)) {
                    SeenBy.OnlyMe -> "Only you see this"
                    SeenBy.Everyone -> "Everyone can see this"
                    SeenBy.Recommended -> "Recommended to everyone"
                },
                style = SiteText.hand,
            )
            SiteButton("Edit", onEdit, primary = false)
        }
    }
}

@Composable
private fun Reading(finished: Boolean, onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: ReadingShelfViewModel = hiltViewModel()) {
    val list = if (finished) model.finished else model.inProgress
    val now = Instant.now()

    ShelfPage(list) { state, search, searched ->
        shelfTop(list, state, search, if (finished) "Search stories you finished" else "Search stories you are reading", "story", "stories")
        itemsIndexed(state.items, key = { _, story -> story.id }) { index, story ->
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                StoryCard(story, now, index, onOpen)
                if (!finished) {
                    CarryOn(story, onOpen)
                }
            }
        }
        shelfEnd(
            list = list,
            state = state,
            searched = searched,
            empty = if (finished) {
                "Nothing finished yet. A story moves here once you have read every chapter, and back to In progress if a new chapter is posted."
            } else {
                "Nothing in progress. A story you start reading waits here until you have read every chapter."
            },
            onLogIn = onLogIn,
        )
    }
}

@Composable
private fun CarryOn(story: StoryDto, onOpen: (Destination) -> Unit) {
    val reading = story.viewerReading ?: return
    val number = chapterToRead(reading.chapterNumber, reading.readThrough, story.chapterCount)

    SiteButton("Read chapter $number", { onOpen(Destination.Chapter(story.id, number)) })
}

@Composable
private fun FollowingList(onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: FollowingViewModel = hiltViewModel()) {
    val following by model.state.collectAsStateWithLifecycle()
    (val kind, val counts, val busy, val problem) = following
    (val one, val plural, val told) = followWords.getValue(kind)
    val kinds = followWords.map { [each, words] ->
        Choice(each.name, if (counts == null) words.plural else "${words.plural} (${counted(counts[each.path] ?: 0)})")
    }

    if (problem != null) {
        ProblemDialog("That could not be changed.", problem, model::problemSeen)
    }

    ShelfPage(model.list) { state, search, searched ->
        item(key = "kind") {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SitePickOne("What you follow", kinds, kind.name, { model.show(FollowKind.valueOf(it)) })
                Text(told, style = SiteText.small)
            }
        }
        shelfTop(model.list, state, search, "Search your ${plural.lowercase()}", one, plural.lowercase())
        itemsIndexed(state.items, key = { _, item -> item.id }) { _, item ->
            FollowedRow(item, followedPath(kind, item), busy, model, onOpen)
        }
        shelfEnd(model.list, state, searched, "You follow no ${plural.lowercase()} yet.", onLogIn)
    }
}

@Composable
private fun FollowedRow(item: FollowedItemDto, path: String?, busy: Boolean, model: FollowingViewModel, onOpen: (Destination) -> Unit) {
    val following by remember(item.id) { model.following(item.id) }.collectAsStateWithLifecycle(initialValue = true)

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(top = 12.dp),
    ) {
        Column(
            verticalArrangement = Arrangement.spacedBy(4.dp, Alignment.CenterVertically),
            modifier = Modifier
                .weight(1f)
                .clickable(enabled = path != null) { path?.let { onOpen(destinationOf(it)) } }
                .defaultMinSize(minHeight = 48.dp),
        ) {
            Text(item.title)
            if (item.id in LocalDownloaded.current) {
                DownloadedMark()
            }
        }
        SiteToggle(if (following) "Following" else "Follow", following, { model.toggle(item.id, !following) }, enabled = !busy)
    }
}

@Composable
private fun YourSeries(onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: YourSeriesViewModel = hiltViewModel()) {
    ShelfPage(model.list) { state, search, searched ->
        shelfTop(model.list, state, search, "Search your series", "series", "series")
        itemsIndexed(state.items, key = { _, series -> series.id }) { _, series ->
            SeriesRow(series) { onOpen(destinationOf("/series/${series.id}")) }
        }
        shelfEnd(model.list, state, searched, "You have not started a series yet.", onLogIn)
    }
}

@Composable
private fun SeriesRow(series: SeriesDto, onClick: () -> Unit) {
    (val title, val summary, val isComplete, val storyCount, val hiddenCount, val updatedAt) = series
    (val muted, val rule) = Site.colours
    val about = remember(summary) { plainText(summary, BuildConfig.BASE_URL) }

    Column(Modifier.fillMaxWidth().dashedLine(rule).clickable(onClick = onClick).padding(top = 12.dp)) {
        Text(title)
        if (about.isNotEmpty()) {
            Text(about, style = SiteText.small, maxLines = 2, overflow = TextOverflow.Ellipsis)
        }
        Text(
            text = "${storiesShown(storyCount, hiddenCount)}, ${if (isComplete) "complete" else "still growing"}, updated ${shortDay(updatedAt)}",
            style = SiteText.hand,
            color = muted,
        )
    }
}
