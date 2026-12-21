package moe.fanfiction.app.world

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.maxLengthReject
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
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
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.LoreEditRoute
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.editor.EditorState
import moe.fanfiction.app.editor.RichEditor
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.LorePageDto
import moe.fanfiction.app.net.dto.LoreSaveDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.typingPause
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.UnsavedStore
import moe.fanfiction.app.write.WriteRepository
import moe.fanfiction.app.write.keptWords
import moe.fanfiction.app.write.KeptNotice
import moe.fanfiction.app.write.KeptWriting
import moe.fanfiction.app.write.UNIVERSE
import moe.fanfiction.app.write.leaveWords

const val LORE_TITLE_LENGTH = 200


@Serializable
data class KeptLore(val version: String = "", val title: String = "", val body: String = "")

data class LoreEditState(
    val loaded: Boolean = false,
    val problem: Throwable? = null,
    val denied: Boolean = false,
    val universe: FandomDto? = null,
    val page: LorePageDto? = null,
    val changed: Boolean = false,
    val kept: Words? = null,
    val offered: Boolean = false,
    val notKept: Boolean = false,
    val busy: Boolean = false,
    val saveProblem: Words? = null,
    val saved: String? = null,
)

@Stable
class LoreWriting(val title: TextFieldState, val body: EditorState)

fun lorePrefix(universeId: String): String = "lore-$universeId-"

fun loreKey(universeId: String, pageId: String): String = lorePrefix(universeId) + pageId.ifEmpty { "new" }

@OptIn(FlowPreview::class)
@HiltViewModel
class LoreEditViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val world: WorldRepository,
    private val writing: WorldWriting,
    private val write: WriteRepository,
    private val account: AccountRepository,
    unsaved: UnsavedStore,
) : ViewModel() {
    private val route = saved.toRoute<LoreEditRoute>()
    private val _state = MutableStateFlow(LoreEditState())
    private val kept = KeptWriting(unsaved, KeptLore.serializer()) { loreKey(route.universeId, route.pageId) }
    private var untouched: KeptLore? = null

    val universeId = route.universeId
    val state: StateFlow<LoreEditState> = _state
    var fields by mutableStateOf<LoreWriting?>(null)
        private set

    init {
        load()
        viewModelScope.launch {
            snapshotFlow { fields?.let { listOf(it.title.text, it.body.draft) } }.drop(1).debounce(typingPause).collectLatest { keep() }
        }
        viewModelScope.launch {
            account.memberId.drop(1).collect { load() }
        }
    }

    fun load() {
        _state.update { it.copy(problem = null) }

        viewModelScope.launch {
            val member = account.known().getOrNull() as? Account.Member
            val found = if (member == null) Result.failure(ApiError.SignedOut()) else write.fandom(universeId)
            val universe = found.getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }

            if (universe.kind != UNIVERSE ||!universe.canEdit || universe.deleted) {
                _state.update { it.copy(denied = true) }
                return@launch
            }

            val page = if (route.pageId.isEmpty()) {
                null
            } else {
                world.lorePage(route.pageId).getOrElse { problem ->
                    _state.update { it.copy(problem = problem) }
                    return@launch
                }
            }

            if (page != null && page.universeId != universeId) {
                _state.update { it.copy(problem = ApiError.NotFound()) }
                return@launch
            }

            val offer = kept.read()

            fields = LoreWriting(TextFieldState(page?.title.orEmpty()), EditorState(page?.body.orEmpty(), rich = true))
            untouched = written()
            _state.update {
                it.copy(
                    loaded = true,
                    universe = universe,
                    page = page,
                    kept = offer?.let { offered -> keptWords(offered, page != null && offered.writing?.version != page.updatedAt, words(R.string.write_what_page)) },
                    offered = offer?.writing != null,
                )
            }
        }
    }

    private fun written(): KeptLore? = fields?.let { KeptLore("", it.title.text.toString(), it.body.html) }

    private suspend fun keep() {
        val now = written() ?: return
        val changed = now != untouched
        val failed = kept.keep(now.copy(version = _state.value.page?.updatedAt.orEmpty()), changed)

        _state.update { it.copy(changed = changed, notKept = failed, saveProblem = null) }
    }

    fun carryOn() {
        val writing = kept.carryOn() ?: return

        fields = LoreWriting(TextFieldState(writing.title), EditorState(writing.body, rich = true))
        _state.update { it.copy(kept = null, offered = false, changed = true) }
    }

    fun discard() {
        _state.update { it.copy(kept = null, offered = false) }
        viewModelScope.launch {
            kept.clear()
            keep()
        }
    }

    fun save() {
        val now = written() ?: return
        (val page, val busy) = _state.value

        if (busy || now.title.isBlank()) {
            return
        }

        _state.update { it.copy(busy = true, saveProblem = null) }

        viewModelScope.launch {
            val sent = LoreSaveDto(now.title.trim(), now.body)
            val answer = if (page == null) writing.addLore(universeId, sent) else writing.saveLore(universeId, page.id, sent).map { page.id }

            answer
                .onSuccess { id ->
                    kept.clear()
                    _state.update { it.copy(busy = false, saved = id) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.world_lore_not_saved))) } }
        }
    }
}

