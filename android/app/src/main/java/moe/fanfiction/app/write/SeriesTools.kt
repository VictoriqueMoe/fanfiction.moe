package moe.fanfiction.app.write

import android.net.Uri
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.browse.StorySort
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.SeriesSaveDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.people.PeopleRepository
import moe.fanfiction.app.shelf.ShelfRepository
import moe.fanfiction.app.shelf.ShelfRequest
import moe.fanfiction.app.ui.Unstopped
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val SERIES_TITLE_LENGTH = 200
const val SERIES_SUMMARY_LENGTH = 2000
const val NEW_SERIES = ""

private const val OWN_SERIES = 100
private const val UPDATED = "updated"

data class SeriesToolsState(
    val busy: Boolean = false,
    val problem: Words? = null,
    val saved: Saved? = null,
    val deleted: Boolean = false,
    val added: Boolean = false,
    val cover: CoverPick = CoverPick(),
    val largestPicture: Long = 0,
    val own: List<SeriesDto>? = null,
)

fun moved(ids: List<String>, id: String, by: Int): List<String> {
    val from = ids.indexOf(id)
    val to = from + by

    if (from < 0 || to !in ids.indices) {
        return ids
    }

    return ids.toMutableList().also {
        it.removeAt(from)
        it.add(to, id)
    }
}

fun seriesCoverFailed(problem: Throwable, started: Boolean): Words {
    val reason = Unstopped(formProblem(problem, words(R.string.write_picture_not_uploaded)))

    return if (started) {
        words(R.string.write_series_started_cover_failed, reason)
    } else {
        words(R.string.write_series_saved_cover_failed, reason)
    }
}

@HiltViewModel
class SeriesToolsViewModel @Inject constructor(
    private val write: WriteRepository,
    private val shelf: ShelfRepository,
    private val people: PeopleRepository,
    private val account: AccountRepository,
    private val site: SiteRepository,
    private val pictures: PictureFiles,
) : ViewModel() {
    private val _state = MutableStateFlow(SeriesToolsState())
    private var search: String? = null

    val state: StateFlow<SeriesToolsState> = _state
    val stories = PagedList(viewModelScope, StoryDto::id) { limit, offset ->
        people.stories(ShelfRequest(username(), search, limit, offset), StorySort(UPDATED))
    }
    val ownStories: StateFlow<PagedState<StoryDto>> = stories.state

    init {
        begin()
    }

    private fun username(): String = (account.reader.value as? Account.Member)?.user?.username.orEmpty()

    fun begin() {
        _state.update { SeriesToolsState(largestPicture = site.info.value?.maxImageSize ?: 0, own = it.own) }
    }

    fun loadOwn() {
        viewModelScope.launch {
            shelf.series(ShelfRequest(username(), null, OWN_SERIES, 0)).onSuccess { page -> _state.update { it.copy(own = page.items) } }
        }
    }

    fun searchStories(text: String) {
        search = text.takeIf { it.isNotBlank() }
        stories.clear()
        stories.load()
    }

    fun pickCover(address: Uri) {
        val picked = pictures.describe(address)

        _state.update { it.copy(cover = coverPick(it.cover, picked, it.largestPicture)) }
    }

    fun setCover(cover: CoverChoice) {
        _state.update { it.copy(cover = CoverPick(cover)) }
    }

    fun save(seriesId: String?, series: SeriesSaveDto) {
        act(fallback = words(if (seriesId == null) R.string.write_series_not_started else R.string.write_series_not_saved)) {
            write.saveSeries(seriesId, series, _state.value.cover.cover).onSuccess { done -> _state.update { it.copy(saved = done) } }
        }
    }

    fun delete(seriesId: String) {
        act(words(R.string.write_series_not_changed)) {
            write.deleteSeries(seriesId).onSuccess { _state.update { it.copy(deleted = true) } }
        }
    }

    fun add(seriesId: String, storyId: String) {
        act(words(R.string.write_story_not_added)) {
            write.addToSeries(seriesId, storyId).onSuccess { _state.update { it.copy(added = true) } }
        }
    }

    fun addToNew(title: String, storyId: String) {
        act(words(R.string.write_story_not_added_to_series)) {
            write.saveSeries(null, SeriesSaveDto(title.trim(), "", "", false), CoverChoice.Keep).mapCatching { started ->
                write.addToSeries(started.storyId, storyId).getOrThrow()
                _state.update { it.copy(added = true) }
            }
        }
    }

    fun takeOut(seriesId: String, storyId: String) {
        act(words(R.string.write_series_not_changed)) { write.takeOutOfSeries(seriesId, storyId) }
    }

    fun move(series: SeriesDto, storyId: String, by: Int) {
        val ids = series.stories.map { it.id }
        val order = moved(ids, storyId, by)

        if (order != ids) {
            act(words(R.string.write_series_not_changed)) { write.orderSeries(series.id, order) }
        }
    }

    private fun act(fallback: Words, what: suspend () -> Result<*>) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, problem = null) }

        viewModelScope.launch {
            val problem = what().exceptionOrNull()

            _state.update { it.copy(busy = false, problem = problem?.let { failed -> formProblem(failed, fallback) }) }
        }
    }
}
