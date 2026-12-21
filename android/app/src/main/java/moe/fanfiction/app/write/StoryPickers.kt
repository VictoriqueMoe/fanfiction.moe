package moe.fanfiction.app.write

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.TagDto
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

const val ENOUGH_TO_SEARCH = 2
const val FROM_UNIVERSE = "universe"

private const val TITLE = "title"
private const val CONFLICT = 409

data class FandomHit(val key: String, val name: String, val hint: Words, val pick: PickedCategory, val title: Pair<String, String>? = null, val link: Boolean = false)

data class PickersState(
    val fandoms: List<FandomHit> = emptyList(),
    val adding: String? = null,
    val fandomProblem: Words? = null,
    val lookalikes: List<FandomHit> = emptyList(),
    val exists: FandomDto? = null,
    val checkProblem: Words? = null,
    val checking: Boolean = false,
    val characters: List<String>? = null,
    val tags: List<TagDto> = emptyList(),
    val stories: List<SearchResultDto> = emptyList(),
)

fun typeWords(fandom: FandomDto, kinds: List<FandomKindDto>): Words = when {
    fandom.kind == UNIVERSE && fandom.owner != null -> words(R.string.write_universe_by, writerName(fandom.owner))
    fandom.kind == UNIVERSE -> words(R.string.write_universe)
    else -> kinds.firstOrNull { it.slug == fandom.mediaType }?.name?.let(::Said) ?: words(R.string.write_fandom)
}

fun pickOf(fandom: FandomDto) = PickedCategory(
    id = fandom.id,
    name = fandom.name,
    kind = fandom.kind,
    mediaType = fandom.mediaType,
    owner = fandom.owner?.username,
    isNew = fandom.status == "unreviewed",
)

fun writtenHit(fandom: FandomDto, kinds: List<FandomKindDto>) =
    FandomHit(fandom.id, fandom.name, words(R.string.write_written_here, typeWords(fandom, kinds)), pickOf(fandom), link = fandom.kind == MEDIA)

fun listedTitle(id: String): Pair<String, String>? {
    val cut = id.indexOf(':')

    return if (cut <= 0) null else id.substring(0, cut) to id.substring(cut + 1)
}

fun searchHit(result: SearchResultDto): FandomHit {
    (val type, val id, val parentTitle, val parentId, val title, val author, val storyCount, val hiddenCount) = result
    val universe = type == FROM_UNIVERSE
    val kind = if (universe) words(R.string.write_universe_by, writerName(author)) else parentTitle?.let(::Said) ?: words(R.string.write_fandom)
    val hint = if (type == TITLE) {
        words(R.string.write_nobody_written_yet, parentTitle?.let(::Said) ?: words(R.string.write_listed))
    } else {
        words(R.string.write_kind_and_stories, kind, shownAndHidden(pluralWords(R.plurals.stories, storyCount), hiddenCount))
    }
    val pick = PickedCategory(id, title, if (universe) UNIVERSE else MEDIA, parentId.takeIf { !universe }, author.username.takeIf { universe })

    return FandomHit(id, title, hint, pick, title = listedTitle(id).takeIf { type == TITLE }, link = type == "fandom")
}

fun pickedCharacter(member: CastMemberDto) = PickedCharacter(
    id = member.id,
    name = member.name,
    isOriginal = member.isOriginal,
    fanMade = member.fanMade,
    categoryId = member.categoryId.orEmpty(),
)

fun castHint(member: CastMemberDto, homes: List<PickedCategory>): Words {
    val home = homes.firstOrNull { it.id == member.categoryId }?.name.orEmpty()

    return when {
        member.isOriginal && member.owner != null -> Joined(listOfNotNull(words(R.string.write_oc_by, member.owner.username), Said(home).takeIf { home.isNotEmpty() }), ", ")
        member.fanMade -> Joined(listOfNotNull(words(R.string.write_fan_made), Said(home).takeIf { home.isNotEmpty() }), ", ")
        else -> Said(home)
    }
}

fun castFor(cast: List<CastMemberDto>, chosen: List<PickedCharacter>, memberId: String?, typed: String, found: List<String>?): List<CastMemberDto> {
    val free = cast.filter { member -> chosen.none { it.id == member.id } }
    val shown = when {
        typed.length < ENOUGH_TO_SEARCH -> free
        found != null -> free.filter { it.id in found }
        else -> free.filter { it.name.contains(typed, ignoreCase = true) }
    }

    return shown.sortedByDescending { it.isOriginal && it.owner?.id == memberId }
}

@HiltViewModel
class StoryPickersViewModel @Inject constructor(private val write: WriteRepository) : ViewModel() {
    private val _state = MutableStateFlow(PickersState())
    private val _picked = MutableSharedFlow<PickedCategory>()
    private var searching: Job? = null

