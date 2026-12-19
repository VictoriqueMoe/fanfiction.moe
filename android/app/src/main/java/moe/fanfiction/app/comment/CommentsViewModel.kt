package moe.fanfiction.app.comment

import androidx.core.net.toUri
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.scan
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.CommentsRoute
import moe.fanfiction.app.Destination
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.fitting
import moe.fanfiction.app.gif.GifTools
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.CommentDto
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.people.ReportTarget
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.story.AdultAnswer
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.story.asksForAdult
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.richText

private const val WRITING = "writing"
private const val ANSWERING = "answering"
private const val EDITING = "editing"

sealed interface CommentsState {
    data object Loading : CommentsState

    data class Failed(val problem: Throwable) : CommentsState

    data class AskAdult(val rating: String) : CommentsState

    data class Showing(
        val kind: CommentKind,
        val crumb: String,
        val page: Destination,
        val memberId: String?,
        val canWrite: Boolean,
        val mostPictures: Int,
    ) : CommentsState
}

enum class Looking {
    No,
    Searching,
    Missing,
    TooFar,
}

data class Shown(val reply: Reply, val blocks: List<Block>, val links: List<String>)

data class CommentProblem(val what: String, val error: Throwable)

data class CommentAction(val busy: Set<String> = emptySet(), val problem: CommentProblem? = null)

data class Writing(
    val answering: String = "",
    val editing: String = "",
    val pictures: List<Picture> = emptyList(),
    val refusals: List<String> = emptyList(),
    val busy: Boolean = false,
    val problem: Throwable? = null,
)

private data class Resolved(val target: CommentTarget, val chapterNumber: Int = 0)

private class Parsed(val body: String, val blocks: List<Block>, val links: List<String>)

