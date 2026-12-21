package moe.fanfiction.app.search

import androidx.compose.foundation.background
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
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import java.time.Instant
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.browse.CountAndReasons
import moe.fanfiction.app.browse.RemovableChip
import moe.fanfiction.app.browse.storyCards
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Slant
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.hardShadow
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.textOf

private val placeShape = Slant()

@Composable
fun SearchScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: SearchViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val results by model.results.collectAsStateWithLifecycle()
    val text = rememberTextFieldState(state.typed)
    val focus = remember { FocusRequester() }
    var opened by rememberSaveable { mutableStateOf(false) }
    val empty = stringResource(R.string.search_no_stories)

    LaunchedEffect(Unit) {
        if (!opened && !state.shown) {
            focus.requestFocus()
        }
        opened = true
    }

    fun ask(asked: SearchRoute) {
        if (text.text.toString() != asked.q) {
            text.setTextAndPlaceCursorAtEnd(asked.q)
        }
        model.ask(asked)
    }

    Column(Modifier.fillMaxSize().statusBarsPadding()) {
        Row(
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            modifier = Modifier.padding(start = 14.dp, end = 14.dp, top = 4.dp, bottom = 10.dp),
        ) {
            SiteButton(stringResource(R.string.back), onBack, Modifier.padding(top = 8.dp), primary = false)
            SearchBox(
                label = stringResource(R.string.search_everything),
                text = text,
                onSearch = model::type,
                modifier = Modifier.weight(1f).focusRequester(focus),
                onSubmit = { ask(SearchRoute(q = it)) },
            )
        }
        LazyColumn(
            contentPadding = PaddingValues(start = 14.dp, end = 14.dp, bottom = 20.dp),
            verticalArrangement = Arrangement.spacedBy(if (state.typing) 0.dp else 14.dp),
            modifier = Modifier.fillMaxSize(),
        ) {
            if (state.typing) {
                suggestions(state, onOpen, ::ask)
            } else {
                found(state, results, ::ask, onOpen)
                listEnd(
                    state = results,
                    empty = empty,
                    onMore = model.list::loadMore,
                    onRetry = model.list::retry,
                    onLogIn = onLogIn,
                )
            }
        }
    }
}

private fun LazyListScope.suggestions(state: SearchState, onOpen: (Destination) -> Unit, onAsk: (SearchRoute) -> Unit) {
    (val typed, val suggestions, val problem) = state

    if (typed.isEmpty()) {
        item(key = "start") {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(stringResource(R.string.search_about))
                SiteButton(stringResource(R.string.search_show_every_story), { onAsk(SearchRoute()) }, primary = false)
            }
        }
        return
    }

    item(key = "all") {
        ResultRow(stringResource(R.string.search_stories_for, typed), "") { onAsk(SearchRoute(q = typed)) }
    }
    items(suggestions, key = { "${it.type} ${it.id}" }) { result ->
        ResultRow(result.title, textOf(searchHint(result))) { onOpen(destinationOf(result.url)) }
    }
    if (problem != null) {
        item(key = "problem") {
            Text(
                text = stringResource(R.string.search_suggestions_not_loaded, textOf(problemOf(problem).text)),
                color = Site.colours.danger,
                modifier = Modifier.padding(top = 10.dp),
            )
        }
    }
}

private fun LazyListScope.found(
    state: SearchState,
    results: PagedState<StoryDto>,
    onAsk: (SearchRoute) -> Unit,
    onOpen: (Destination) -> Unit,
) {
    item(key = "places") {
        if (state.places.isNotEmpty()) {
            Places(state.places, onOpen)
        }
    }
    item(key = "count") { FoundTop(state, results, onAsk) }
    storyCards(results, Instant.now(), onOpen)
}

