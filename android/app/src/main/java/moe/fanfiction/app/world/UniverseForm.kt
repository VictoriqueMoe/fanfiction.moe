package moe.fanfiction.app.world

import android.net.Uri
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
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
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.UniverseFormRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.editor.EditorState
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.NewUniverseDto
import moe.fanfiction.app.net.dto.UniverseSaveDto
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.Unstopped
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.CoverChoice
import moe.fanfiction.app.write.UNIVERSE
import moe.fanfiction.app.write.CoverPick
import moe.fanfiction.app.write.CoverPicker
import moe.fanfiction.app.write.WriteRepository
import moe.fanfiction.app.write.coverPick
import moe.fanfiction.app.write.showsCover
import moe.fanfiction.app.write.textLength

const val UNIVERSE_NAME_LENGTH = 100
const val TAGLINE_LENGTH = 200
const val OVERVIEW_LENGTH = 5000


data class UniverseFormState(
    val loaded: Boolean = false,
    val problem: Throwable? = null,
    val denied: Boolean = false,
    val universe: FandomDto? = null,
    val username: String = "",
    val isOpen: Boolean = true,
    val cover: CoverPick = CoverPick(),
    val largestPicture: Long = 0,
    val busy: Boolean = false,
    val saveProblem: Words? = null,
    val note: Words? = null,
    val created: String? = null,
    val deleted: Boolean = false,
)

@Stable
class UniverseWriting(val name: TextFieldState, val tagline: TextFieldState, val overview: EditorState, val caption: TextFieldState)

fun universeCoverFailed(problem: Throwable): Words =
    words(R.string.world_universe_cover_failed, Unstopped(formProblem(problem, words(R.string.write_picture_not_uploaded))))

@HiltViewModel
class UniverseFormViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val writing: WorldWriting,
    private val write: WriteRepository,
    private val site: SiteRepository,
    private val account: AccountRepository,
    private val pictures: PictureFiles,
) : ViewModel() {
    private val _state = MutableStateFlow(UniverseFormState())

    val id = saved.toRoute<UniverseFormRoute>().id
    val state: StateFlow<UniverseFormState> = _state
    var fields by mutableStateOf<UniverseWriting?>(null)
        private set

    init {
        load()
        viewModelScope.launch {
            account.memberId.drop(1).collect { load() }
        }
    }

    fun load() {
        _state.update { it.copy(problem = null) }

        viewModelScope.launch {
            val member = account.known().getOrNull() as? Account.Member
            val found = when {
                member == null -> Result.failure(ApiError.SignedOut())
                id.isEmpty() -> Result.success(null)
                else -> write.fandom(id)
            }
            val universe = found.getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }

            if (universe != null && (universe.kind != UNIVERSE ||!universe.canEdit || universe.deleted)) {
                _state.update { it.copy(denied = true) }
                return@launch
            }

            val info = site.info.value ?: site.refresh().getOrNull()

            fields = UniverseWriting(
                name = TextFieldState(universe?.name.orEmpty()),
                tagline = TextFieldState(universe?.tagline.orEmpty()),
                overview = EditorState(universe?.overview.orEmpty()),
                caption = TextFieldState(universe?.coverCaption.orEmpty()),
            )
            _state.update {
                it.copy(
                    loaded = true,
                    universe = universe,
                    username = member?.user?.username.orEmpty(),
                    isOpen = universe?.isOpen ?: true,
                    largestPicture = info?.maxImageSize ?: 0,
                )
            }
        }
    }

    fun open(on: Boolean) {
        _state.update { it.copy(isOpen = on, note = null) }
    }

    fun pickCover(address: Uri) {
        val picked = pictures.describe(address)

        _state.update { it.copy(cover = coverPick(it.cover, picked, it.largestPicture), note = null) }
    }

    fun setCover(cover: CoverChoice) {
        _state.update { it.copy(cover = CoverPick(cover), note = null) }
    }

    fun save() {
        val now = fields ?: return
        (val universe, val isOpen, val cover, val busy) = _state.value
        val name = now.name.text.trim().toString()

        if (busy || name.isEmpty()) {
            return
        }

        _state.update { it.copy(busy = true, saveProblem = null, note = null) }

        viewModelScope.launch {
            if (universe == null) {
                create(NewUniverseDto(name, now.overview.html, now.caption.text.trim().toString()), cover.cover)
            } else {
                change(universe.id, UniverseSaveDto(name, now.tagline.text.trim().toString(), now.overview.html, now.caption.text.trim().toString(), isOpen), cover.cover)
            }
        }
    }

    private suspend fun create(universe: NewUniverseDto, cover: CoverChoice) {
        val made = writing.startUniverse(universe).getOrElse { problem ->
            _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.world_universe_not_created))) }
            return
        }
        val failed = writing.universeCover(made.id, cover).exceptionOrNull()

        if (failed == null) {
            _state.update { it.copy(busy = false, created = made.id) }
        } else {
            _state.update { it.copy(busy = false, universe = made, cover = CoverPick(), saveProblem = universeCoverFailed(failed)) }
        }
    }

    private suspend fun change(id: String, universe: UniverseSaveDto, cover: CoverChoice) {
        writing.universeCover(id, cover).onFailure { problem ->
            val failed = Joined(listOf(formProblem(problem, words(R.string.world_cover_not_saved)), words(R.string.world_nothing_else_changed)))

            _state.update { it.copy(busy = false, saveProblem = failed) }
            return
        }

        val saved = writing.saveUniverse(id, universe)
        val now = write.fandom(id).getOrNull()

        _state.update {
            it.copy(
                busy = false,
                universe = now ?: it.universe,
                cover = if (now == null) it.cover else CoverPick(),
                note = words(R.string.saved).takeIf { saved.isSuccess },
                saveProblem = saved.exceptionOrNull()?.let { problem -> formProblem(problem, words(R.string.world_universe_not_saved)) },
            )
        }
    }

    fun delete() {
        (val universe, val busy) = _state.value

        if (universe == null || busy) {
            return
        }

        _state.update { it.copy(busy = true, saveProblem = null, note = null) }

        viewModelScope.launch {
            writing.deleteUniverse(universe.id)
                .onSuccess { _state.update { it.copy(busy = false, deleted = true) } }
                .onFailure { problem -> _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.world_universe_not_deleted))) } }
        }
    }
}

