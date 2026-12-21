package moe.fanfiction.app.people

import android.content.res.Resources
import androidx.annotation.PluralsRes
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.BiasAlignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil3.compose.AsyncImage
import java.time.Instant
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemDialog
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.browse.StorySort
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.follow.FollowButton
import moe.fanfiction.app.net.dto.BookmarkItemDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countLine
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.story.StoryCard
import moe.fanfiction.app.story.linked
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.FolderTabs
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pictureAddress
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.world.SeriesRow
import moe.fanfiction.app.world.UniverseRow

const val BANNER_SHAPE = 6f
private val sides = Modifier.padding(horizontal = 14.dp)

@Composable
fun ProfileScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: ProfileViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    var tab by rememberSaveable { mutableStateOf(model.firstTab) }
    (val profile, val memberId, val blocking, val follow, val busy, val actionProblem, val problem) = state
    val stories = shown(model.stories)
    val series = shown(model.series)
    val bookmarks = shown(model.bookmarks)
    val universes = shown(model.universes)
    val name = profile?.let(::profileName) ?: model.username
    val now = Instant.now()
    val resources = LocalResources.current

    if (actionProblem != null) {
        ProblemDialog(stringResource(R.string.people_did_not_work), actionProblem, model::problemSeen)
    }
    ReportSheet(model.reporting)

    Column(Modifier.fillMaxSize()) {
        PageHead(name, Site.colours.butter, onBack, crumb = "@${profile?.username ?: model.username}") {
            if (!blocking) {
                follow?.let { FollowButton(it) }
            }
            if (profile != null && memberId != null && !state.mine) {
                MemberMenu(profile, blocking, busy, model, onOpen)
            }
        }
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.fillMaxSize()) {
            when {
                problem != null && profile == null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                profile == null -> item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
                else -> {
                    item(key = "card") { MemberCard(profile, state.mine, blocking, onOpen) }
                    item(key = "about") { AboutMember(profile, state.mine) }
                    stickyHeader(key = "tabs") {
                        FolderTabs(tabsOf(profile).map { [value, label] -> Choice(value, textOf(label)) }, tab, { tab = it }, Modifier.background(Site.colours.page))
                    }
                    when (tab) {
                        ProfileTab.Stories -> tabList(
                            shown = stories,
                            resources = resources,
                            label = R.string.people_search_stories,
                            noun = R.plurals.stories,
                            empty = if (state.mine) words(R.string.people_no_stories_yours) else words(R.string.people_no_stories, name),
                            onLogIn = onLogIn,
                            key = { it.id },
                            extra = {
                                StorySortButton(state.sort, model::sortBy)
                                ArrangeNote(state, stories.searched, stories.state.total)
                            },
                        ) { index, story ->
                            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                                StoryCard(story, now, index, onOpen)
                                if (canArrange(state.mine, state.sort, stories.searched)) {
                                    ArrangeButtons(story, index + 1, stories.state.total, busy, model::move)
                                }
                            }
                        }
                        ProfileTab.Series -> tabList(
                            shown = series,
                            resources = resources,
                            label = R.string.people_search_series,
                            noun = R.plurals.people_series,
                            empty = if (state.mine) words(R.string.people_no_series_yours) else words(R.string.people_no_series, name),
                            onLogIn = onLogIn,
                            key = { it.id },
                        ) { _, row -> SeriesRow(row, { onOpen(destinationOf("/series/${row.id}")) }) }
                        ProfileTab.Bookmarks -> tabList(
                            shown = bookmarks,
                            resources = resources,
                            label = R.string.people_search_bookmarks,
                            noun = R.plurals.people_bookmarks,
                            empty = if (state.mine) words(R.string.people_no_bookmarks_yours) else words(R.string.people_no_bookmarks, name),
                            onLogIn = onLogIn,
                            key = { it.fanfic.id },
                        ) { index, item ->
                            Column {
                                StoryCard(item.fanfic, now, index, onOpen)
                                BookmarkSlip(item, state.mine, memberId != null) {
                                    model.reporting.open(ReportTarget("bookmark", item.fanfic.id, R.string.people_what_bookmark_note, profile.id))
                                }
                            }
                        }
                        ProfileTab.Universes -> tabList(
                            shown = universes,
                            resources = resources,
                            label = R.string.people_search_universes,
                            noun = R.plurals.people_universes,
                            empty = if (state.mine) words(R.string.people_no_universes_yours) else words(R.string.people_no_universes, name),
                            onLogIn = onLogIn,
                            key = { it.id },
                        ) { _, row -> UniverseRow(row, withOwner = false, { onOpen(destinationOf("/universes/${row.id}")) }) }
                    }
                }
            }
        }
    }
}

