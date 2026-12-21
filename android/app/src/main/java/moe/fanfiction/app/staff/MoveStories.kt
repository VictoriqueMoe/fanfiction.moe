package moe.fanfiction.app.staff

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.MoveStoriesRoute
import moe.fanfiction.app.R
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.CharacterMatchDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FiledStoryDto
import moe.fanfiction.app.net.dto.MovingCharacterDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.SelectionDto
import moe.fanfiction.app.net.dto.StoryCharactersDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.ENOUGH_TO_SEARCH
import moe.fanfiction.app.write.WriteRepository

private const val DRAFT = "draft"
private const val TITLE = "title"
private const val DESTINATIONS = "fandom,title"
private const val WAITING = "unreviewed"

data class Target(val id: String, val name: String, val kind: Words)

data class MoveState(
    val fandom: FandomDto? = null,
    val problem: Throwable? = null,
    val author: String = "",
    val search: String = "",
    val chosen: Set<String> = emptySet(),
    val everything: Boolean = false,
    val found: List<SearchResultDto> = emptyList(),
    val findProblem: Boolean = false,
    val target: Target? = null,
    val targetBusy: Boolean = false,
    val targetProblem: Words? = null,
    val asked: StoryCharactersDto? = null,
    val charactersProblem: Boolean = false,
    val cast: List<CastMemberDto> = emptyList(),
    val picked: Map<String, String> = emptyMap(),
    val confirming: Boolean = false,
    val busy: Boolean = false,
    val moveProblem: Words? = null,
    val moved: Words? = null,
)

fun selectionOf(state: MoveState): SelectionDto? = when {
    state.everything -> SelectionDto(emptyList(), everything = true, author = state.author, search = state.search)
    state.chosen.isNotEmpty() -> SelectionDto(state.chosen.sorted(), everything = false, author = "", search = "")
    else -> null
}

fun storyHint(story: FiledStoryDto): Words {
    (val status, val authorUsername, val authorDisplayName, val characters) = story
    val by = words(if (status == DRAFT) R.string.wrangling_story_by_draft else R.string.wrangling_story_by, authorDisplayName.ifEmpty { authorUsername })

    return if (characters.isEmpty()) by else words(R.string.wrangling_story_and_characters, by, Joined(characters.map(::Said), ", "))
}

fun destinationHint(hit: SearchResultDto): Words = if (hit.type == TITLE) {
    words(R.string.wrangling_nobody_written, hit.parentTitle?.let(::Said) ?: words(R.string.wrangling_listed))
} else {
    words(
        R.string.wrangling_kind_and_stories,
        hit.parentTitle?.let(::Said) ?: words(R.string.wrangling_fandom),
        shownAndHidden(pluralWords(R.plurals.stories, hit.storyCount), hit.hiddenCount),
    )
}

fun usedWords(character: MovingCharacterDto): Words {
    (val official, val status, val storyCount) = character

    return when {
        official -> plainPluralWords(R.plurals.wrangling_used_official, storyCount)
        status == WAITING -> plainPluralWords(R.plurals.wrangling_used_typed, storyCount)
        else -> plainPluralWords(R.plurals.wrangling_used, storyCount)
    }
}

fun matchFor(character: MovingCharacterDto, picked: Map<String, String>): String = picked[character.id] ?: character.likely.firstOrNull().orEmpty()

fun matchChoices(character: MovingCharacterDto, cast: List<CastMemberDto>): List<Pair<String, Words>> {
    val offered = cast.filterNot { it.isOriginal }
    val likely = character.likely.mapNotNull { id -> offered.firstOrNull { it.id == id } }
    val rest = offered.filterNot { it in likely }

    return likely.mapIndexed { index, match -> match.id to if (index == 0) words(R.string.wrangling_most_likely, match.name) else Said(match.name) } +
        ("" to words(R.string.wrangling_bring_over)) +
        rest.map { it.id to Said(it.name) }
}

fun matchesOf(asked: StoryCharactersDto?, picked: Map<String, String>): List<CharacterMatchDto> =
    asked?.characters.orEmpty().map { CharacterMatchDto(it.id, matchFor(it, picked).ifEmpty { null }) }

fun chosenWords(state: MoveState, total: Int): Words = if (state.everything) {
    words(R.string.wrangling_chosen, pluralWords(R.plurals.stories, total))
} else {
    words(R.string.wrangling_chosen, pluralWords(R.plurals.stories, state.chosen.size))
}