@OptIn(ExperimentalCoroutinesApi::class)
@HiltViewModel
class CommentsViewModel @Inject constructor(
    private val saved: SavedStateHandle,
    private val comments: CommentRepository,
    private val stories: StoryRepository,
    private val account: AccountRepository,
    private val adult: AdultAnswer,
    private val browse: BrowseRepository,
    private val files: PictureFiles,
    private val site: SiteRepository,
    reports: ReportTools,
    gifs: GifTools,
) : ViewModel() {
    private val route = saved.toRoute<CommentsRoute>()
    private val resolved = MutableStateFlow<Resolved?>(null)
    private val problem = MutableStateFlow<Throwable?>(null)
    private val parsed = HashMap<String, Parsed>()
    private val asked = mutableSetOf<String>()
    private val list = PagedList(viewModelScope, CommentDto::id) { limit, offset ->
        val target = target ?: return@PagedList Result.failure(ApiError.NotFound())
        comments.threads(target, limit, offset)
    }
    private val likerList = PagedList(viewModelScope, UserDto::id) { limit, offset ->
        val target = target ?: return@PagedList Result.failure(ApiError.NotFound())
        comments.likers(target, _likedComment.value.orEmpty(), limit, offset)
    }
    private val _action = MutableStateFlow(CommentAction())
    private val _previews = MutableStateFlow<Map<String, LinkPreviewDto>>(emptyMap())
    private val _likedComment = MutableStateFlow<String?>(null)
    private val _looking = MutableStateFlow(if (route.comment.isEmpty()) Looking.No else Looking.Searching)
    private val _marked = MutableStateFlow("")
    private val _scrollTo = MutableStateFlow<String?>(null)
    private val _writing = MutableStateFlow(
        if (saved.get<Boolean>(WRITING) == true) Writing(saved[ANSWERING] ?: "", saved[EDITING] ?: "") else null,
    )
    private val _people = MutableStateFlow<List<SearchResultDto>>(emptyList())
    private var loading: Job? = null
    private var asking: Job? = null

    private val target: CommentTarget?
        get() = resolved.value?.target

    private val story = resolved
        .flatMapLatest { found -> if (found == null || found.target.storyId.isEmpty()) flowOf(null) else stories.open(found.target.storyId) }
        .scan<StoryDetailDto?, StoryDetailDto?>(null) { last, now -> now ?: last }

    val state: StateFlow<CommentsState> = combine(
        combine(resolved, story, problem, ::Triple),
        account.reader,
        adult.given,
        site.info,
    ) { [found, story, failed], reader, answered, info ->
        when {
            failed != null -> CommentsState.Failed(failed)
            found == null || (found.target.storyId.isNotEmpty() && story == null) -> CommentsState.Loading
            story != null && asksForAdult(story.rating, reader, answered) -> CommentsState.AskAdult(story.rating)
            else -> CommentsState.Showing(
                kind = found.target.kind,
                crumb = crumbOf(found, story),
                page = pageOf(found.target, found.chapterNumber),
                memberId = (reader as? Account.Member)?.user?.id,
                canWrite = reader is Account.Member && story?.viewerBlocked != true,
                mostPictures = info?.maxAttachments ?: 0,
            )
        }
    }.stateIn(viewModelScope, SharingStarted.Eagerly, CommentsState.Loading)

    val threads: StateFlow<PagedState<CommentDto>> = list.state
    val shown: StateFlow<List<Shown>> = list.state
        .map { it.items }
        .distinctUntilChanged()
        .map { threads -> repliesOf(threads).map(::shownOf) }
        .flowOn(Dispatchers.Default)
        .stateIn(viewModelScope, SharingStarted.Eagerly, emptyList())
    val action: StateFlow<CommentAction> = _action
    val previews: StateFlow<Map<String, LinkPreviewDto>> = _previews
    val likedComment: StateFlow<String?> = _likedComment
    val likers: StateFlow<PagedState<UserDto>> = likerList.state
    val looking: StateFlow<Looking> = _looking
    val marked: StateFlow<String> = _marked
    val scrollTo: StateFlow<String?> = _scrollTo
    val writing: StateFlow<Writing?> = _writing
    val people: StateFlow<List<SearchResultDto>> = _people
    val reporting = reports.of(viewModelScope)
    val gifPicking = gifs.of(viewModelScope)

    init {
        viewModelScope.launch {
            account.known()
            account.memberId.collect { member ->
                if (member != null) {
                    _writing.update { it?.copy(problem = null) }
                }
                load()
            }
        }
        if (route.comment.isNotEmpty()) {
            viewModelScope.launch { list.state.collect(::look) }
        }
    }

    fun load() {
        loading?.cancel()
        problem.value = null
        loading = viewModelScope.launch {
            account.known()
            resolve()
                .onSuccess {
                    resolved.value = it
                    list.load()
                }
                .onFailure {
                    if (resolved.value == null) {
                        problem.value = it
                    } else {
                        list.load()
                    }
                }
        }
    }

    fun reload() {
        list.load()
    }

    fun loadMore() {
        list.loadMore()
    }

    fun retry() {
        list.retry()
    }

    fun answerAdult() {
        adult.give()
    }

    fun scrolled() {
        _scrollTo.value = null
    }

    fun toggleLike(comment: CommentDto) {
        val like = !comment.userLiked

        act(comment.id, "Your like could not be ${if (like) "left" else "taken back"}.") { kind ->
            comments.like(kind, comment.id, like).onSuccess {
                list.change { threads -> threads.changed(comment.id) { liked(it, like) } }
            }
        }
    }

    fun delete(comment: CommentDto) {
        act(comment.id, "The comment could not be deleted.") {
            val target = target ?: return@act Result.failure(ApiError.NotFound())
            val deleted = comments.delete(target, comment)
            val gone = deleted.isSuccess || deleted.exceptionOrNull() is ApiError.NotFound

            if (gone) {
                val shown = list.state.value.items
                val thread = shown.any { (val id, val parentId) -> id == comment.id && parentId == null }
                val strays = shown.any { (val id, val parentId) -> id != comment.id && parentId != null }

                list.change { it.without(comment.id) }
                if (thread) {
                    list.siteListGrew(-1)
                }
                if (strays) {
                    list.load()
                }
            }

            if (gone) Result.success(Unit) else deleted
        }
    }

    fun report(comment: CommentDto) {
        val kind = target?.kind ?: return

        reporting.open(ReportTarget(kind.report, comment.id, "comment"))
    }

    fun problemSeen() {
        _action.update { it.copy(problem = null) }
    }

    fun preview(url: String) {
        if (!asked.add(url)) {
            return
        }

        viewModelScope.launch {
            comments.linkPreview(url).onSuccess { preview -> _previews.update { it + (url to preview) } }
        }
    }

    fun showLikers(comment: CommentDto) {
        _likedComment.value = comment.id
        likerList.clear()
        likerList.load()
    }

    fun hideLikers() {
        _likedComment.value = null
        likerList.clear()
    }

    fun moreLikers() {
        likerList.loadMore()
    }

    fun retryLikers() {
        likerList.retry()
    }

    fun write(answering: CommentDto? = null) {
        open(Writing(answering = answering?.id.orEmpty()))
    }

    fun edit(comment: CommentDto) {
        open(Writing(editing = comment.id))
    }

    fun stopWriting() {
        if (_writing.value?.busy == true) {
            return
        }

        open(null)
    }

    fun attach(addresses: List<String>) {
        (val maxAttachments, val maxImageSize) = site.info.value ?: return

        viewModelScope.launch {
            val picked = withContext(Dispatchers.IO) { addresses.map { files.describe(it.toUri()) } }

            _writing.update { writing ->
                (val pictures, val refusals) = fitting(writing?.pictures.orEmpty(), picked,
                    maxAttachments,
                    maxImageSize
                )

                writing?.copy(pictures = pictures, refusals = refusals)
            }
        }
    }

    fun detach(picture: Picture) {
        _writing.update { it?.copy(pictures = it.pictures - picture, refusals = emptyList()) }
    }

    fun send(html: String) {
        val writing = _writing.value ?: return
        val target = target ?: return
        (val answering, val editing, val pictures, val busy) = writing

        if (busy) {
            return
        }

        _writing.value = writing.copy(busy = true, problem = null)
        viewModelScope.launch {
            val sent = if (editing.isEmpty()) {
                comments.post(target, html, answering.ifEmpty { null }, pictures)
            } else {
                comments.edit(target.kind, editing, html).map { editing }
            }

            sent
                .onSuccess { id ->
                    val under = editing.ifEmpty { answering }
                    val rootId = repliesOf(list.state.value.items).firstOrNull { it.comment.id == under }?.rootId

                    open(null)
                    refresh(rootId)
                    _marked.value = id
                    _scrollTo.value = id
                }
                .onFailure { failed -> _writing.update { it?.copy(busy = false, problem = failed) } }
        }
    }

    fun mentioning(typed: String?) {
        asking?.cancel()

        if (typed == null) {
            _people.value = emptyList()
            return
        }

        asking = viewModelScope.launch {
            browse.people(typed).onSuccess { _people.value = it }
        }
    }

    private fun open(writing: Writing?) {
        saved[WRITING] = writing != null
        saved[ANSWERING] = writing?.answering.orEmpty()
        saved[EDITING] = writing?.editing.orEmpty()
        _people.value = emptyList()
        _writing.value = writing
    }

    private suspend fun refresh(rootId: String?) {
        val target = target ?: return
        val place = rootId?.let { threadPlace(list.state.value.items, it) }
        val fresh = place?.let { comments.threads(target, 1, it).getOrNull()?.items?.firstOrNull { thread -> thread.id == rootId } }

        if (fresh == null) {
            list.load()
        } else {
            list.change { threads -> threads.map { if (it.id == rootId) fresh else it } }
        }
    }

    private fun act(commentId: String, failure: String, change: suspend (CommentKind) -> Result<Unit>) {
        val kind = target?.kind ?: return

        if (commentId in _action.value.busy) {
            return
        }

        _action.update { it.copy(busy = it.busy + commentId) }
        viewModelScope.launch {
            val failed = change(kind).exceptionOrNull()

            _action.update { (val busy, val problem) ->
                CommentAction(busy - commentId, failed?.let { CommentProblem(failure, it) } ?: problem)
            }
        }
    }

    private fun look(state: PagedState<CommentDto>) {
        (val items, val loading, val problem, val hasMore, val cutShort) = state

        if (_looking.value != Looking.Searching || loading || problem != null) {
            return
        }

        when {
            items.found(route.comment) != null -> {
                _looking.value = Looking.No
                _marked.value = route.comment
                _scrollTo.value = route.comment
            }
            hasMore -> list.loadMore()
            cutShort -> _looking.value = Looking.TooFar
            else -> _looking.value = Looking.Missing
        }
    }

    private suspend fun resolve(): Result<Resolved> {
        (val kind, val id, val storyId, val number) = route

        return when (kind) {
            CommentKind.Story -> storyOf(id).map { Resolved(CommentTarget(kind, id, id)) }
            CommentKind.Chapter -> chapterOf(id, storyId, number)
            else -> Result.success(Resolved(CommentTarget(kind, id)))
        }
    }

    private suspend fun chapterOf(id: String, storyId: String, number: Int): Result<Resolved> {
        val inStory = storyId.ifEmpty { stories.chapterRef(id).getOrElse { return Result.failure(it) }.storyId }
        val known = stories.held(inStory)?.let { chapterIn(it, id, number) }
        val found = known ?: chapterIn(stories.story(inStory).getOrElse { return Result.failure(it) }, id, number)
        (val chapterId = id, val chapterNumber) = found ?: return Result.failure(ApiError.NotFound())

        return Result.success(Resolved(CommentTarget(CommentKind.Chapter, chapterId, inStory), chapterNumber))
    }

    private fun chapterIn(story: StoryDetailDto, id: String, number: Int): ChapterSummaryDto? =
        story.chapters.firstOrNull { (val chapterId = id, val chapterNumber) -> if (id.isEmpty()) chapterNumber == number else chapterId == id }

    private suspend fun storyOf(id: String): Result<StoryDetailDto> = stories.held(id)?.let { Result.success(it) } ?: stories.story(id)

    private fun crumbOf(found: Resolved, story: StoryDetailDto?): String = when {
        story == null -> route.title
        found.target.kind == CommentKind.Chapter -> "${story.title}, chapter ${found.chapterNumber}"
        else -> story.title
    }

    private fun shownOf(reply: Reply): Shown {
        (val id, val body) = reply.comment
        val known = parsed[id]?.takeIf { it.body == body }
            ?: Parsed(body, richText(body, BuildConfig.BASE_URL, findLinks = true), previewLinks(body)).also { parsed[id] = it }

        return Shown(reply, known.blocks, known.links)
    }
}
