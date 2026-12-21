package moe.fanfiction.app.world

import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import moe.fanfiction.app.ui.SiteButton
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import java.time.Instant
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.UniverseRoute
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.browse.StoryBrowser
import moe.fanfiction.app.browse.StoryBrowsing
import moe.fanfiction.app.browse.storyBrowser
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.follow.FollowButton
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowTools
import moe.fanfiction.app.follow.Following
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.LoreRowDto
import moe.fanfiction.app.people.ReportSheet
import moe.fanfiction.app.people.ReportTarget
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.linked
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FolderTabs
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.Segment
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.segmentsOf

private const val UNIVERSE = "universe"
private val sides = Modifier.padding(horizontal = 14.dp)

enum class UniverseTab(val address: String, @StringRes val label: Int) {
    Overview("", R.string.world_tab_overview),
    Lore("lore", R.string.world_tab_lore),
    Characters("characters", R.string.world_tab_characters),
    Stories("stories", R.string.world_tab_stories),
}

data class UniverseState(
    val universe: FandomDto? = null,
    val memberId: String? = null,
    val lore: List<LoreRowDto>? = null,
    val cast: List<CastMemberDto>? = null,
    val loreProblem: Throwable? = null,
    val castProblem: Throwable? = null,
    val moved: Destination? = null,
    val problem: Throwable? = null,
    val ordering: Boolean = false,
    val orderFailed: Boolean = false,
)

fun captionWords(caption: String, name: String): List<Word> = if (caption.isEmpty()) {
    listOf(Word(name))
} else {
    segmentsOf(caption).map { segment ->
        when (segment) {
            is Segment.Words -> Word(segment.text)
            is Segment.Mention -> Word("@${segment.username}")
            is Segment.Link -> Word(segment.url, segment.url)
            is Segment.Gif -> Word(segment.url, segment.url)
        }
    }
}

