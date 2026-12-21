package moe.fanfiction.app.write

import android.net.Uri
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import java.util.Locale
import javax.inject.Inject
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.StoryFormRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import kotlinx.coroutines.flow.first
import moe.fanfiction.app.editor.Block
import moe.fanfiction.app.editor.ChapterText
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.draftOf
import moe.fanfiction.app.editor.pictures
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.settings.SettingsRepository
import moe.fanfiction.app.world.WorldWriting
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.typingPause
import moe.fanfiction.app.ui.words

private const val FALLBACK_LANGUAGE = "en"
private const val LOADING = "loading"
private const val CHARACTERS_READY = "characters_ready"

data class StoryFormState(
    val loaded: Boolean = false,
    val problem: Throwable? = null,
    val story: StoryDetailDto? = null,
    val form: StoryForm = StoryForm(),
    val mine: Boolean = true,
    val memberId: String? = null,
    val kinds: List<FandomKindDto> = emptyList(),
    val genres: List<String> = emptyList(),
    val languages: List<LanguageDto> = emptyList(),
    val universes: List<FandomDto> = emptyList(),
    val cast: List<CastMemberDto> = emptyList(),
    val arriving: List<String> = emptyList(),
    val pending: List<String> = emptyList(),
    val moved: Words? = null,
    val cover: CoverChoice = CoverChoice.Keep,
    val coverProblem: Words? = null,
    val largestPicture: Long = 0,
    val kept: Words? = null,
    val restored: Int = 0,
    val notKept: Boolean = false,
    val saving: Boolean = false,
    val saveProblem: Words? = null,
    val saved: Saved? = null,
    val denied: Boolean = false,
    val arrived: Words? = null,
    val removed: Words? = null,
    val offered: Boolean = false,
) {
    val creating: Boolean
        get() = story == null

    val draft: Boolean
        get() = story == null || story.status == DRAFT
}

fun defaultLanguage(chosen: String, phone: String, known: List<String>): String = when {
    chosen.isNotEmpty() -> chosen
    phone in known -> phone
    else -> FALLBACK_LANGUAGE
}

fun presetFor(fandom: FandomDto, memberId: String?): StoryForm {
    (val id, val name, val kind, val mediaType, val status, val owner) = fandom
    val picked = PickedCategory(id, name, kind, mediaType, owner?.username, isNew = status == "unreviewed")

    return if (kind == UNIVERSE && memberId != null && owner?.id == memberId) {
        StoryForm(kind = ORIGINAL, universe = picked)
    } else {
        StoryForm(categories = listOf(picked))
    }
}

@Serializable
data class KeptStory(val version: String = "", val form: StoryForm = StoryForm())

fun arrivedWords(names: List<String>, here: Int): Words =
    words(R.string.write_characters_arrived, allOf(names), pluralWords(R.plurals.characters, here))

