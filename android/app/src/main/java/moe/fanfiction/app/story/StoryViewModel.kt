package moe.fanfiction.app.story

import android.net.Uri
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import java.time.LocalDate
import java.time.ZoneOffset
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.SiteVisits
import moe.fanfiction.app.StoryRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowTools
import moe.fanfiction.app.follow.Following
import moe.fanfiction.app.net.dto.InspirationDto
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.offline.Download
import moe.fanfiction.app.offline.DownloadRepository
import moe.fanfiction.app.offline.ExportFormat
import moe.fanfiction.app.offline.exportName
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.shelf.Bookmarking

sealed interface StoryState {
    data object Loading : StoryState

    data class Failed(val problem: Throwable) : StoryState

    data class AskAdult(val rating: String) : StoryState

    data class Showing(val story: StoryDetailDto, val memberId: String?) : StoryState
}

data class StoryProblem(val what: String, val error: Throwable)

data class StoryAction(val busy: Boolean = false, val problem: StoryProblem? = null)

data class Saved(
    val download: Download? = null,
    val busy: Boolean = false,
    val problem: Throwable? = null,
    val shown: Boolean = false,
    val exporting: Boolean = false,
)

@HiltViewModel
class StoryViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val stories: StoryRepository,
    private val adult: AdultAnswer,
    private val account: AccountRepository,
    private val browse: BrowseRepository,
    private val visits: SiteVisits,
    private val downloads: DownloadRepository,
    private val site: SiteRepository,
    follows: FollowTools,
    reports: ReportTools,
) : ViewModel() {
    private val id = saved.toRoute<StoryRoute>().id
    private val problem = MutableStateFlow<Throwable?>(null)
    private val _action = MutableStateFlow(StoryAction())
    private val _languages = MutableStateFlow<List<LanguageDto>>(emptyList())
    private val inspiredList = PagedList(viewModelScope, InspirationDto::id) { limit, offset -> stories.inspired(id, limit, offset) }
    private var loading: Job? = null
    private var seenVisits = visits.returns

    val action: StateFlow<StoryAction> = _action
    val languages: StateFlow<List<LanguageDto>> = _languages
    val inspired: StateFlow<PagedState<InspirationDto>> = inspiredList.state
    val follow: Following = follows.of(viewModelScope, FollowKind.Story, id, asks = false)
    val bookmarking = Bookmarking(viewModelScope, stories)
    val reporting = reports.of(viewModelScope)

    val state: StateFlow<StoryState> = combine(stories.open(id), problem, account.reader, adult.given) { story, failed, reader, answered ->
        when {
            failed != null -> StoryState.Failed(failed)
            story == null -> StoryState.Loading
            asksForAdult(story.rating, reader, answered) -> StoryState.AskAdult(story.rating)
            else -> StoryState.Showing(story, (reader as? Account.Member)?.user?.id)
        }
    }.stateIn(viewModelScope, SharingStarted.Eagerly, StoryState.Loading)

    val saved: StateFlow<Saved> = combine(
        downloads.watch(id),
        downloads.busy,
        downloads.failed,
        stories.fromDownload(id),
        downloads.exporting,
    ) { download, busy, failed, shown, exporting ->
        Saved(download, id in busy, failed[id], shown, id in exporting)
    }.stateIn(viewModelScope, SharingStarted.Eagerly, Saved())

    init {
        viewModelScope.launch {
            account.known()
            account.memberId.collect { load() }
        }
        viewModelScope.launch {
            browse.languages().onSuccess { _languages.value = it }
        }
    }

    fun shown() {
        if (seenVisits != visits.returns || stories.isFromDownload(id)) {
            load()
        }
    }

    fun load() {
        seenVisits = visits.returns
        loading?.cancel()
        problem.value = null
        loading = viewModelScope.launch {
            account.known()
            stories.story(id)
                .onSuccess { story ->
                    if (!stories.isFromDownload(id)) {
                        follow.learned(story.viewerSubscribed)
                        inspiredList.load()
                    }
                }
                .onFailure { problem.value = it }
        }
    }

    fun answerAdult() {
        adult.give()
    }

    fun toggleKudos() {
        val left = stories.held(id)?.viewerKudos ?: return

        act(if (left) "Your kudos could not be taken back." else "Your kudos could not be left.") { stories.leaveKudos(id, !left) }
    }

    fun markRead(number: Int) {
        act("That could not be marked as read.") { stories.markRead(id, number) }
    }

    fun markUnread(number: Int) {
        act("That could not be marked as unread.") { stories.markUnread(id, number) }
    }

    fun forgetReading() {
        act("The story could not be marked as unread.") { stories.forgetReading(id) }
    }

    fun problemSeen() {
        _action.update { it.copy(problem = null) }
    }

    fun download() {
        downloads.start(id, stories.held(id).takeUnless { stories.isFromDownload(id) })
    }

    fun removeDownload() {
        viewModelScope.launch { downloads.remove(id) }
    }

    fun downloadProblemSeen() {
        downloads.failureSeen(id)
    }

    fun exportName(title: String, format: ExportFormat): String =
        exportName(site.info.value?.siteName.orEmpty(), title, LocalDate.now(ZoneOffset.UTC), format)

    fun export(title: String, format: ExportFormat, target: Uri) {
        downloads.export(id, title, format, target)
    }

    fun moreInspired() {
        inspiredList.loadMore()
    }

    fun retryInspired() {
        inspiredList.retry()
    }

    private fun act(failure: String, change: suspend () -> Result<*>) {
        if (_action.value.busy) {
            return
        }

        _action.value = StoryAction(busy = true)
        viewModelScope.launch {
            _action.value = StoryAction(problem = change().exceptionOrNull()?.let { StoryProblem(failure, it) })
        }
    }
}
