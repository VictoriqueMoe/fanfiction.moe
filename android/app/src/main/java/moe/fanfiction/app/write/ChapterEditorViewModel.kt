package moe.fanfiction.app.write

import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlin.math.roundToInt
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.ChapterEditorRoute
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.editor.Block
import moe.fanfiction.app.editor.ChapterText
import moe.fanfiction.app.editor.EditorState
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.draftOf
import moe.fanfiction.app.editor.pictures
import moe.fanfiction.app.editor.toHtml
import moe.fanfiction.app.editor.withPicture
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterSaveDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.settings.SettingsRepository
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.typingPause
import moe.fanfiction.app.ui.words

private const val KILOBYTE = 1024f
private const val UNLISTED = "unlisted"

@Serializable
data class KeptChapter(
    val version: String = "",
    val title: String = "",
    val body: String = "",
    val notesBefore: String = "",
    val notesAfter: String = "",
)

sealed interface ChapterDone {
    data class Opened(val number: Int) : ChapterDone

    data object Deleted : ChapterDone
}

data class ChapterEditorState(
    val loaded: Boolean = false,
    val problem: Throwable? = null,
    val denied: Boolean = false,
    val story: StoryDetailDto? = null,
    val chapter: ChapterDto? = null,
    val mine: Boolean = false,
    val bytes: Int = 0,
    val hasWords: Boolean = false,
    val changed: Boolean = false,
    val kept: Words? = null,
    val offered: Boolean = false,
    val notKept: Boolean = false,
    val removed: Words? = null,
    val showAsUpdate: Boolean = false,
    val busy: Boolean = false,
    val saveProblem: Words? = null,
    val done: ChapterDone? = null,
)

@Stable
class ChapterWriting(val title: TextFieldState, val before: EditorState, val text: ChapterText, val after: EditorState)

fun chapterKey(storyId: String, chapterId: String?): String = "chapter-$storyId-${chapterId ?: "new"}"

fun chapterHeading(story: StoryDetailDto, chapter: ChapterDto?): Words =
    if (chapter == null) words(R.string.write_chapter_numbered, story.chapterCount + 1) else words(R.string.write_edit_chapter, chapter.chapterNumber)

fun sizeLine(bytes: Int): Words = words(R.string.write_size_used, counted((bytes / KILOBYTE).roundToInt()), counted(CHAPTER_BYTES / KILOBYTE.toInt()))

fun offersUpdate(story: StoryDetailDto, chapter: ChapterDto?): Boolean = chapter != null && story.status != DRAFT && story.visibility != UNLISTED

fun mayWrite(story: StoryDetailDto, editing: Boolean): Boolean = if (editing) story.canEdit else story.canAddChapter

fun canSave(state: ChapterEditorState): Boolean = state.hasWords && state.bytes <= CHAPTER_BYTES && !state.busy

fun hasWords(html: String): Boolean = wordsOf(html).isNotEmpty()

fun withoutLost(html: String, kept: List<String>): Pair<String, Int> {
    val draft = draftOf(html, rich = true)
    val lost = draft.pictures().filter { it.second.block == Block.Picture && it.second.address !in kept }
    val marked = lost.fold(draft) { now, [index, style] -> now.withPicture(index, style.copy(block = Block.Waiting, address = "")) }

    return (if (lost.isEmpty()) html else marked.toHtml()) to lost.size
}

fun removedWords(lost: Int): Words = pluralWords(R.plurals.write_pictures_removed, lost)

