package moe.fanfiction.app.world

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.CharacterRoute
import moe.fanfiction.app.R
import moe.fanfiction.app.browse.ALL_RATINGS
import moe.fanfiction.app.browse.Audiences
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowRepository
import moe.fanfiction.app.follow.FollowTools
import moe.fanfiction.app.follow.Followed
import moe.fanfiction.app.follow.Following
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.PairingRowDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PAGE_SIZE
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.toPage
import moe.fanfiction.app.story.withPlace
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.words

data class CharacterState(
    val character: CharacterProfileDto? = null,
    val backstory: List<Block> = emptyList(),
    val fandom: FandomDto? = null,
    val memberId: String? = null,
    val follow: Following? = null,
    val hasPairings: Boolean = false,
    val pairingSearch: String = "",
    val busy: Boolean = false,
    val actionProblem: Throwable? = null,
    val problem: Throwable? = null,
    val canonAsked: Boolean = false,
    val canonProblem: Words? = null,
    val movedTo: String? = null,
)

@HiltViewModel
class CharacterViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val world: WorldRepository,
    private val browse: BrowseRepository,
    private val stories: StoryRepository,
    private val follows: FollowRepository,
    private val followTools: FollowTools,
    audiences: Audiences,
    live: LiveConnection,
    reports: ReportTools,
    private val writing: WorldWriting,
) : ViewModel() {
    private val asked = saved.toRoute<CharacterRoute>().id
    private val _state = MutableStateFlow(CharacterState())
    private var loading: Job? = null

    val storyList = PagedList(viewModelScope, StoryDto::id) { limit, offset ->
        val character = _state.value.character
        val query = buildMap {
            put("char_a", character?.id ?: asked)
            put("rating", ALL_RATINGS)
            put("sort", "updated")
            put("hidden", "1")
            character?.categoryId?.let { put("category", it) }
        }

        stories.list(query, limit, offset).map { it.toPage() }
    }
    val pairingList = PagedList(viewModelScope, { pairing: PairingRowDto -> pairing.partnerId + pairing.kind }) { limit, offset ->
        world.pairings(_state.value.character?.id ?: asked, _state.value.pairingSearch, limit, offset)
    }

    val state: StateFlow<CharacterState> = _state
    val appearsIn: StateFlow<PagedState<StoryDto>> = storyList.state
    val pairings: StateFlow<PagedState<PairingRowDto>> = pairingList.state
    val reporting = reports.of(viewModelScope)

    init {
        viewModelScope.launch {
            audiences.current.collect { audience ->
                pairingList.clear()
                _state.update { it.copy(memberId = audience.memberId, hasPairings = false) }
                load()
            }
        }
        viewModelScope.launch {
            pairingList.state.collect { pairings ->
                if (pairings.total > 0) {
                    _state.update { it.copy(hasPairings = true) }
                }
            }
        }
        viewModelScope.launch {
            live.characterDetails.collect { id ->
                if (id == _state.value.character?.id) {
                    load(lists = false)
                }
            }
        }
        viewModelScope.launch {
            stories.placed.collect { placed -> storyList.change { withPlace(it, placed) } }
        }
        viewModelScope.launch {
            writing.changed.collect { id ->
                if (id == asked || id == _state.value.character?.id) {
                    load(lists = false)
                }
            }
        }
    }

    fun askCanon(asking: Boolean) {
        _state.update { it.copy(canonAsked = asking, canonProblem = null) }
    }

    fun makeCanon() {
        val character = _state.value.character

        if (character == null || _state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, canonProblem = null) }

        viewModelScope.launch {
            writing.makeCanon(character.id, character.categoryId)
                .onSuccess { id -> _state.update { it.copy(busy = false, canonAsked = false, movedTo = id.takeIf { now -> now != character.id }) } }
                .onFailure { problem ->
                    _state.update { it.copy(busy = false, canonProblem = formProblem(problem, words(R.string.world_not_made_canon, character.name))) }
                }
        }
    }

    fun load(lists: Boolean = true) {
        loading?.cancel()
        _state.update { it.copy(problem = null) }
        loading = viewModelScope.launch {
            val character = world.character(asked).getOrElse { problem ->
                _state.update { it.copy(problem = problem) }
                return@launch
            }
            val member = _state.value.memberId != null
            val backstory = withContext(Dispatchers.Default) { richText(character.backstory, BuildConfig.BASE_URL) }

            _state.update { state ->
                state.copy(
                    character = character,
                    backstory = backstory,
                    follow = state.follow ?: followTools.of(viewModelScope, FollowKind.Character, character.id),
                )
            }

            if (lists) {
                storyList.load()
            }
            if (lists && member) {
                pairingList.load()
            }
            character.categoryId?.let { id ->
                browse.fandom(id).onSuccess { fandom -> _state.update { it.copy(fandom = fandom) } }
            }
        }
    }

    fun shown() {
        if (_state.value.character?.detailsLoading == true) {
            load(lists = false)
        }
    }

    fun searchPairings(text: String) {
        if (text != _state.value.pairingSearch) {
            _state.update { it.copy(pairingSearch = text) }
            pairingList.load()
        }
    }

    fun togglePairing(pairing: PairingRowDto) {
        val character = _state.value.character ?: return

        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true) }
        viewModelScope.launch {
            val unfollowing = pairing.following && pairing.pairingId != null
            val changed = if (unfollowing) {
                follows.change(Followed(FollowKind.Pairing, pairing.pairingId), follow = false).map { pairing.copy(following = false) }
            } else {
                world.followPairing(character.id, pairing).map { followed(character.id, pairing) }
            }

            changed.onSuccess { now ->
                if (now == null) {
                    pairingList.load()
                } else {
                    pairingList.change { rows -> rows.map { if (isSame(it, pairing)) now else it } }
                }
            }
            _state.update { it.copy(busy = false, actionProblem = changed.exceptionOrNull()) }
        }
    }

    private suspend fun followed(characterId: String, pairing: PairingRowDto): PairingRowDto? =
        world.pairings(characterId, pairing.partnerName, PAGE_SIZE, 0).getOrNull()?.items?.find { isSame(it, pairing) && it.pairingId != null }

    private fun isSame(row: PairingRowDto, pairing: PairingRowDto) = row.partnerId == pairing.partnerId && row.kind == pairing.kind

    fun problemSeen() {
        _state.update { it.copy(actionProblem = null) }
    }
}