@HiltViewModel
class UniverseViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val browse: BrowseRepository,
    private val world: WorldRepository,
    private val account: AccountRepository,
    browsing: StoryBrowsing,
    follows: FollowTools,
    reports: ReportTools,
    private val writing: WorldWriting,
) : ViewModel() {
    private val route = saved.toRoute<UniverseRoute>()
    private val id = route.id
    private val _state = MutableStateFlow(UniverseState())
    private var loading: Job? = null

    val firstTab = UniverseTab.entries.firstOrNull { it.address == route.tab } ?: UniverseTab.Overview
    val state: StateFlow<UniverseState> = _state
    val follow: Following = follows.of(viewModelScope, FollowKind.Universe, id)
    val browser: StoryBrowser = browsing.of(viewModelScope, mapOf("category" to id), id, waits = true)
    val reporting = reports.of(viewModelScope)

    init {
        viewModelScope.launch {
            account.known()
            account.memberId.collect { member ->
                _state.update { it.copy(memberId = member) }
                load()
            }
        }
        viewModelScope.launch {
            writing.changed.collect { changed ->
                if (changed == id) {
                    load()
                    if (_state.value.lore != null) {
                        loadLore()
                    }
                    if (_state.value.cast != null) {
                        loadCast()
                    }
                }
            }
        }
    }

    fun load() {
        loading?.cancel()
        _state.update { it.copy(problem = null) }
        loading = viewModelScope.launch {
            browse.fandom(id)
                .onSuccess { universe ->
                    val moved = if (universe.kind == UNIVERSE) null else Destination.Fandom(universe.mergedInto ?: universe.id)
                    _state.update { it.copy(universe = universe, moved = moved) }
                }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }

    fun shown(tab: UniverseTab) {
        val universe = _state.value.universe ?: return

        if (tab == UniverseTab.Stories) {
            browser.shown()
        }
        if (tab == UniverseTab.Lore && _state.value.lore == null && !universe.deleted) {
            loadLore()
        }
        if (tab == UniverseTab.Characters && _state.value.cast == null && !universe.deleted) {
            loadCast()
        }
    }

    fun moveLore(pageId: String, by: Int) {
        val lore = _state.value.lore ?: return
        val from = lore.indexOfFirst { it.id == pageId }
        val to = from + by

        if (from < 0 || to !in lore.indices || _state.value.ordering) {
            return
        }

        val ordered = lore.toMutableList().apply { add(to, removeAt(from)) }

        _state.update { it.copy(ordering = true, orderFailed = false) }
        viewModelScope.launch {
            val answer = writing.orderLore(id, ordered.map { it.id })

            _state.update { it.copy(ordering = false, orderFailed = answer.isFailure, lore = if (answer.isSuccess) ordered else it.lore) }
            if (answer.isFailure) {
                loadLore()
            }
        }
    }

    fun reload(tab: UniverseTab) {
        when (tab) {
            UniverseTab.Lore -> loadLore()
            UniverseTab.Characters -> loadCast()
            else -> load()
        }
    }

    private fun loadLore() {
        _state.update { it.copy(loreProblem = null) }
        viewModelScope.launch {
            world.lore(id)
                .onSuccess { lore -> _state.update { it.copy(lore = lore) } }
                .onFailure { problem -> _state.update { it.copy(loreProblem = problem) } }
        }
    }

    private fun loadCast() {
        _state.update { it.copy(castProblem = null) }
        viewModelScope.launch {
            browse.cast(id)
                .onSuccess { cast -> _state.update { it.copy(cast = cast) } }
                .onFailure { problem -> _state.update { it.copy(castProblem = problem) } }
        }
    }
}

@Composable
fun UniverseScreen(
    onOpen: (Destination) -> Unit,
    onMoved: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    model: UniverseViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    val browsing by model.browser.state.collectAsStateWithLifecycle()
    val stories by model.browser.stories.collectAsStateWithLifecycle()
    var tab by rememberSaveable { mutableStateOf(model.firstTab) }
    val search = rememberTextFieldState()
    (val universe, val memberId, val lore, val cast, val loreProblem, val castProblem, val moved, val problem) = state
    val member = memberId != null
    val canReport = member && universe != null && !universe.canEdit && !universe.deleted
    val shownTab = if (universe?.deleted == true) UniverseTab.Stories else tab

    LaunchedEffect(moved) {
        moved?.let(onMoved)
    }
    LaunchedEffect(shownTab, universe?.id) {
        model.shown(shownTab)
    }

    ReportSheet(model.reporting)

    Column(Modifier.fillMaxSize()) {
        PageHead(universe?.name ?: stringResource(R.string.world_universe), Site.colours.mint, onBack, crumb = stringResource(R.string.world_original_universes)) {
            if (universe != null && !universe.canEdit && !universe.deleted) {
                FollowButton(model.follow)
            }
            if (member && universe != null && !universe.deleted && universe.canEdit) {
                SiteButton(stringResource(R.string.world_write_story_here), { onOpen(Destination.PostStory(universe.id)) }, small = true)
                SiteButton(stringResource(R.string.world_settings), { onOpen(Destination.UniverseSettings(universe.id)) }, primary = false, small = true)
            }
            if (member && universe != null && !universe.deleted && !universe.canEdit && universe.isOpen) {
                SiteButton(stringResource(R.string.world_write_in, universe.name), { onOpen(Destination.PostStory(universe.id)) }, primary = false, small = true)
            }
        }
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.fillMaxSize()) {
            when {
                problem != null && universe == null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                universe == null -> item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
                else -> {
                    item(key = "about") { AboutUniverse(universe) }
                    if (!universe.deleted) {
                        stickyHeader(key = "tabs") {
                            FolderTabs(UniverseTab.entries.map { Choice(it, stringResource(it.label)) }, tab, { tab = it }, Modifier.background(Site.colours.page))
                        }
                    }
                    val listProblem = when (shownTab) {
                        UniverseTab.Lore -> loreProblem
                        UniverseTab.Characters -> castProblem
                        else -> null
                    }

                    when {
                        listProblem != null -> item(key = "list problem") { ProblemView(listProblem, { model.reload(shownTab) }, onLogIn, sides) }
                        shownTab == UniverseTab.Overview -> overview(universe, canReport, model, onOpen)
                        shownTab == UniverseTab.Lore -> lorePages(universe, state, model, onOpen)
                        shownTab == UniverseTab.Characters -> characters(cast, universe.canEdit, onOpen)
                        else -> storyBrowser(model.browser, browsing, stories, search, Instant.now(), onOpen, onLogIn, modifier = sides)
                    }
                }
            }
        }
    }
}

