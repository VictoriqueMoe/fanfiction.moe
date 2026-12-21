package moe.fanfiction.app.shelf

import androidx.annotation.PluralsRes
import androidx.annotation.StringRes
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
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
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
import moe.fanfiction.app.R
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
import moe.fanfiction.app.paging.shownAndHidden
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
import moe.fanfiction.app.write.SeriesFormSheet
import moe.fanfiction.app.write.SeriesToolsViewModel
import moe.fanfiction.app.write.seriesCoverFailed
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SiteToggle
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.plainText
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf

enum class ShelfTab(val address: String, @StringRes val label: Int) {
    Bookmarks("", R.string.shelf_tab_bookmarks),
    Downloads("downloads", R.string.shelf_tab_downloads),
    InProgress("reading", R.string.shelf_tab_in_progress),
    Finished("finished", R.string.shelf_tab_finished),
    Following("following", R.string.shelf_tab_following),
    Series("series", R.string.shelf_tab_series),
}

private data class FollowWords(
    @PluralsRes val count: Int,
    @StringRes val plural: Int,
    @StringRes val told: Int,
    @StringRes val search: Int,
    @StringRes val none: Int,
)

private val followWords = mapOf(
    FollowKind.Story to FollowWords(
        count = R.plurals.stories,
        plural = R.string.shelf_follow_stories,
        told = R.string.shelf_follow_stories_told,
        search = R.string.shelf_follow_stories_search,
        none = R.string.shelf_follow_stories_none,
    ),
    FollowKind.Member to FollowWords(
        count = R.plurals.shelf_writers,
        plural = R.string.shelf_follow_writers,
        told = R.string.shelf_follow_writers_told,
        search = R.string.shelf_follow_writers_search,
        none = R.string.shelf_follow_writers_none,
    ),
    FollowKind.Series to FollowWords(
        count = R.plurals.shelf_series_count,
        plural = R.string.shelf_follow_series,
        told = R.string.shelf_follow_series_told,
        search = R.string.shelf_follow_series_search,
        none = R.string.shelf_follow_series_none,
    ),
    FollowKind.Fandom to FollowWords(
        count = R.plurals.fandoms,
        plural = R.string.shelf_follow_fandoms,
        told = R.string.shelf_follow_fandoms_told,
        search = R.string.shelf_follow_fandoms_search,
        none = R.string.shelf_follow_fandoms_none,
    ),
    FollowKind.Universe to FollowWords(
        count = R.plurals.shelf_universes,
        plural = R.string.shelf_follow_universes,
        told = R.string.shelf_follow_universes_told,
        search = R.string.shelf_follow_universes_search,
        none = R.string.shelf_follow_universes_none,
    ),
    FollowKind.Character to FollowWords(
        count = R.plurals.characters,
        plural = R.string.shelf_follow_characters,
        told = R.string.shelf_follow_characters_told,
        search = R.string.shelf_follow_characters_search,
        none = R.string.shelf_follow_characters_none,
    ),
    FollowKind.Pairing to FollowWords(
        count = R.plurals.shelf_relationships,
        plural = R.string.shelf_follow_relationships,
        told = R.string.shelf_follow_relationships_told,
        search = R.string.shelf_follow_relationships_search,
        none = R.string.shelf_follow_relationships_none,
    ),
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
        PageHead(stringResource(R.string.shelf_title), Site.colours.radish, onBack = null) { SiteButton(stringResource(R.string.menu), onMenu, primary = false) }
        FolderTabs(tabs.map { Choice(it, stringResource(it.label)) }, tab, { chosen = it })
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
private fun <T> ShelfPage(list: ShelfList<T>, content: LazyListScope.(PagedState<T>, TextFieldState, String?) -> Unit) {
    val state by list.state.collectAsStateWithLifecycle()
    val searched by list.search.collectAsStateWithLifecycle()
    val search = rememberTextFieldState(searched)
    val unmatched = if (searched.isEmpty()) null else stringResource(R.string.shelf_nothing_matches, searched)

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
            content(state, search, unmatched)
        }
    }
}

private fun <T> LazyListScope.shelfTop(
    list: ShelfList<T>,
    state: PagedState<T>,
    search: TextFieldState,
    label: String,
    @PluralsRes noun: Int,
) {
    item(key = "top") {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SearchBox(label, search, list::look)
            if (state.next > 0) {
                Text(textOf(countLine(state, noun)), style = SiteText.hand)
            }
        }
    }
}

private fun <T> LazyListScope.shelfEnd(list: ShelfList<T>, state: PagedState<T>, unmatched: String?, empty: String, onLogIn: () -> Unit) {
    listEnd(
        state = state,
        empty = unmatched ?: empty,
        onMore = list.list::loadMore,
        onRetry = list.list::retry,
        onLogIn = onLogIn,
    )
}

@Composable
private fun Bookmarks(onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: BookmarksViewModel = hiltViewModel()) {
    val now = Instant.now()
    val searchLabel = stringResource(R.string.shelf_search_bookmarks)
    val empty = stringResource(R.string.shelf_no_bookmarks)

    BookmarkSheet(model.bookmarking)
    ShelfPage(model.list) { state, search, unmatched ->
        shelfTop(model.list, state, search, searchLabel, R.plurals.shelf_bookmarks)
        itemsIndexed(state.items, key = { _, item -> item.fanfic.id }) { index, item ->
            (val fanfic, val bookmark) = item

            Column {
                StoryCard(fanfic, now, index, onOpen)
                BookmarkNote(bookmark) { model.bookmarking.open(BookmarkTarget(fanfic.id, fanfic.title, bookmark)) }
            }
        }
        shelfEnd(model.list, state, unmatched, empty, onLogIn)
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
                text = stringResource(
                    when (seenBy(bookmark)) {
                        SeenBy.OnlyMe -> R.string.shelf_only_you_see
                        SeenBy.Everyone -> R.string.shelf_everyone_sees
                        SeenBy.Recommended -> R.string.shelf_recommended
                    },
                ),
                style = SiteText.hand,
            )
            SiteButton(stringResource(R.string.edit), onEdit, primary = false)
        }
    }
}

