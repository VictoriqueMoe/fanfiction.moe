package moe.fanfiction.app.world

import android.net.Uri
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
import moe.fanfiction.app.CharacterEditRoute
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.editor.EditorState
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.fitting
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.CharacterSaveDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.RelatedDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.typingPause
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.KeptWriting
import moe.fanfiction.app.write.UNIVERSE
import moe.fanfiction.app.write.UnsavedStore
import moe.fanfiction.app.write.WriteRepository
import moe.fanfiction.app.write.keptWords

const val CHARACTER_NAME_LENGTH = 100
const val DESCRIPTION_LENGTH = 500
const val LABEL_LENGTH = 60
const val MOST_RELATIONSHIPS = 50

private const val OUTGOING = "to"

@Serializable
data class RelationRow(val key: Int, val label: String = "", val relatedId: String = "", val name: String = "")

@Serializable
data class KeptCharacter(
    val name: String = "",
    val description: String = "",
    val backstory: String = "",
    val isOpen: Boolean = false,
    val rows: List<RelationRow> = emptyList(),
)

data class CharacterEditState(
    val loaded: Boolean = false,
    val problem: Throwable? = null,
    val denied: Boolean = false,
    val character: CharacterProfileDto? = null,
    val fandom: FandomDto? = null,
    val mine: Boolean = false,
    val others: List<CastMemberDto> = emptyList(),
    val rows: List<RelationRow> = emptyList(),
    val isOpen: Boolean = false,
    val picture: String = "",
    val pictureNote: Words? = null,
    val pictureProblem: Words? = null,
    val uploading: Boolean = false,
    val changed: Boolean = false,
    val kept: Words? = null,
    val offered: Boolean = false,
    val restores: Int = 0,
    val notKept: Boolean = false,
    val busy: Boolean = false,
    val saveProblem: Words? = null,
    val saved: Boolean = false,
    val deleted: Boolean = false,
    val after: Destination? = null,
)

@Stable
class CharacterWriting(val name: TextFieldState, val description: EditorState, val backstory: EditorState)

fun characterKey(id: String): String = "character-$id"

fun outgoing(character: CharacterProfileDto): List<RelationRow> =
    character.relationships.filter { it.direction == OUTGOING }.mapIndexed { index, relation -> RelationRow(index, relation.label, relation.id, relation.name) }

fun relatedOf(rows: List<RelationRow>): List<RelatedDto> =
    rows.filter { it.relatedId.isNotEmpty() && it.label.isNotBlank() }.map { RelatedDto(it.relatedId, it.label.trim()) }

fun afterDeleting(character: CharacterProfileDto, fandom: FandomDto?): Destination? = when {
    fandom != null && fandom.kind == UNIVERSE -> Destination.Universe(fandom.id, UniverseTab.Characters.address)
    fandom != null -> Destination.Cast(fandom.id)
    else -> character.owner?.let { Destination.Profile(it.username) }
}