@Composable
fun UniverseFormScreen(
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onUniverse: (String) -> Unit,
    onDeleted: (String) -> Unit,
    model: UniverseFormViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    (val loaded, val problem, val denied, val universe, val username, val created, val deleted) = state
    val fields = model.fields
    val page = rememberScrollState()

    LaunchedEffect(created, denied, deleted) {
        when {
            deleted -> onDeleted(username)
            created != null -> onUniverse(created)
            denied -> onUniverse(model.id)
        }
    }

    Column(Modifier.fillMaxSize().imePadding()) {
        Box(Modifier.weight(1f)) {
            Column(Modifier.fillMaxSize().verticalScroll(page)) {
                PageHead(
                    title = stringResource(if (universe == null) R.string.world_start_universe else R.string.world_about_universe),
                    fill = Site.colours.butter,
                    onBack = onBack,
                    crumb = universe?.name.orEmpty(),
                    back = stringResource(if (universe == null) R.string.cancel else R.string.back),
                )
                Column(verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 24.dp).navigationBarsPadding()) {
                    when {
                        problem != null -> ProblemView(problem, model::load, onLogIn)
                        !loaded || fields == null -> Text(stringResource(R.string.loading), color = Site.colours.muted)
                        else -> Form(state, fields, model)
                    }
                }
            }
            StatusBarCover(page, Site.colours.page)
        }
    }
}

@Composable
private fun Form(state: UniverseFormState, fields: UniverseWriting, model: UniverseFormViewModel) {
    (val universe, val isOpen, val cover, val largestPicture, val busy, val saveProblem, val note) = state
    val current = universe?.coverImageUrl.orEmpty()
    val length = textLength(fields.overview.draft.text)
    var deleting by rememberSaveable { mutableStateOf(false) }

    if (universe == null) {
        Text(stringResource(R.string.world_universe_intro))
    }
    SiteField(
        label = stringResource(if (universe == null) R.string.world_name_required else R.string.world_name),
        state = fields.name,
        limit = InputTransformation.maxLengthReject(UNIVERSE_NAME_LENGTH),
    )
    if (universe != null) {
        SiteField(stringResource(R.string.world_tagline), fields.tagline, limit = InputTransformation.maxLengthReject(TAGLINE_LENGTH))
        Hint(stringResource(R.string.world_tagline_hint))
    }
    TextEditor(
        label = stringResource(R.string.world_overview),
        editor = fields.overview,
        hint = stringResource(if (universe == null) R.string.world_overview_hint_new else R.string.world_overview_hint),
        below = {
            Text(
                text = stringResource(R.string.world_characters_used, counted(length), counted(OVERVIEW_LENGTH)),
                color = if (length > OVERVIEW_LENGTH) Site.colours.danger else Site.colours.muted,
            )
        },
    )
    if (universe != null) {
        SiteCheckbox(
            label = stringResource(R.string.world_universe_open),
            checked = isOpen,
            onChange = model::open,
            hint = stringResource(R.string.world_universe_open_hint),
        )
    }
    CoverPicker(
        current = current,
        caption = fields.caption.text.toString(),
        pick = cover,
        largest = largestPicture,
        onSave = stringResource(if (universe == null) R.string.world_cover_when_created else R.string.world_cover_when_saved),
        onPick = model::pickCover,
        onRemove = { model.setCover(CoverChoice.Remove) },
        onKeep = { model.setCover(CoverChoice.Keep) },
    )
    if (showsCover(cover.cover, current)) {
        SiteField(stringResource(R.string.world_caption), fields.caption)
        Hint(stringResource(R.string.world_caption_hint))
    }
    if (saveProblem != null) {
        Text(textOf(saveProblem), color = Site.colours.danger)
    }
    if (note != null) {
        Text(textOf(note))
    }
    SiteButton(
        text = stringResource(
            when {
                busy -> R.string.saving
                universe == null -> R.string.world_create_universe
                else -> R.string.save
            },
        ),
        onClick = model::save,
        enabled = !busy && fields.name.text.isNotBlank() && length <= OVERVIEW_LENGTH,
    )
    if (universe != null) {
        SiteButton(stringResource(R.string.world_delete_universe), { deleting = true }, primary = false, small = true, enabled = !busy)
    }

    if (deleting && universe != null) {
        ConfirmDialog(
            text = stringResource(R.string.world_delete_universe_question, universe.name),
            yes = stringResource(R.string.world_delete_universe),
            no = stringResource(R.string.keep_it),
            onYes = {
                deleting = false
                model.delete()
            },
            onNo = { deleting = false },
        )
    }
}