    val state: StateFlow<PickersState> = _state
    val picked: SharedFlow<PickedCategory> = _picked

    fun fandoms(text: String, from: String, kinds: List<FandomKindDto>) {
        searching?.cancel()
        searching = viewModelScope.launch {
            val universes = from == FROM_UNIVERSE
            val hits = if (text.length < ENOUGH_TO_SEARCH) {
                write.writtenIn().getOrDefault(emptyList())
                    .filter { if (universes) it.kind == UNIVERSE else it.kind == MEDIA && it.mediaType == from }
                    .map { writtenHit(it, kinds) }
            } else {
                write.search(text, if (universes) FROM_UNIVERSE else "fandom,$TITLE", from.takeIf { !universes }).getOrDefault(emptyList()).map(::searchHit)
            }

            _state.update { it.copy(fandoms = hits) }
        }
    }

    fun pick(hit: FandomHit) {
        (val name, val pick, val title, val link) = hit

        if (title == null && !link) {
            viewModelScope.launch { _picked.emit(pick) }
            return
        }

        _state.update { it.copy(adding = name, fandomProblem = null) }

        viewModelScope.launch {
            val [kind, externalId] = title ?: ("" to "")
            val fandom = if (title != null) write.fandomOfTitle(kind, externalId) else write.linkToTitle(pick.id)

            fandom
                .onSuccess {
                    _state.update { now -> now.copy(adding = null) }
                    _picked.emit(pickOf(it))
                }
                .onFailure { _state.update { now -> now.copy(adding = null, fandomProblem = words(R.string.write_fandom_not_added)) } }
        }
    }

    fun lookalikes(name: String) {
        searching?.cancel()
        searching = viewModelScope.launch {
            val hits = if (name.length < ENOUGH_TO_SEARCH) emptyList() else write.search(name, "fandom,$TITLE").getOrDefault(emptyList()).map(::searchHit)

            _state.update { it.copy(lookalikes = hits) }
        }
    }

    fun addFandom(name: String, mediaType: String, differentWork: Boolean) {
        if (_state.value.checking) {
            return
        }

        _state.update { it.copy(checking = true, checkProblem = null) }

        viewModelScope.launch {
            write.checkFandom(name.trim(), mediaType, differentWork)
                .onSuccess { check ->
                    _state.update { it.copy(checking = false, exists = (check as? FandomCheck.Exists)?.fandom) }
                    if (check == FandomCheck.Free) {
                        _picked.emit(newFandom(name.trim(), mediaType, differentWork))
                    }
                }
                .onFailure { problem ->
                    val checkProblem = if (problem is ApiError.Other && problem.status == CONFLICT) {
                        words(R.string.write_fandom_exists)
                    } else {
                        formProblem(problem, words(R.string.write_fandom_could_not_be_added))
                    }

                    _state.update { it.copy(checking = false, checkProblem = checkProblem) }
                }
        }
    }

    fun useExisting() {
        val fandom = _state.value.exists ?: return

        _state.update { it.copy(exists = null) }
        viewModelScope.launch { _picked.emit(pickOf(fandom)) }
    }

    fun stopAdding() {
        _state.update { it.copy(exists = null, checkProblem = null, lookalikes = emptyList()) }
    }

    fun renamed() {
        _state.update { it.copy(exists = null, checkProblem = null, fandomProblem = null) }
    }

    fun closed() {
        searching?.cancel()
        _state.update { it.copy(fandoms = emptyList(), characters = null, tags = emptyList(), stories = emptyList(), fandomProblem = null) }
    }

    fun characters(text: String, homes: List<String>) {
        searching?.cancel()
        searching = viewModelScope.launch {
            val found = if (text.length < ENOUGH_TO_SEARCH || homes.isEmpty()) {
                null
            } else {
                write.search(text, "character", homes.joinToString(",")).getOrNull()?.map { it.id }
            }

            _state.update { it.copy(characters = found) }
        }
    }

    fun tags(text: String) {
        searching?.cancel()
        searching = viewModelScope.launch {
            val found = if (text.isBlank()) emptyList() else write.tags(text).getOrDefault(emptyList())

            _state.update { it.copy(tags = found) }
        }
    }

    fun stories(text: String, without: List<String>) {
        searching?.cancel()
        searching = viewModelScope.launch {
            val found = if (text.length < ENOUGH_TO_SEARCH) emptyList() else write.search(text, "fanfic").getOrDefault(emptyList())

            _state.update { it.copy(stories = found.filterNot { story -> story.id in without }) }
        }
    }
}