@OptIn(FlowPreview::class)
@HiltViewModel
class StoryFormViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val write: WriteRepository,
    private val stories: StoryRepository,
    private val site: SiteRepository,
    private val account: AccountRepository,
    unsaved: UnsavedStore,
    private val pictures: PictureFiles,
    private val settings: SettingsRepository,
    live: LiveConnection,
    world: WorldWriting,
) : ViewModel() {
    private val route = saved.toRoute<StoryFormRoute>()
    private val _state = MutableStateFlow(StoryFormState())
    private val kept = KeptWriting(unsaved, KeptStory.serializer(), ::key)
    private var touched = false
    private var mode = ""
    private var loading: Job? = null

    val storyId = route.storyId
    val look = settings.settings
    val state: StateFlow<StoryFormState> = _state
    var text by mutableStateOf<ChapterText?>(null)
        private set

    init {
        load()
        viewModelScope.launch {
            snapshotFlow { text?.stamp }.drop(1).debounce(typingPause).collect {
                val body = text?.html.orEmpty()

                if (body != _state.value.form.body) {
                    change { copy(body = body) }
                }
            }
        }
        viewModelScope.launch {
            _state.map { homesOf(it.form).map { home -> home.id } to it.form.kind }.distinctUntilChanged().collect { loadCast() }
        }
        viewModelScope.launch {
            _state.map { it.form }.distinctUntilChanged().drop(1).debounce(typingPause).collect { form ->
                if (touched) {
                    val failed = kept.keep(KeptStory(_state.value.story?.editedAt.orEmpty(), form), changed = true)

                    _state.update { it.copy(notKept = failed) }
                }
            }
        }
        viewModelScope.launch {
            live.fandomCharacters.collect { fandomId ->
                if (homesOf(_state.value.form).any { it.id == fandomId }) {
                    loadCast()
                }
            }
        }
        viewModelScope.launch {
            live.notifications.collect { note ->
                if (note.type == CHARACTERS_READY && _state.value.arriving.isNotEmpty()) {
                    loadCast()
                }
            }
        }
        viewModelScope.launch {
            account.memberId.drop(1).collect { load() }
        }
        viewModelScope.launch {
            world.changed.collect {
                write.universes().onSuccess { universes -> _state.update { it.copy(universes = universes) } }
            }
        }
    }

    private fun key(): String = _state.value.story?.id?.let(::storyKey) ?: if (route.storyId.isEmpty()) NEW_STORY else storyKey(route.storyId)

    fun load() {
        _state.update { it.copy(problem = null) }

        loading?.cancel()
        loading = viewModelScope.launch {
            val member = (account.known().getOrNull() as? Account.Member)?.user
            val loaded = when {
                member == null -> Result.failure(ApiError.SignedOut())
                route.storyId.isEmpty() -> Result.success(null)
                else -> stories.story(route.storyId)
            }
            val story = loaded.getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }

            if (story != null && !story.canEdit) {
                _state.update { it.copy(denied = true) }
                return@launch
            }

            val lists = lists(story).getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }
            val preset = route.categoryId.takeIf { it.isNotEmpty() && story == null }?.let { write.fandom(it).getOrNull() }
            val start = when {
                story != null -> formOf(story)
                preset != null -> presetFor(preset, member?.id)
                else -> StoryForm()
            }
            val language = defaultLanguage(member?.private?.defaultLanguage.orEmpty(), Locale.getDefault().language, lists.languages.map { it.code })
            val info = site.info.value ?: site.refresh().getOrNull()
            val offer = kept.read()

            mode = settings.settings.first().editorMode
            if (story == null) {
                write(start.body)
            }

            _state.update {
                lists.copy(
                    loaded = true,
                    restored = it.restored + 1,
                    story = story,
                    form = if (story == null) start.copy(language = language) else start,
                    mine = story == null || story.author?.id == member?.id,
                    memberId = member?.id,
                    largestPicture = info?.maxImageSize ?: 0,
                    kept = offer?.let { offered -> keptWords(offered, story != null && offered.writing?.version != story.editedAt, words(R.string.write_what_story)) },
                    offered = offer?.writing != null,
                )
            }
        }
    }

    private suspend fun lists(story: StoryDetailDto?): Result<StoryFormState> {
        val languages = site.languages().getOrElse { return Result.failure(it) }
        val kinds = write.kinds().getOrElse { return Result.failure(it) }
        val genres = write.genres().getOrElse { return Result.failure(it) }
        val universes = write.universes().getOrElse { return Result.failure(it) }
        val pending = if (story == null) emptyList() else write.pendingCharacters(story.id).getOrElse { return Result.failure(it) }

        return Result.success(StoryFormState(languages = languages, kinds = kinds, genres = genres, universes = universes, pending = pending))
    }

    fun change(edit: StoryForm.() -> StoryForm) {
        touched = true
        _state.update { now ->
            val [form, names] = withHomes(now.form, now.form.edit())
            val home = homesOf(form).firstOrNull()?.name.orEmpty()

            now.copy(form = form, moved = if (names.isEmpty()) now.moved else movedWords(names, home), saveProblem = null)
        }
    }

    private fun write(body: String) {
        text = ChapterText(body, mode, { site.info.value?.maxImageSize ?: 0 }, pictures::describe, write::uploadPicture)
    }

    fun modeChosen(chosen: String) {
        mode = chosen
        viewModelScope.launch { settings.change(SettingsDto(editorMode = chosen)) }
    }

    fun carryOn() {
        val form = kept.carryOn()?.form ?: return

        touched = true
        _state.update { it.copy(kept = null, offered = false) }

        viewModelScope.launch {
            val addresses = draftOf(form.body, rich = true).pictures().filter { it.second.block == Block.Picture }.map { it.second.address }
            val still = if (addresses.isEmpty() || !_state.value.creating) addresses else write.keptPictures(addresses).getOrDefault(addresses)
            val [body, lost] = withoutLost(form.body, still)

            if (_state.value.creating) {
                write(body)
            }

            _state.update { it.copy(form = form.copy(body = body), restored = it.restored + 1, removed = removedWords(lost).takeIf { lost > 0 }) }
        }
    }

    fun discard() {
        _state.update { it.copy(kept = null, offered = false) }
        viewModelScope.launch {
            kept.clear()
            if (touched) {
                val failed = kept.keep(KeptStory(_state.value.story?.editedAt.orEmpty(), _state.value.form), changed = true)

                _state.update { it.copy(notKept = failed) }
            }
        }
    }

    fun chooseCover(address: Uri) {
        val picked = pictures.describe(address)

        _state.update {
            (val cover, val problem) = coverPick(CoverPick(it.cover, it.coverProblem), picked, it.largestPicture)

            it.copy(cover = cover, coverProblem = problem)
        }
    }

    fun removeCover() {
        _state.update { it.copy(cover = CoverChoice.Remove, coverProblem = null) }
    }

    fun keepCover() {
        _state.update { it.copy(cover = CoverChoice.Keep, coverProblem = null) }
    }

    fun clearPending() {
        val story = _state.value.story ?: return

        viewModelScope.launch {
            write.clearPendingCharacters(story.id).onSuccess { _state.update { it.copy(pending = emptyList()) } }
        }
    }

    fun submit(status: String) {
        (val story, val cover, val saving) = _state.value
        val form = _state.value.form.copy(body = text?.html ?: _state.value.form.body)

        if (saving) {
            return
        }

        _state.update { it.copy(form = form, saving = true, saveProblem = null) }

        viewModelScope.launch {
            val housed = withUniverse(form).getOrElse { problem ->
                _state.update { it.copy(saving = false, saveProblem = formProblem(problem, words(R.string.write_universe_not_started))) }
                return@launch
            }

            write.save(story?.id, housed, status, cover)
                .onSuccess { done ->
                    kept.clear()
                    touched = false
                    _state.update { it.copy(saving = false, saved = done, story = done.story ?: it.story, cover = CoverChoice.Keep, kept = null, offered = false) }
                }
                .onFailure { problem ->
                    _state.update { it.copy(saving = false, saveProblem = formProblem(problem, words(R.string.write_story_not_saved))) }
                }
        }
    }

    private suspend fun withUniverse(form: StoryForm): Result<StoryForm> {
        if (form.kind != ORIGINAL || form.universe?.id != NEW_UNIVERSE) {
            return Result.success(form)
        }

        return write.startUniverse(universeName(form)).map { started ->
            val housed = form.copy(universe = pickOf(started))

            _state.update { it.copy(form = housed, universes = it.universes + started) }
            housed
        }
    }

    private suspend fun loadCast() {
        val form = _state.value.form
        val homes = characterHomes(form).filterNot(::isNewFandom)
        val cast = when {
            form.kind == NO_FANDOM -> write.ownCharacters()
            homes.isEmpty() -> Result.success(emptyList())
            else -> write.cast(homes.map { it.id })
        }
        val arriving = homes.filter { home -> write.fandom(home.id).getOrNull()?.external == LOADING }.map { it.name }

        _state.update {
            val here = cast.getOrDefault(it.cast)
            val finished = it.arriving.isNotEmpty() && arriving.isEmpty() && homes.isNotEmpty()

            it.copy(cast = here, arriving = arriving, arrived = if (finished) arrivedWords(it.arriving, here.size) else it.arrived.takeIf { arriving.isEmpty() && homes.isNotEmpty() })
        }
    }
}