private fun tabsOf(profile: ProfileDto): List<Pair<ProfileTab, Words>> {
    (val storyCount, val seriesCount, val bookmarkCount, val universeCount) = profile.stats

    return listOf(
        ProfileTab.Stories to words(R.string.people_tab_stories, counted(storyCount)),
        ProfileTab.Series to words(R.string.people_tab_series, counted(seriesCount)),
        ProfileTab.Bookmarks to words(R.string.people_tab_bookmarks, counted(bookmarkCount)),
        ProfileTab.Universes to words(R.string.people_tab_universes, counted(universeCount)),
    )
}

@Composable
private fun MemberMenu(profile: ProfileDto, blocking: Boolean, busy: Boolean, model: ProfileViewModel, onOpen: (Destination) -> Unit) {
    var open by rememberSaveable { mutableStateOf(false) }
    var blockingNow by rememberSaveable { mutableStateOf(false) }
    val name = profileName(profile)

    fun choose(act: () -> Unit) {
        open = false
        if (!busy) {
            act()
        }
    }

    if (blockingNow) {
        ConfirmDialog(
            text = stringResource(R.string.people_block_question, name),
            yes = stringResource(R.string.people_block_name, name),
            no = stringResource(R.string.people_keep_things),
            onYes = {
                blockingNow = false
                model.block(true)
            },
            onNo = { blockingNow = false },
        )
    }
    if (open) {
        SiteSheet(stringResource(R.string.more), { open = false }) {
            Column {
                if (!blocking && takesLetters(profile)) {
                    MenuRow(stringResource(R.string.people_write_a_letter)) { choose { onOpen(Destination.LetterTo(profile.id)) } }
                }
                if (blocking) {
                    MenuRow(stringResource(R.string.people_unblock)) { choose { model.block(false) } }
                } else if (canBeBlocked(profile)) {
                    MenuRow(stringResource(R.string.people_block)) { choose { blockingNow = true } }
                }
                MenuRow(stringResource(R.string.report)) { choose { model.reporting.open(ReportTarget("user", profile.id, R.string.people_what_member)) } }
            }
        }
    }

    SiteButton(stringResource(R.string.more), { open = true }, primary = false)
}

@Composable
private fun MemberCard(profile: ProfileDto, mine: Boolean, blocking: Boolean, onOpen: (Destination) -> Unit) {
    (val avatarUrl, val role, val bannerUrl, val bannerPosition) = profile
    val name = profileName(profile)
    val identity = identityLine(profile)
    (val muted, val danger) = Site.colours

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        if (bannerUrl.isNotEmpty()) {
            AsyncImage(
                model = pictureAddress(bannerUrl),
                contentDescription = null,
                contentScale = ContentScale.Crop,
                alignment = BiasAlignment(0f, bannerPosition / 50f - 1f),
                modifier = sides.fillMaxWidth().aspectRatio(BANNER_SHAPE),
            )
        }
        Row(sides, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Portrait(avatarUrl, name, 96.dp, tilt = -3f)
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Stamp(textOf(roleName(role)))
                if (identity.isNotEmpty()) {
                    Text(identity)
                }
                for ([label, value] in profileFacts(profile)) {
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Text(stringResource(label), style = SiteText.small, color = muted)
                        Text(textOf(value), style = SiteText.small, color = if (label == R.string.people_account) danger else Site.colours.ink)
                    }
                }
            }
        }
        if (blocking) {
            Text(stringResource(R.string.people_you_blocked, name), modifier = sides)
        }
        if (mine) {
            FlowRow(sides, horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SiteButton(stringResource(R.string.people_your_shelf), { onOpen(Destination.Shelf(ShelfTab.Bookmarks.address)) }, primary = false)
                SiteButton(stringResource(R.string.people_edit_your_profile), { onOpen(Destination.Account()) }, primary = false)
            }
        }
    }
}

@Composable
private fun AboutMember(profile: ProfileDto, mine: Boolean) {
    val name = profileName(profile)
    val bio = remember(profile.bio) { richText(profile.bio, BuildConfig.BASE_URL, findLinks = true) }
    val links = remember(profile) { profileLinks(profile) }

    Column(sides, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        TapedNote {
            Text(stringResource(R.string.people_about, name), style = SiteText.heading, modifier = Modifier.semantics { heading() })
            for (block in bio) {
                BlockView(block, SiteText.small)
            }
            if (bio.isEmpty()) {
                Text(stringResource(if (mine) R.string.people_no_bio_yours else R.string.people_no_bio), style = SiteText.small)
            }
        }
        if (links.isNotEmpty()) {
            TapedNote(tilt = 0.6f, fill = Site.colours.mint) {
                Text(stringResource(R.string.people_find_elsewhere, name), style = SiteText.heading, modifier = Modifier.semantics { heading() })
                for (link in links) {
                    Text(linked(linkWords(link, stringResource(R.string.people_link_label, stringResource(link.label)))), style = SiteText.small)
                }
            }
        }
    }
}

private data class Shown<T>(val list: ProfileList<T>, val state: PagedState<T>, val searched: String, val search: TextFieldState)

