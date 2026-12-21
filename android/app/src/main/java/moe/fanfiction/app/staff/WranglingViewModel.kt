package moe.fanfiction.app.staff

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.SimilarDto
import moe.fanfiction.app.net.dto.WaitingCharacterDto
import moe.fanfiction.app.net.dto.WaitingFandomDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.ENOUGH_TO_SEARCH
import moe.fanfiction.app.write.WriteRepository

const val WRANGLED_NAME_LENGTH = 100
const val FANDOMS = "fandoms"
const val CHARACTERS = "characters"

private const val WAITING = "unreviewed"
private const val FILED = "reviewed"
private const val FANDOM = "fandom"

data class WranglingState(
    val list: String = FANDOMS,
    val search: String = "",
    val mediaTypes: List<FandomKindDto> = emptyList(),
    val found: List<SearchResultDto> = emptyList(),
    val findProblem: Boolean = false,
    val cast: List<CastMemberDto> = emptyList(),
    val castFor: String = "",
    val castProblem: Boolean = false,
    val busy: Boolean = false,
    val failed: Pair<String, Words>? = null,
    val done: Int = 0,
)

fun isWaiting(fandom: WaitingFandomDto): Boolean = fandom.status == WAITING

fun stampOf(fandom: WaitingFandomDto): Words = words(if (isWaiting(fandom)) R.string.wrangling_to_review else R.string.wrangling_filed)

fun mediaTypeName(slug: String, types: List<FandomKindDto>): String = types.firstOrNull { it.slug == slug }?.name ?: slug

fun addedWords(createdBy: String, createdAt: String, filed: Boolean): Words = when {
    createdBy.isNotEmpty() -> words(R.string.wrangling_added_by, createdBy, shortDay(createdAt))
    filed -> words(R.string.wrangling_added_on, shortDay(createdAt))
    else -> words(R.string.wrangling_added_by_leaver, shortDay(createdAt))
}

fun fandomWords(fandom: WaitingFandomDto, types: List<FandomKindDto>): Words = Joined(
    listOfNotNull(
        mediaTypeName(fandom.mediaType, types).takeIf { it.isNotEmpty() }?.let { words(R.string.wrangling_sentence, it) },
        addedWords(fandom.createdBy, fandom.createdAt, !isWaiting(fandom)),
        words(R.string.wrangling_sentence, pluralWords(R.plurals.stories, fandom.storyCount)),
    ),
)

fun characterWords(character: WaitingCharacterDto): Words = words(
    R.string.wrangling_character_words,
    character.categoryName,
    addedWords(character.createdBy, character.createdAt, filed = false),
    pluralWords(R.plurals.stories, character.storyCount),
)

fun closeTo(similar: List<SimilarDto>): Words {
    val names = similar.map { it.name }

    return when (names.size) {
        0 -> Said("")
        1 -> words(R.string.wrangling_close_to_one, names.single())
        else -> words(R.string.wrangling_close_to_many, Joined(names.dropLast(1).map(::Said), ", "), names.last())
    }
}

fun failureFor(failed: Pair<String, Words>?, id: String): Words? = failed?.let { [failedId, words] -> words.takeIf { failedId == id } }

fun mergeable(cast: List<CastMemberDto>, characterId: String): List<CastMemberDto> = cast.filter { it.id != characterId && !it.isOriginal }

@HiltViewModel
class WranglingViewModel @Inject constructor(private val wrangling: WranglingRepository, private val write: WriteRepository) : ViewModel() {
    private val _state = MutableStateFlow(WranglingState())
    private val fandomList = PagedList(viewModelScope, WaitingFandomDto::id) { limit, offset -> wrangling.fandoms(_state.value.search, limit, offset) }
    private val characterList = PagedList(viewModelScope, WaitingCharacterDto::id) { limit, offset -> wrangling.characters(_state.value.search, limit, offset) }
    private var finding: Job? = null
    private var casting: Job? = null

    val state: StateFlow<WranglingState> = _state
    val fandoms: StateFlow<PagedState<WaitingFandomDto>> = fandomList.state
    val characters: StateFlow<PagedState<WaitingCharacterDto>> = characterList.state

    init {
        reload()
        viewModelScope.launch {
            write.kinds().onSuccess { types -> _state.update { it.copy(mediaTypes = types) } }
        }
    }

    private fun reload() {
        if (_state.value.list == FANDOMS) {
            fandomList.clear()
            fandomList.load()
        } else {
            characterList.clear()
            characterList.load()
        }
    }

