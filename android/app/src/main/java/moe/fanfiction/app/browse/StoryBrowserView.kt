package moe.fanfiction.app.browse

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import java.time.Instant
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countLine
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.story.StoryCard
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private val chipShape = RoundedCornerShape(10.dp)

fun LazyListScope.storyBrowser(
    browser: StoryBrowser,
    browsing: BrowsingState,
    stories: PagedState<StoryDto>,
    search: TextFieldState,
    now: Instant,
    onOpen: (Destination) -> Unit,
    onLogIn: () -> Unit,
    modifier: Modifier = Modifier,
    actions: @Composable () -> Unit = {},
) {
    item(key = "filters") {
        Box(modifier) {
            BrowserTop(browser, browsing, stories, search, actions)
        }
    }
    storyCards(stories, now, onOpen, modifier)
    listEnd(
        state = stories,
        empty = emptyWords(browsing),
        onMore = browser.list::loadMore,
        onRetry = browser.list::retry,
        onLogIn = onLogIn,
        modifier = modifier,
    )
}

fun LazyListScope.storyCards(stories: PagedState<StoryDto>, now: Instant, onOpen: (Destination) -> Unit, modifier: Modifier = Modifier) {
    itemsIndexed(stories.items, key = { _, story -> story.id }) { index, story ->
        StoryCard(story, now, index, onOpen, modifier)
    }
}

private fun emptyWords(browsing: BrowsingState): Words = when {
    browsing.search.isNotEmpty() -> words(R.string.browse_nothing_matches, browsing.search)
    browsing.chips.isNotEmpty() -> words(R.string.browse_no_stories_match_filters)
    else -> words(R.string.browse_no_stories_here)
}

@Composable
private fun BrowserTop(
    browser: StoryBrowser,
    browsing: BrowsingState,
    stories: PagedState<StoryDto>,
    search: TextFieldState,
    actions: @Composable () -> Unit,
) {
    var choosing by rememberSaveable { mutableStateOf(false) }
    val chips = browsing.chips

    if (choosing) {
        FilterSheet(
            browsing = browsing,
            onOptions = browser::loadOptions,
            onShow = { filters, sort ->
                choosing = false
                browser.show(filters, sort)
            },
            onClose = { choosing = false },
        )
    }

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        SearchBox(stringResource(R.string.browse_search_these), search, browser::search)
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth(),
        ) {
            CountAndReasons(stories, browsing.whyHidden, Modifier.weight(1f))
            actions()
            SiteButton(
                text = if (chips.isEmpty()) stringResource(R.string.browse_filters) else stringResource(R.string.browse_filters_count, chips.size),
                onClick = { choosing = true },
                primary = false,
            )
        }
        if (chips.isNotEmpty()) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for ((val label, val without) in chips) {
                    RemovableChip(textOf(label)) { browser.show(without, browsing.sort) }
                }
            }
        }
    }
}

@Composable
fun CountAndReasons(stories: PagedState<StoryDto>, reasons: List<Words>, modifier: Modifier = Modifier) {
    var explaining by rememberSaveable { mutableStateOf(false) }
    (val hidden, val next, val finished) = stories

    Column(modifier) {
        if (next > 0 || finished) {
            Text(textOf(countLine(stories, R.plurals.stories)), style = SiteText.hand)
        }
        if (hidden > 0 && reasons.isNotEmpty()) {
            TextButton(stringResource(if (explaining) R.string.browse_hide_reasons else R.string.browse_why_hidden), { explaining = !explaining })
            if (explaining) {
                Text(textOf(Joined(reasons)), style = SiteText.small)
            }
        }
    }
}

@Composable
fun RemovableChip(label: String, onRemove: () -> Unit) {
    (val ink, val butter) = Site.colours
    val remove = stringResource(R.string.browse_remove_filter, label)

    Text(
        text = stringResource(R.string.browse_chip, label),
        style = SiteText.small,
        modifier = Modifier
            .inkBorder(chipShape, ink)
            .clip(chipShape)
            .background(butter)
            .clickable(role = Role.Button, onClick = onRemove)
            .semantics { contentDescription = remove }
            .defaultMinSize(minHeight = 44.dp)
            .padding(horizontal = 12.dp, vertical = 12.dp),
    )
}