@Composable
private fun ArrangeNote(state: ProfileState, searched: String, total: Int) {
    (val arranged, val arrangeFailed) = state

    when {
        !state.mine || total < 2 -> Unit
        arranged != null -> Text(textOf(arranged), color = if (arrangeFailed) Site.colours.danger else Site.colours.ink)
        canArrange(state.mine, state.sort, searched) -> Text(stringResource(R.string.people_arrange_help), style = SiteText.small, color = Site.colours.muted)
        else -> Text(stringResource(R.string.people_arrange_unavailable), style = SiteText.small, color = Site.colours.muted)
    }
}

@Composable
private fun ArrangeButtons(story: StoryDto, position: Int, total: Int, busy: Boolean, onMove: (StoryDto, Int) -> Unit) {
    var choosing by rememberSaveable { mutableStateOf(false) }

    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(stringResource(R.string.people_earlier), { onMove(story, position - 1) }, primary = false, small = true, enabled = !busy && position > 1)
        SiteButton(stringResource(R.string.people_later), { onMove(story, position + 1) }, primary = false, small = true, enabled = !busy && position < total)
        SiteButton(stringResource(R.string.people_move_to_position), { choosing = true }, primary = false, small = true, enabled = !busy && total > 1)
    }

    if (choosing) {
        val place = rememberTextFieldState("$position")
        val chosen = place.text.toString().toIntOrNull()

        SiteSheet(
            title = stringResource(R.string.people_move_title, story.title),
            onClose = { choosing = false },
            foot = {
                SiteButton(
                    text = stringResource(R.string.people_move),
                    onClick = {
                        choosing = false
                        chosen?.let { onMove(story, it) }
                    },
                    enabled = chosen != null && chosen in 1..total,
                )
            },
        ) {
            SiteField(stringResource(R.string.people_position_from, total), place, keyboard = KeyboardOptions(keyboardType = KeyboardType.Number))
        }
    }
}

@Composable
private fun <T> shown(list: ProfileList<T>): Shown<T> {
    val state by list.state.collectAsStateWithLifecycle()
    val searched by list.search.collectAsStateWithLifecycle()

    return Shown(list, state, searched, rememberTextFieldState(searched))
}

private fun <T> LazyListScope.tabList(
    shown: Shown<T>,
    resources: Resources,
    @StringRes label: Int,
    @PluralsRes noun: Int,
    empty: Words,
    onLogIn: () -> Unit,
    key: (T) -> String,
    extra: @Composable () -> Unit = {},
    row: @Composable (Int, T) -> Unit,
) {
    (val list, val state, val searched, val search) = shown

    item(key = "top of $noun") {
        LaunchedEffect(list) {
            list.look(search.text.trim().toString())
            list.shown()
        }

        Column(sides, verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SearchBox(stringResource(label), search, list::look)
            extra()
            if (state.next > 0) {
                Text(textOf(countLine(state, noun)), style = SiteText.hand)
            }
        }
    }
    itemsIndexed(state.items, key = { _, item -> "$noun ${key(item)}" }) { index, item ->
        Box(sides) {
            row(index, item)
        }
    }
    listEnd(
        state = state,
        empty = resources.textOf(if (searched.isEmpty()) empty else words(R.string.people_nothing_matches, searched)),
        onMore = list.list::loadMore,
        onRetry = list.list::retry,
        onLogIn = onLogIn,
        modifier = sides,
    )
}

@Composable
private fun StorySortButton(sort: StorySort, onSort: (StorySort) -> Unit) {
    var sorting by rememberSaveable { mutableStateOf(false) }

    if (sorting) {
        SiteSheet(stringResource(R.string.people_sort_by), { sorting = false }) {
            for ([value, label] in profileSorts) {
                SiteRadio(stringResource(label), value == sort, {
                    sorting = false
                    onSort(value)
                })
            }
        }
    }

    TextButton(
        stringResource(R.string.people_sort, stringResource(profileSorts.firstOrNull { it.first == sort }?.second ?: profileSorts.first().second)),
        { sorting = true },
    )
}

@Composable
private fun BookmarkSlip(item: BookmarkItemDto, mine: Boolean, member: Boolean, onReport: () -> Unit) {
    (val notes, val isPrivate, val isRec) = item.bookmark
    val blocks = remember(notes) { richText(notes, BuildConfig.BASE_URL, findLinks = true) }
    val onlyMine = mine && isPrivate

    if (blocks.isEmpty() && !isRec && !onlyMine) {
        return
    }

    TapedNote(Modifier.padding(start = 24.dp, end = 10.dp), tilt = 0.5f) {
        if (isRec) {
            Stamp(stringResource(R.string.people_recommended))
        }
        for (block in blocks) {
            BlockView(block, SiteText.small)
        }
        if (onlyMine) {
            Text(stringResource(R.string.people_only_you), style = SiteText.hand)
        }
        if (member && !mine && blocks.isNotEmpty()) {
            TextButton(stringResource(R.string.people_report_this_note), onReport)
        }
    }
}