@Composable
fun LoreEditScreen(
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onUniverse: (String) -> Unit,
    onPage: (String) -> Unit,
    model: LoreEditViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    (val loaded, val problem, val denied, val universe, val page, val changed, val kept, val offered, val notKept, val busy, val saveProblem, val saved) = state
    val fields = model.fields
    val scroll = rememberScrollState()
    var leaving by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(saved, denied) {
        when {
            saved != null -> onPage(saved)
            denied -> onUniverse(model.universeId)
        }
    }
    BackHandler(enabled = changed) { leaving = true }

    Column(Modifier.fillMaxSize().imePadding()) {
        Box(Modifier.weight(1f)) {
            Column(Modifier.fillMaxSize().verticalScroll(scroll)) {
                PageHead(
                    title = stringResource(if (page == null) R.string.world_new_lore_page else R.string.world_edit_lore_page),
                    fill = Site.colours.butter,
                    onBack = {
                        if (changed) {
                            leaving = true
                        } else {
                            onBack()
                        }
                    },
                    crumb = universe?.name.orEmpty(),
                    back = stringResource(R.string.cancel),
                )
                Column(verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 24.dp).navigationBarsPadding()) {
                    when {
                        problem != null -> ProblemView(problem, model::load, onLogIn)
                        !loaded || fields == null -> Text(stringResource(R.string.loading), color = Site.colours.muted)
                        else -> {
                            KeptNotice(kept?.let { textOf(it) }, offered, model::carryOn, model::discard)
                            if (notKept) {
                                Text(stringResource(R.string.world_page_not_kept), color = Site.colours.danger)
                            }
                            SiteField(stringResource(R.string.world_title), fields.title, limit = InputTransformation.maxLengthReject(LORE_TITLE_LENGTH))
                            RichEditor(stringResource(R.string.world_page), fields.body, stringResource(R.string.world_page_hint))
                            if (saveProblem != null) {
                                Text(textOf(saveProblem), color = Site.colours.danger)
                            }
                            SiteButton(
                                text = stringResource(if (busy) R.string.saving else R.string.world_save_page),
                                onClick = model::save,
                                enabled = !busy && fields.title.text.isNotBlank(),
                            )
                        }
                    }
                }
            }
            StatusBarCover(scroll, Site.colours.page)
        }
    }

    if (leaving) {
        ConfirmDialog(
            text = textOf(leaveWords(words(R.string.write_what_page), offered, notKept)),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.world_keep_writing),
            onYes = {
                leaving = false
                onBack()
            },
            onNo = { leaving = false },
        )
    }
}