@OptIn(FlowPreview::class)
@HiltViewModel
class CharacterEditViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val world: WorldRepository,
    private val writing: WorldWriting,
    private val write: WriteRepository,
    private val site: SiteRepository,
    private val account: AccountRepository,
    unsaved: UnsavedStore,
    private val pictures: PictureFiles,
) : ViewModel() {
    private val _state = MutableStateFlow(CharacterEditState())
    private var untouched: KeptCharacter? = null

    val id = saved.toRoute<CharacterEditRoute>().id
    val state: StateFlow<CharacterEditState> = _state
    var fields by mutableStateOf<CharacterWriting?>(null)
        private set

    private val kept = KeptWriting(unsaved, KeptCharacter.serializer()) { characterKey(id) }

    init {
        load()
        viewModelScope.launch {
            snapshotFlow { fields?.let { listOf(it.name.text, it.description.input.text, it.backstory.draft) } }
                .drop(1)
                .debounce(typingPause)
                .collectLatest { keep() }
        }
        viewModelScope.launch {
            account.memberId.drop(1).collect { load() }
        }
    }

    fun load() {
        _state.update { it.copy(problem = null) }

        viewModelScope.launch {
            val member = account.known().getOrNull() as? Account.Member
            val found = if (member == null) Result.failure(ApiError.SignedOut()) else world.character(id)
            val character = found.getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }

            if (!character.canEdit) {
                _state.update { it.copy(denied = true) }
                return@launch
            }

            val fandom = character.categoryId?.let { write.fandom(it).getOrNull() }
            val cast = if (character.categoryId == null) write.ownCharacters() else write.cast(listOf(character.categoryId))
            val others = cast.getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }
            val offer = kept.read()

            if (site.info.value == null) {
                site.refresh()
            }

            show(KeptCharacter(character.name, character.description, character.backstory, character.isOpen, outgoing(character)))
            untouched = written()
            _state.update {
                it.copy(
                    loaded = true,
                    character = character,
                    fandom = fandom,
                    mine = character.owner?.id == member?.user?.id,
                    others = others.filter { other -> other.id != character.id },
                    picture = character.imageUrl,
                    kept = offer?.let { offered -> keptWords(offered, changedSince = false, what = words(R.string.write_what_profile)) },
                    offered = offer?.writing != null,
                )
            }
        }
    }

    private fun show(character: KeptCharacter) {
        (val name, val description, val backstory, val isOpen, val rows) = character

        fields = CharacterWriting(TextFieldState(name), EditorState(description), EditorState(backstory, rich = true))
        _state.update { it.copy(rows = rows, isOpen = isOpen) }
    }

    private fun written(): KeptCharacter? = fields?.let {
        KeptCharacter(it.name.text.toString(), it.description.html, it.backstory.html, _state.value.isOpen, _state.value.rows)
    }

    private suspend fun keep() {
        val now = written() ?: return
        val changed = now != untouched
        val failed = kept.keep(now, changed)

        _state.update { it.copy(changed = changed, notKept = failed, saveProblem = null) }
    }

    private fun edited(edit: CharacterEditState.() -> CharacterEditState) {
        _state.update(edit)
        viewModelScope.launch { keep() }
    }

    fun carryOn() {
        val writing = kept.carryOn() ?: return

        show(writing)
        _state.update { it.copy(kept = null, offered = false, changed = true, restores = it.restores + 1) }
    }

    fun discard() {
        _state.update { it.copy(kept = null, offered = false) }
        viewModelScope.launch {
            kept.clear()
            keep()
        }
    }

    fun open(on: Boolean) {
        edited { copy(isOpen = on) }
    }

    fun addRow() {
        edited { copy(rows = rows + RelationRow((rows.maxOfOrNull { it.key } ?: 0) + 1)) }
    }

    fun changeRow(key: Int, edit: RelationRow.() -> RelationRow) {
        edited {
            copy(
                rows = rows.map { row ->
                    if (row.key == key) {
                        row.edit()
                    } else {
                        row
                    }
                },
            )
        }
    }

    fun removeRow(key: Int) {
        edited { copy(rows = rows.filter { it.key != key }) }
    }

    fun pickPicture(address: Uri) {
        val largest = site.info.value?.maxImageSize?.takeIf { it > 0 } ?: Long.MAX_VALUE
        (val pictures, val refusals) = fitting(emptyList(), listOf(pictures.describe(address)), most = 1, largest = largest)
        val picture = pictures.firstOrNull()

        if (picture == null || _state.value.uploading) {
            _state.update { it.copy(pictureProblem = refusals.firstOrNull(), pictureNote = null) }
            return
        }

        _state.update { it.copy(uploading = true, pictureProblem = null, pictureNote = null) }

        viewModelScope.launch {
            writing.characterPicture(id, _state.value.character?.categoryId, picture)
                .onSuccess { url -> _state.update { it.copy(uploading = false, picture = url, pictureNote = words(R.string.world_picture_saved)) } }
                .onFailure { problem -> _state.update { it.copy(uploading = false, pictureProblem = formProblem(problem, words(R.string.world_picture_not_uploaded))) } }
        }
    }

    fun save() {
        (val name, val description, val backstory, val isOpen, val rows) = written() ?: return

        if (_state.value.busy || name.isBlank()) {
            return
        }

        _state.update { it.copy(busy = true, saveProblem = null) }

        viewModelScope.launch {
            val profile = writing.saveCharacter(id, _state.value.character?.categoryId, CharacterSaveDto(name.trim(), description, backstory, isOpen))
            val answer = if (profile.isSuccess) writing.saveRelationships(id, relatedOf(rows)) else profile

            answer
                .onSuccess {
                    kept.clear()
                    _state.update { it.copy(busy = false, saved = true) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.world_profile_not_saved))) } }
        }
    }

    fun delete() {
        (val character, val fandom, val busy) = _state.value

        if (character == null || busy) {
            return
        }

        _state.update { it.copy(busy = true, saveProblem = null) }

        viewModelScope.launch {
            writing.deleteCharacter(id, character.categoryId)
                .onSuccess {
                    kept.clear()
                    _state.update { it.copy(busy = false, deleted = true, after = afterDeleting(character, fandom)) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.world_character_not_deleted, character.name))) } }
        }
    }
}