@HiltViewModel
class MoveStoriesViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val wrangling: WranglingRepository,
    private val write: WriteRepository,
    live: LiveConnection,
) : ViewModel() {
    private val id = saved.toRoute<MoveStoriesRoute>().fandomId
    private val _state = MutableStateFlow(MoveState())
    val list = PagedList(viewModelScope, FiledStoryDto::id) { limit, offset -> wrangling.filedStories(id, _state.value.author, _state.value.search, limit, offset) }
    private var finding: Job? = null
    private var asking: Job? = null

    val state: StateFlow<MoveState> = _state
    val stories: StateFlow<PagedState<FiledStoryDto>> = list.state

    init {
        load()
        viewModelScope.launch {
            live.fandomCharacters.collect { fandomId ->
                if (fandomId == _state.value.target?.id) {
                    ask()
                }
            }
        }
    }

    fun load() {
        _state.update { it.copy(problem = null) }
        viewModelScope.launch {
            write.fandom(id)
                .onSuccess { fandom -> _state.update { it.copy(fandom = fandom) } }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
        list.clear()
        list.load()
    }

    private fun changed(edit: MoveState.() -> MoveState) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.edit().copy(asked = null, confirming = false, moved = null, moveProblem = null) }
        ask()
    }

    private fun relist() {
        list.clear()
        list.load()
    }

    fun look(text: String) {
        if (text != _state.value.search && !_state.value.busy) {
            changed { copy(search = text) }
            relist()
        }
    }

    fun only(author: String) {
        if (!_state.value.busy) {
            changed { copy(author = author, everything = false) }
            relist()
        }
    }

    fun tick(storyId: String, on: Boolean) {
        changed { copy(chosen = if (on) chosen + storyId else chosen - storyId) }
    }

    fun chooseAll() {
        changed { copy(everything = true, chosen = emptySet()) }
    }

    fun clear() {
        changed { copy(everything = false, chosen = emptySet()) }
    }

    fun find(text: String) {
        finding?.cancel()
        finding = viewModelScope.launch {
            val found = if (text.length < ENOUGH_TO_SEARCH) Result.success(emptyList()) else write.search(text, DESTINATIONS)

            _state.update { it.copy(found = found.getOrDefault(emptyList()).filter { hit -> hit.id != id }, findProblem = found.isFailure) }
        }
    }

    fun pick(hit: SearchResultDto) {
        if (hit.type != TITLE) {
            changed {
                copy(
                    target = Target(hit.id, hit.title, hit.parentTitle?.let(::Said) ?: words(R.string.wrangling_fandom)),
                    found = emptyList(),
                    targetProblem = null,
                    picked = emptyMap(),
                )
            }
            return
        }

        val [kind, externalId] = hit.id.split(':', limit = 2) + ""

        _state.update { it.copy(targetBusy = true, targetProblem = null) }
        viewModelScope.launch {
            write.fandomOfTitle(kind, externalId)
                .onSuccess { made ->
                    _state.update { it.copy(targetBusy = false) }
                    changed { copy(target = Target(made.id, made.name, hit.parentTitle?.let(::Said) ?: words(R.string.wrangling_fandom)), found = emptyList(), picked = emptyMap()) }
                }
                .onFailure { _state.update { it.copy(targetBusy = false, targetProblem = words(R.string.wrangling_title_not_made)) } }
        }
    }

    fun pickAnother() {
        changed { copy(target = null, picked = emptyMap()) }
    }

    fun match(characterId: String, into: String) {
        _state.update { it.copy(picked = it.picked + (characterId to into), confirming = false, moved = null, moveProblem = null) }
    }

    fun ask() {
        val selection = selectionOf(_state.value)
        val target = _state.value.target

        asking?.cancel()
        _state.update { it.copy(charactersProblem = false) }
        if (selection == null || target == null) {
            _state.update { it.copy(asked = null) }
            return
        }

        asking = viewModelScope.launch {
            val asked = wrangling.storyCharacters(id, selection, target.id)
            val cast = write.cast(listOf(target.id))
            val failed = asked.isFailure || cast.isFailure

            _state.update {
                it.copy(asked = asked.getOrNull().takeIf { !failed }, cast = cast.getOrDefault(emptyList()), charactersProblem = failed)
            }
        }
    }

    fun confirm(asking: Boolean) {
        _state.update { it.copy(confirming = asking) }
    }

    fun move() {
        val now = _state.value
        val selection = selectionOf(now)
        (val target, val asked, val picked, val busy) = now

        if (selection == null || target == null || asked == null || busy) {
            return
        }

        asking?.cancel()
        _state.update { it.copy(busy = true, confirming = false, moveProblem = null) }
        viewModelScope.launch {
            wrangling.moveStories(id, selection, target.id, matchesOf(asked, picked))
                .onSuccess { moved ->
                    _state.update {
                        it.copy(
                            busy = false,
                            chosen = emptySet(),
                            everything = false,
                            asked = null,
                            picked = emptyMap(),
                            moved = words(R.string.wrangling_moved, pluralWords(R.plurals.stories, moved), target.name),
                        )
                    }
                    relist()
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, moveProblem = formProblem(problem, words(R.string.wrangling_stories_not_moved))) } }
        }
    }
}
