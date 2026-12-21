package moe.fanfiction.app.world

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import kotlinx.coroutines.flow.update
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.ui.ConfirmDialog
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.LoreRoute
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.net.dto.LorePageDto
import moe.fanfiction.app.people.ReportSheet
import moe.fanfiction.app.people.ReportTarget
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.linked
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private val sides = Modifier.padding(horizontal = 18.dp)

data class LoreState(
    val page: LorePageDto? = null,
    val body: List<Block> = emptyList(),
    val memberId: String? = null,
    val problem: Throwable? = null,
    val busy: Boolean = false,
    val deleteProblem: Words? = null,
    val deleted: Boolean = false,
)

@HiltViewModel
class LoreViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val world: WorldRepository,
    account: AccountRepository,
    reports: ReportTools,
    private val writing: WorldWriting,
) : ViewModel() {
    private val id = saved.toRoute<LoreRoute>().pageId
    private val loaded = MutableStateFlow(LoreState())

    val state: StateFlow<LoreState> = combine(loaded, account.memberId) { state, member -> state.copy(memberId = member) }
        .stateIn(viewModelScope, SharingStarted.Eagerly, LoreState())
    val reporting = reports.of(viewModelScope)

    init {
        load()
        viewModelScope.launch {
            writing.changed.collect { changed ->
                if (changed == id) {
                    load()
                }
            }
        }
    }

    fun delete() {
        val page = loaded.value.page

        if (page == null || loaded.value.busy) {
            return
        }

        loaded.update { it.copy(busy = true, deleteProblem = null) }
        viewModelScope.launch {
            writing.deleteLore(page.universeId, page.id)
                .onSuccess { loaded.update { it.copy(busy = false, deleted = true) } }
                .onFailure { problem -> loaded.update { it.copy(busy = false, deleteProblem = formProblem(problem, words(R.string.world_lore_not_deleted))) } }
        }
    }

    fun load() {
        loaded.value = LoreState()
        viewModelScope.launch {
            world.lorePage(id)
                .onSuccess { page ->
                    val body = withContext(Dispatchers.Default) { richText(page.body, BuildConfig.BASE_URL) }
                    loaded.value = LoreState(page, body)
                }
                .onFailure { loaded.value = LoreState(problem = it) }
        }
    }
}

@Composable
fun LoreScreen(
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onDeleted: (String) -> Unit,
    model: LoreViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    (val page, val body, val memberId, val problem, val busy, val deleteProblem, val deleted) = state
    var deleting by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(deleted) {
        if (deleted && page != null) {
            onDeleted(page.universeId)
        }
    }

    ReportSheet(model.reporting)
    if (deleting && page != null) {
        ConfirmDialog(
            text = stringResource(R.string.world_delete_page_question, page.title),
            yes = stringResource(R.string.world_delete_page),
            no = stringResource(R.string.keep_it),
            onYes = {
                deleting = false
                model.delete()
            },
            onNo = { deleting = false },
        )
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(page?.title ?: stringResource(R.string.world_lore), Site.colours.mint, onBack, crumb = page?.universeName.orEmpty())
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(16.dp), modifier = Modifier.fillMaxSize().navigationBarsPadding()) {
            when {
                problem != null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                page == null -> item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
                else -> {
                    (val id, val universeId, val universeName, val ownerId, val title, val updatedAt, val previous, val next) = page

                    item(key = "updated") {
                        Column(sides) {
                            Text(
                                text = linked(listOf(Word(stringResource(R.string.world_lore_of)), Word(universeName, Destination.Universe(universeId, "lore").path))),
                                style = SiteText.small,
                            )
                            Text(stringResource(R.string.world_updated, shortDay(updatedAt)), style = SiteText.hand, color = Site.colours.muted)
                        }
                    }
                    items(body) { block -> BlockView(block, SiteText.reading, sides) }
                    item(key = "pager") {
                        FlowRow(
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalArrangement = Arrangement.spacedBy(10.dp),
                            modifier = sides.fillMaxWidth(),
                        ) {
                            if (previous != null) {
                                SiteButton(stringResource(R.string.world_lore_before, previous.title), { onOpen(Destination.Lore(previous.id, universeId)) }, primary = false)
                            }
                            if (next != null) {
                                SiteButton(stringResource(R.string.world_lore_next, next.title), { onOpen(Destination.Lore(next.id, universeId)) })
                            }
                        }
                    }
                    item(key = "comments") {
                        CommentsLink(stringResource(CommentKind.Lore.heading), null, { onOpen(Destination.Comments(CommentKind.Lore, id, title = title)) }, sides)
                    }
                    if (memberId != null && memberId == ownerId) {
                        item(key = "owner") {
                            Column(sides, verticalArrangement = Arrangement.spacedBy(8.dp)) {
                                if (deleteProblem != null) {
                                    Text(textOf(deleteProblem), color = Site.colours.danger)
                                }
                                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                                    SiteButton(stringResource(R.string.world_edit_page), { onOpen(Destination.EditLore(universeId, id)) }, primary = false, small = true)
                                    SiteButton(stringResource(R.string.world_delete_page), { deleting = true }, primary = false, small = true, enabled = !busy)
                                }
                            }
                        }
                    }
                    if (memberId != null && memberId != ownerId) {
                        item(key = "report") {
                            TextButton(stringResource(R.string.world_report_page), { model.reporting.open(ReportTarget("lore_page", id, R.string.people_what_lore_page)) }, sides)
                        }
                    }
                }
            }
        }
    }
}