@Composable
private fun AboutUniverse(universe: FandomDto) {
    (val tagline, val deleted) = universe

    Column(sides, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        if (deleted) {
            Text(stringResource(R.string.world_universe_deleted))
        } else {
            if (tagline.isNotEmpty()) {
                Text(tagline, style = SiteText.body.copy(fontStyle = FontStyle.Italic))
            }
            Text(linked(worldWords(universe)), style = SiteText.small)
        }
    }
}

private fun LazyListScope.overview(universe: FandomDto, canReport: Boolean, model: UniverseViewModel, onOpen: (Destination) -> Unit) {
    item(key = "overview") {
        (val id, val name, val overview, val coverImageUrl, val coverCaption) = universe
        val blocks = remember(overview) { richText(overview, BuildConfig.BASE_URL, findLinks = true) }

        Column(sides, verticalArrangement = Arrangement.spacedBy(10.dp)) {
            if (coverImageUrl.isNotEmpty()) {
                Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                    Portrait(coverImageUrl, name, 124.dp)
                    Text(linked(captionWords(coverCaption, name)), style = SiteText.hand, modifier = Modifier.weight(1f))
                }
            }
            for (block in blocks) {
                BlockView(block, SiteText.body)
            }
            if (blocks.isEmpty()) {
                Text(stringResource(if (universe.canEdit) R.string.world_no_overview_owner else R.string.world_no_overview), color = Site.colours.muted)
            }
            CommentsLink(stringResource(R.string.world_comments), null, { onOpen(Destination.Comments(CommentKind.Universe, id, title = name)) })
            if (canReport) {
                TextButton(stringResource(R.string.world_report_universe), { model.reporting.open(ReportTarget("universe", id, R.string.people_what_universe)) })
            }
        }
    }
}

private fun LazyListScope.lorePages(universe: FandomDto, state: UniverseState, model: UniverseViewModel, onOpen: (Destination) -> Unit) {
    (val lore, val ordering, val orderFailed) = state
    val owner = universe.canEdit

    if (owner) {
        item(key = "add lore") {
            Column(sides, verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SiteButton(stringResource(R.string.world_add_lore_page), { onOpen(Destination.AddLore(universe.id)) })
                if (orderFailed) {
                    Text(stringResource(R.string.world_lore_not_reordered), color = Site.colours.danger)
                }
            }
        }
    }

    when {
        lore == null -> item(key = "lore loading") { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
        lore.isEmpty() -> item(key = "no lore") {
            Text(
                text = stringResource(if (owner) R.string.world_no_lore_owner else R.string.world_no_lore),
                modifier = sides,
            )
        }
        else -> itemsIndexed(lore, key = { _, page -> page.id }) { index, page ->
            (val muted, val rule) = Site.colours

            Column(
                modifier = sides
                    .fillMaxWidth()
                    .dashedLine(rule)
                    .clickable { onOpen(Destination.Lore(page.id, universe.id)) }
                    .defaultMinSize(minHeight = 52.dp)
                    .padding(top = 10.dp),
            ) {
                Text("${index + 1}. ${page.title}")
                Text(stringResource(R.string.world_updated, shortDay(page.updatedAt)), style = SiteText.hand, color = muted)
                if (owner) {
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(vertical = 6.dp)) {
                        SiteButton(stringResource(R.string.world_move_up), { model.moveLore(page.id, -1) }, primary = false, small = true, enabled = !ordering && index > 0)
                        SiteButton(stringResource(R.string.world_move_down), { model.moveLore(page.id, 1) }, primary = false, small = true, enabled = !ordering && index < lore.lastIndex)
                    }
                }
            }
        }
    }
}

private fun LazyListScope.characters(cast: List<CastMemberDto>?, owner: Boolean, onOpen: (Destination) -> Unit) {
    when {
        cast == null -> item(key = "cast loading") { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
        cast.isEmpty() -> item(key = "no cast") {
            Text(
                text = stringResource(if (owner) R.string.world_no_characters_owner else R.string.world_no_characters),
                modifier = sides,
            )
        }
        else -> items(cast, key = { it.id }) { member ->
            (val id, val name, val description, val imageUrl, val imageThumbnailUrl) = member

            CharacterRow(name, imageThumbnailUrl.ifEmpty { imageUrl }, description, { onOpen(Destination.Character(id)) }, sides)
        }
    }
}