@Composable
private fun Reading(finished: Boolean, onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: ReadingShelfViewModel = hiltViewModel()) {
    val list = if (finished) model.finished else model.inProgress
    val now = Instant.now()
    val searchLabel = stringResource(if (finished) R.string.shelf_search_finished else R.string.shelf_search_reading)
    val empty = stringResource(if (finished) R.string.shelf_nothing_finished else R.string.shelf_nothing_in_progress)

    ShelfPage(list) { state, search, unmatched ->
        shelfTop(list, state, search, searchLabel, R.plurals.stories)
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
            unmatched = unmatched,
            empty = empty,
            onLogIn = onLogIn,
        )
    }
}

@Composable
private fun CarryOn(story: StoryDto, onOpen: (Destination) -> Unit) {
    val reading = story.viewerReading ?: return
    val number = chapterToRead(reading.chapterNumber, reading.readThrough, story.chapterCount)

    SiteButton(stringResource(R.string.shelf_read_chapter, number), { onOpen(Destination.Chapter(story.id, number)) })
}

@Composable
private fun FollowingList(onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: FollowingViewModel = hiltViewModel()) {
    val following by model.state.collectAsStateWithLifecycle()
    (val kind, val counts, val busy, val problem) = following
    (val count, val told, val searchLabelId = search, val none) = followWords.getValue(kind)
    val kinds = followWords.map { [each, words] ->
        val plural = stringResource(words.plural)

        Choice(each.name, if (counts == null) plural else stringResource(R.string.shelf_kind_count, plural, counted(counts[each.path] ?: 0)))
    }
    val searchLabel = stringResource(searchLabelId)
    val empty = stringResource(none)

    if (problem != null) {
        ProblemDialog(stringResource(R.string.shelf_not_changed), problem, model::problemSeen)
    }

    ShelfPage(model.list) { state, search, unmatched ->
        item(key = "kind") {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SitePickOne(stringResource(R.string.shelf_what_you_follow), kinds, kind.name, { model.show(FollowKind.valueOf(it)) })
                Text(stringResource(told), style = SiteText.small)
            }
        }
        shelfTop(model.list, state, search, searchLabel, count)
        itemsIndexed(state.items, key = { _, item -> item.id }) { _, item ->
            FollowedRow(item, followedPath(kind, item), busy, model, onOpen)
        }
        shelfEnd(model.list, state, unmatched, empty, onLogIn)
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
        SiteToggle(
            text = stringResource(if (following) R.string.shelf_following else R.string.shelf_follow),
            on = following,
            onToggle = { model.toggle(item.id, !following) },
            enabled = !busy,
        )
    }
}

@Composable
private fun YourSeries(
    onOpen: (Destination) -> Unit,
    onLogIn: () -> Unit,
    model: YourSeriesViewModel = hiltViewModel(),
    tools: SeriesToolsViewModel = hiltViewModel(),
) {
    var starting by rememberSaveable { mutableStateOf(false) }
    var coverProblem by rememberSaveable { mutableStateOf<String?>(null) }
    var started by rememberSaveable { mutableStateOf("") }
    val resources = LocalResources.current
    val searchLabel = stringResource(R.string.shelf_search_own_series)
    val empty = stringResource(R.string.shelf_no_series)

    if (starting) {
        SeriesFormSheet(
            series = null,
            model = tools,
            onClose = { starting = false },
            onSaved = { saved ->
                starting = false
                model.list.refresh()
                started = saved.storyId
                coverProblem = saved.coverProblem?.let { resources.textOf(seriesCoverFailed(it, started = true)) }
                if (saved.coverProblem == null) {
                    onOpen(destinationOf("/series/${saved.storyId}"))
                }
            },
            onDeleted = {},
        )
    }

    ShelfPage(model.list) { state, search, unmatched ->
        coverProblem?.let { failure ->
            item(key = "cover problem") {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(failure, color = Site.colours.danger)
                    SiteButton(stringResource(R.string.shelf_open_series), { onOpen(destinationOf("/series/$started")) }, primary = false, small = true)
                }
            }
        }
        item(key = "start") {
            Column(Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(stringResource(R.string.shelf_series_about))
                SiteButton(stringResource(R.string.shelf_start_series), { starting = true })
            }
        }
        shelfTop(model.list, state, search, searchLabel, R.plurals.shelf_series_count)
        itemsIndexed(state.items, key = { _, series -> series.id }) { _, series ->
            SeriesRow(series) { onOpen(destinationOf("/series/${series.id}")) }
        }
        shelfEnd(model.list, state, unmatched, empty, onLogIn)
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
            text = stringResource(
                if (isComplete) R.string.shelf_series_complete else R.string.shelf_series_growing,
                textOf(shownAndHidden(pluralWords(R.plurals.stories, storyCount), hiddenCount)),
                shortDay(updatedAt),
            ),
            style = SiteText.hand,
            color = muted,
        )
    }
}