@Composable
private fun ResultRow(title: String, hint: String, onClick: () -> Unit) {
    (val muted, val rule) = Site.colours

    Column(
        verticalArrangement = Arrangement.Center,
        modifier = Modifier
            .fillMaxWidth()
            .dashedLine(rule)
            .clickable(onClick = onClick)
            .defaultMinSize(minHeight = 52.dp)
            .padding(vertical = 10.dp),
    ) {
        Text(title)
        if (hint.isNotEmpty()) {
            Text(hint, style = SiteText.hand, color = muted)
        }
    }
}

@Composable
private fun Places(places: List<SearchResultDto>, onOpen: (Destination) -> Unit) {
    (val ink, val muted, val hardShadow, val ice, val mint, val butter, val radish, val taro) = Site.colours
    val fills = listOf(ice, mint, butter, radish, taro)

    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.search_places_and_people), style = SiteText.heading, modifier = Modifier.semantics { heading() })
        LazyRow(horizontalArrangement = Arrangement.spacedBy(10.dp), contentPadding = PaddingValues(start = 1.dp, end = 4.dp, top = 1.dp, bottom = 4.dp)) {
            itemsIndexed(places, key = { _, place -> "${place.type} ${place.id}" }) { index, place ->
                Column(
                    modifier = Modifier
                        .widthIn(min = 130.dp, max = 220.dp)
                        .hardShadow(placeShape, hardShadow)
                        .inkBorder(placeShape, ink)
                        .background(fills[index % fills.size])
                        .clickable { onOpen(destinationOf(place.url)) }
                        .padding(horizontal = 12.dp, vertical = 10.dp),
                ) {
                    Text(place.title, maxLines = 2, overflow = TextOverflow.Ellipsis)
                    Text(textOf(searchHint(place)), style = SiteText.hand, color = muted, maxLines = 2, overflow = TextOverflow.Ellipsis)
                }
            }
        }
    }
}

@Composable
private fun FoundTop(state: SearchState, results: PagedState<StoryDto>, onAsk: (SearchRoute) -> Unit) {
    var narrowing by rememberSaveable { mutableStateOf(false) }
    val asked = state.asked
    val chips = state.chips

    if (narrowing) {
        NarrowSheet(
            asked = asked,
            narrowings = state.narrowings,
            capped = results.totalCapped,
            onShow = {
                narrowing = false
                onAsk(it)
            },
            onClose = { narrowing = false },
        )
    }

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth(),
        ) {
            CountAndReasons(results, state.whyHidden, Modifier.weight(1f))
            SiteButton(
                text = if (chips.isEmpty()) stringResource(R.string.search_filters) else stringResource(R.string.search_filters_count, chips.size),
                onClick = { narrowing = true },
                primary = false,
            )
        }
        if (chips.isNotEmpty()) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for ((val label, val without) in chips) {
                    RemovableChip(textOf(label)) { onAsk(without) }
                }
            }
        }
        if (results.totalCapped && asked.q.isNotEmpty()) {
            Text(stringResource(R.string.search_first_thousand), style = SiteText.small)
        }
    }
}

@Composable
private fun NarrowSheet(
    asked: SearchRoute,
    narrowings: List<Narrowing>,
    capped: Boolean,
    onShow: (SearchRoute) -> Unit,
    onClose: () -> Unit,
) {
    var picked by remember { mutableStateOf(asked) }

    SiteSheet(
        title = stringResource(R.string.search_filters),
        onClose = onClose,
        foot = {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SiteButton(stringResource(R.string.search_reset), { picked = SearchRoute(q = asked.q, tag = asked.tag) }, primary = false)
                SiteButton(stringResource(R.string.search_show_stories), { onShow(picked) }, Modifier.weight(1f))
            }
        },
    ) {
        Text(
            text = stringResource(if (capped) R.string.search_counted_from_first else R.string.search_number_meaning),
            style = SiteText.small,
            color = Site.colours.muted,
        )
        for ((val name, val label, val choices) in narrowings) {
            SitePickOne(
                label = stringResource(label),
                choices = choices.map { [value, shown] -> Choice(value, textOf(shown)) },
                chosen = picked.fields().getValue(name),
                onChoose = { picked = picked.with(name, it) },
            )
        }
    }
}