    fun show(list: String) {
        if (list != _state.value.list) {
            _state.update { it.copy(list = list, search = "", failed = null) }
            reload()
        }
    }

    fun look(text: String) {
        if (text != _state.value.search) {
            _state.update { it.copy(search = text) }
            reload()
        }
    }

    fun loadMore() {
        if (_state.value.list == FANDOMS) {
            fandomList.loadMore()
        } else {
            characterList.loadMore()
        }
    }

    fun retry() {
        if (_state.value.list == FANDOMS) {
            fandomList.retry()
        } else {
            characterList.retry()
        }
    }

    fun find(text: String, without: String) {
        finding?.cancel()
        finding = viewModelScope.launch {
            val found = if (text.length < ENOUGH_TO_SEARCH) Result.success(emptyList()) else write.search(text, FANDOM)

            _state.update { it.copy(found = found.getOrDefault(emptyList()).filter { hit -> hit.id != without }, findProblem = found.isFailure) }
        }
    }

    fun forget() {
        finding?.cancel()
        casting?.cancel()
        _state.update { it.copy(found = emptyList(), findProblem = false, cast = emptyList(), castFor = "", castProblem = false, failed = null) }
    }

    fun loadCast(fandomId: String) {
        casting?.cancel()
        _state.update { it.copy(cast = emptyList(), castFor = fandomId, castProblem = false) }
        casting = viewModelScope.launch {
            val cast = write.cast(listOf(fandomId))

            _state.update { it.copy(cast = cast.getOrDefault(emptyList()), castProblem = cast.isFailure) }
        }
    }

    private fun act(id: String, call: suspend () -> Result<Unit>, done: () -> Unit) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, failed = null) }
        viewModelScope.launch {
            call()
                .onSuccess {
                    done()
                    _state.update { it.copy(busy = false, done = it.done + 1) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, failed = id to formProblem(problem, words(R.string.wrangling_failed))) } }
        }
    }

    private fun dropFandom(id: String) {
        fandomList.change { rows -> rows.filter { it.id != id } }
        fandomList.siteListGrew(-1)
    }

    private fun dropCharacter(id: String) {
        characterList.change { rows -> rows.filter { it.id != id } }
        characterList.siteListGrew(-1)
    }

    private fun editFandom(id: String, edit: WaitingFandomDto.() -> WaitingFandomDto) {
        fandomList.change { rows -> rows.map { if (it.id == id) it.edit() else it } }
    }

    private fun editCharacter(id: String, edit: WaitingCharacterDto.() -> WaitingCharacterDto) {
        characterList.change { rows -> rows.map { if (it.id == id) it.edit() else it } }
    }

    fun approveFandom(id: String) {
        act(id, { wrangling.approveFandom(id) }) {
            if (_state.value.search.isEmpty()) {
                dropFandom(id)
            } else {
                editFandom(id) { copy(status = FILED) }
            }
        }
    }

    fun renameFandom(id: String, name: String) {
        val named = name.trim()

        act(id, { wrangling.renameFandom(id, named) }) { editFandom(id) { copy(name = named) } }
    }

    fun setMediaType(id: String, mediaType: String) {
        act(id, { wrangling.setMediaType(id, mediaType) }) { editFandom(id) { copy(mediaType = mediaType) } }
    }

    fun mergeFandom(id: String, into: String) {
        act(id, { wrangling.mergeFandom(id, into) }) { dropFandom(id) }
    }

    fun rejectFandom(id: String, moveTo: String) {
        act(id, { wrangling.rejectFandom(id, moveTo) }) { dropFandom(id) }
    }

    fun approveCharacter(id: String, approval: Approval) {
        act(id, { wrangling.approveCharacter(id, approval) }) { dropCharacter(id) }
    }

    fun renameCharacter(id: String, name: String) {
        val named = name.trim()

        act(id, { wrangling.renameCharacter(id, named) }) { editCharacter(id) { copy(name = named) } }
    }

    fun moveCharacter(id: String, fandomId: String, fandomName: String) {
        act(id, { wrangling.moveCharacter(id, fandomId) }) { editCharacter(id) { copy(categoryId = fandomId, categoryName = fandomName, similar = emptyList()) } }
    }

    fun mergeCharacter(id: String, into: String) {
        act(id, { wrangling.mergeCharacter(id, into) }) { dropCharacter(id) }
    }

    fun rejectCharacter(id: String) {
        act(id, { wrangling.rejectCharacter(id) }) { dropCharacter(id) }
    }
}
