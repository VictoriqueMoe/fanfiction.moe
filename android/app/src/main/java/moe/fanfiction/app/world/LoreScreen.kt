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
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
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
import moe.fanfiction.app.ui.richText

private val sides = Modifier.padding(horizontal = 18.dp)

data class LoreState(
    val page: LorePageDto? = null,
    val body: List<Block> = emptyList(),
    val memberId: String? = null,
    val problem: Throwable? = null,
)

@HiltViewModel
class LoreViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val world: WorldRepository,
    account: AccountRepository,
    reports: ReportTools,
) : ViewModel() {
    private val id = saved.toRoute<LoreRoute>().pageId
    private val loaded = MutableStateFlow(LoreState())

    val state: StateFlow<LoreState> = combine(loaded, account.memberId) { state, member -> state.copy(memberId = member) }
        .stateIn(viewModelScope, SharingStarted.Eagerly, LoreState())
    val reporting = reports.of(viewModelScope)

    init {
        load()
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
fun LoreScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: LoreViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val page, val body, val memberId, val problem) = state

    ReportSheet(model.reporting)

    Column(Modifier.fillMaxSize()) {
        PageHead(page?.title ?: "Lore", Site.colours.mint, onBack, crumb = page?.universeName.orEmpty())
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(16.dp), modifier = Modifier.fillMaxSize().navigationBarsPadding()) {
            when {
                problem != null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                page == null -> item { Text("Loading…", color = Site.colours.muted, modifier = sides) }
                else -> {
                    (val id, val universeId, val universeName, val ownerId, val title, val updatedAt, val previous, val next) = page

                    item(key = "updated") {
                        Column(sides) {
                            Text(linked(listOf(Word("Lore of "), Word(universeName, Destination.Universe(universeId, "lore").path))), style = SiteText.small)
                            Text("updated ${shortDay(updatedAt)}", style = SiteText.hand, color = Site.colours.muted)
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
                                SiteButton("Before: ${previous.title}", { onOpen(Destination.Lore(previous.id, universeId)) }, primary = false)
                            }
                            if (next != null) {
                                SiteButton("Next: ${next.title}", { onOpen(Destination.Lore(next.id, universeId)) })
                            }
                        }
                    }
                    item(key = "comments") {
                        CommentsLink(CommentKind.Lore.heading, null, { onOpen(Destination.Comments(CommentKind.Lore, id, title = title)) }, sides)
                    }
                    if (memberId != null && memberId != ownerId) {
                        item(key = "report") {
                            TextButton("Report this page", { model.reporting.open(ReportTarget("lore_page", id, "lore page")) }, sides)
                        }
                    }
                }
            }
        }
    }
}