@OptIn(FlowPreview::class)
@HiltViewModel
class ChapterEditorViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val write: WriteRepository,
    private val stories: StoryRepository,
    private val site: SiteRepository,
    private val account: AccountRepository,
    private val settings: SettingsRepository,
    unsaved: UnsavedStore,
    private val pictures: PictureFiles,
) : ViewModel() {
    private val route = saved.toRoute<ChapterEditorRoute>()
    private val _state = MutableStateFlow(ChapterEditorState())
    private val kept = KeptWriting(unsaved, KeptChapter.serializer(), ::key)
    private var mode = ""
    private var untouched: KeptChapter? = null
    private var loading: Job? = null

    val storyId = route.storyId
    val look = settings.settings
    val state: StateFlow<ChapterEditorState> = _state
    var writing by mutableStateOf<ChapterWriting?>(null)
        private set

    init {
        load()
        viewModelScope.launch {
            snapshotFlow { writing?.let { listOf(it.title.text, it.before.input.text, it.text.stamp, it.after.input.text) } }
                .drop(1)
                .debounce(typingPause)
                .collectLatest { measure() }
        }
        viewModelScope.launch {
            account.memberId.drop(1).collect { load() }
        }
    }

    private fun key(): String = chapterKey(storyId, _state.value.chapter?.id)

    fun load() {
        _state.update { it.copy(problem = null) }

        loading?.cancel()
        loading = viewModelScope.launch {
            val member = account.known().getOrNull() as? Account.Member
            val found = if (member == null) Result.failure(ApiError.SignedOut()) else stories.story(storyId)
            val story = found.getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }

            if (!mayWrite(story, editing = route.number > 0)) {
                _state.update { it.copy(denied = true) }
                return@launch
            }

            val chapter = if (route.number > 0) {
                stories.chapterFromSite(storyId, route.number).getOrElse { problem ->
                    _state.update { it.copy(problem = problem) }
                    return@launch
                }
            } else {
                null
            }

            if (site.info.value == null) {
                site.refresh()
            }

            mode = settings.settings.first().editorMode
            _state.update { it.copy(story = story, chapter = chapter, mine = story.author?.id == member?.user?.id) }

            val offer = kept.read()

            show(KeptChapter(title = chapter?.title.orEmpty(), body = chapter?.body.orEmpty(), notesBefore = chapter?.notesBefore.orEmpty(), notesAfter = chapter?.notesAfter.orEmpty()))
            untouched = written()
            _state.update {
                it.copy(
                    loaded = true,
                    hasWords = hasWords(chapter?.body.orEmpty()),
                    bytes = chapter?.body.orEmpty().toByteArray().size,
                    kept = offer?.let { offered -> keptWords(offered, offered.writing?.version != story.editedAt, words(R.string.write_what_chapter)) },
                    offered = offer?.writing != null,
                )
            }
        }
    }

    private fun show(chapter: KeptChapter) {
        (val title, val body, val notesBefore, val notesAfter) = chapter

        writing = ChapterWriting(
            title = TextFieldState(title),
            before = EditorState(notesBefore),
            text = ChapterText(body, mode, { site.info.value?.maxImageSize ?: 0 }, pictures::describe, write::uploadPicture),
            after = EditorState(notesAfter),
        )
    }

    private fun written(): KeptChapter? = writing?.let { KeptChapter("", it.title.text.toString(), it.text.html, it.before.html, it.after.html) }

    private suspend fun measure() {
        val now = written() ?: return
        val changed = now != untouched

        _state.update { it.copy(bytes = now.body.toByteArray().size, hasWords = hasWords(now.body), changed = changed, saveProblem = null) }

        val failed = kept.keep(now.copy(version = _state.value.story?.editedAt.orEmpty()), changed)

        _state.update { it.copy(notKept = failed) }
    }

    fun carryOn() {
        val writing = kept.carryOn() ?: return

        _state.update { it.copy(kept = null, offered = false) }

        viewModelScope.launch {
            val addresses = draftOf(writing.body, rich = true).pictures().filter { it.second.block == Block.Picture }.map { it.second.address }
            val still = if (addresses.isEmpty() || !_state.value.mine) addresses else write.keptPictures(addresses).getOrDefault(addresses)
            val [body, lost] = withoutLost(writing.body, still)

            show(writing.copy(body = body))
            _state.update { it.copy(removed = removedWords(lost).takeIf { lost > 0 }) }
        }
    }

    fun discard() {
        _state.update { it.copy(kept = null, offered = false) }
        viewModelScope.launch {
            kept.clear()
            measure()
        }
    }

    fun modeChosen(chosen: String) {
        mode = chosen
        viewModelScope.launch { settings.change(SettingsDto(editorMode = chosen)) }
    }

    fun showAsUpdate(on: Boolean) {
        _state.update { it.copy(showAsUpdate = on) }
    }

    fun save() {
        val now = writing ?: return
        (val story, val chapter, val showAsUpdate) = _state.value
        val body = now.text.html

        if (story == null || _state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, saveProblem = null, bytes = body.toByteArray().size, hasWords = hasWords(body)) }

        if (!canSave(_state.value.copy(busy = false))) {
            _state.update { it.copy(busy = false) }
            return
        }

        viewModelScope.launch {
            val sent = ChapterSaveDto(
                title = now.title.text.toString(),
                body = body,
                notesBefore = now.before.html.trim(),
                notesAfter = now.after.html.trim(),
                showAsUpdate = showAsUpdate.takeIf { chapter != null },
            )
            val answer = if (chapter == null) write.addChapter(story.id, sent) else write.saveChapter(story.id, chapter.id, sent)

            answer
                .onSuccess {
                    kept.clear()
                    _state.update { it.copy(busy = false, done = ChapterDone.Opened(chapter?.chapterNumber ?: (story.chapterCount + 1))) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.write_chapter_not_saved))) } }
        }
    }

    fun delete() {
        (val story, val chapter, val busy) = _state.value

        if (story == null || chapter == null || busy) {
            return
        }

        _state.update { it.copy(busy = true, saveProblem = null) }

        viewModelScope.launch {
            write.deleteChapter(story.id, chapter.id)
                .onSuccess {
                    kept.clear()
                    _state.update { it.copy(busy = false, done = ChapterDone.Deleted) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.write_chapter_not_deleted))) } }
        }
    }
}
