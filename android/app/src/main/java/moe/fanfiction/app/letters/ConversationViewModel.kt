package moe.fanfiction.app.letters

import androidx.core.net.toUri
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import java.util.UUID
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.ConversationRoute
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.comment.CommentRepository
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.fitting
import moe.fanfiction.app.gif.GifPicking
import moe.fanfiction.app.gif.GifRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.LetterDto
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.RoomDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.people.ReportTarget
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

private const val WRITING = "writing"

sealed interface Opening {
    data object Loading : Opening

    data object Missing : Opening

    data class Refused(val words: Words) : Opening

    data class Failed(val problem: Throwable) : Opening

    data class First(val recipient: UserDto) : Opening

    data class Open(val roomId: String) : Opening
}

data class LetterWriting(
    val replyTo: LetterDto? = null,
    val editing: LetterDto? = null,
    val pictures: List<Picture> = emptyList(),
    val refusals: List<Words> = emptyList(),
    val busy: Boolean = false,
    val problem: Words? = null,
    val nonce: String = "${UUID.randomUUID()}",
)

@Serializable
data class KeptWriting(val replyTo: String = "", val editing: String = "", val pictures: List<Picture> = emptyList(), val nonce: String = "")

fun keptOf(writing: LetterWriting) = KeptWriting(writing.replyTo?.id.orEmpty(), writing.editing?.id.orEmpty(), writing.pictures, writing.nonce)

fun restored(kept: KeptWriting, letters: List<LetterDto>) = LetterWriting(
    replyTo = letters.firstOrNull { it.id == kept.replyTo },
    editing = letters.firstOrNull { it.id == kept.editing },
    pictures = kept.pictures,
    nonce = kept.nonce,
)

data class ConversationState(
    val opening: Opening = Opening.Loading,
    val viewerId: String = "",
    val room: RoomDto? = null,
    val thread: Thread = Thread(),
    val writing: LetterWriting? = null,
    val mostPictures: Int = 0,
    val failed: Words? = null,
    val left: Boolean = false,
)

private data class Own(
    val opening: Opening = Opening.Loading,
    val writing: LetterWriting? = null,
    val failed: Words? = null,
    val left: Boolean = false,
)

fun refusalOf(error: Throwable): Opening = when {
    error is ApiError.NotFound -> Opening.Missing
    error is ApiError.Other && error.status in setOf(400, 403) -> Opening.Refused(formProblem(error, words(R.string.letters_cannot_write)))
    else -> Opening.Failed(error)
}

@HiltViewModel
class ConversationViewModel @Inject constructor(
    private val saved: SavedStateHandle,
    private val letters: LettersRepository,
    private val comments: CommentRepository,
    private val site: SiteRepository,
    private val files: PictureFiles,
    account: AccountRepository,
    gifs: GifRepository,
    reports: ReportTools,
) : ViewModel() {
    private val route = saved.toRoute<ConversationRoute>()
    private val own = MutableStateFlow(Own())
    private val _previews = MutableStateFlow<Map<String, LinkPreviewDto>>(emptyMap())
    private val asked = mutableSetOf<String>()
    private var marking = false
    private var onScreen = false

    val gifPicking = GifPicking(viewModelScope, gifs)
    val reporting = reports.of(viewModelScope)
    val previews: StateFlow<Map<String, LinkPreviewDto>> = _previews

    val state: StateFlow<ConversationState> = combine(letters.state, own, account.reader, site.info) { all, mine, reader, info ->
        val roomId = (mine.opening as? Opening.Open)?.roomId

        ConversationState(
            opening = mine.opening,
            viewerId = (reader as? Account.Member)?.user?.id.orEmpty(),
            room = all.rooms?.firstOrNull { it.id == roomId },
            thread = all.threads[roomId] ?: Thread(loading = roomId != null),
            writing = mine.writing,
            mostPictures = info?.maxAttachments ?: 0,
            failed = mine.failed,
            left = mine.left,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, ConversationState())

    init {
        viewModelScope.launch {
            account.memberId.collect { load() }
        }
        viewModelScope.launch {
            own.map { it.writing }.distinctUntilChanged().drop(1).collect { writing ->
                saved[WRITING] = writing?.let { siteJson.encodeToString(keptOf(it)) }
            }
        }
        viewModelScope.launch {
            letters.state.collect { all ->
                val roomId = (own.value.opening as? Opening.Open)?.roomId
                val unread = all.rooms?.firstOrNull { it.id == roomId }?.unread == true
                val thread = all.threads[roomId]

                if (roomId != null && roomId in all.gone && !own.value.left) {
                    own.update { it.copy(opening = Opening.Missing, writing = null) }
                }

                if (roomId != null && onScreen && unread && !marking && thread != null && thread.letters.isNotEmpty() && !thread.stale && !thread.loading) {
                    marking = true
                    letters.markRead(roomId)
                    marking = false
                }
            }
        }
    }

    private fun keptWriting(): KeptWriting? = try {
        saved.get<String>(WRITING)?.let { siteJson.decodeFromString<KeptWriting>(it) }
    } catch (_: SerializationException) {
        null
    }

    fun load() {
        own.update { it.copy(opening = Opening.Loading) }

        viewModelScope.launch {
            if (route.roomId.isNotEmpty()) {
                open(route.roomId)
                return@launch
            }

            letters.resolve(route.userId).fold(
                onSuccess = { (val room, val recipient) ->
                    if (room == null) {
                        own.update { it.copy(opening = Opening.First(recipient), writing = keptWriting()?.let { kept -> restored(kept, emptyList()) } ?: LetterWriting()) }
                    } else {
                        open(room.id)
                    }
                },
                onFailure = { error -> own.update { it.copy(opening = refusalOf(error)) } },
            )
        }
    }

    private suspend fun open(roomId: String) {
        if (letters.state.value.rooms?.none { it.id == roomId } != false) {
            letters.room(roomId).onFailure { error ->
                val missing = error is ApiError.NotFound || (error is ApiError.Other && error.status == 400)

                own.update { it.copy(opening = if (missing) Opening.Missing else Opening.Failed(error)) }
                return
            }
        }

        own.update { it.copy(opening = Opening.Open(roomId)) }

        if (onScreen) {
            letters.view(roomId)
        }

        letters.load(roomId)

        val kept = keptWriting()

        if (kept != null && own.value.writing == null) {
            own.update { it.copy(writing = restored(kept, letters.state.value.threads[roomId]?.letters.orEmpty())) }
        }
    }

    fun shown() {
        if (onScreen) {
            return
        }

        onScreen = true

        val roomId = (own.value.opening as? Opening.Open)?.roomId ?: return

        letters.view(roomId)
        if (letters.state.value.threads[roomId]?.stale == true) {
            viewModelScope.launch { letters.load(roomId) }
        }
    }

    fun hidden() {
        if (!onScreen) {
            return
        }

        onScreen = false
        (own.value.opening as? Opening.Open)?.let { letters.stopViewing(it.roomId) }
    }

    override fun onCleared() {
        hidden()
    }

    fun loadEarlier() {
        val roomId = (own.value.opening as? Opening.Open)?.roomId ?: return

        viewModelScope.launch { letters.loadEarlier(roomId) }
    }

    fun retry() {
        val roomId = (own.value.opening as? Opening.Open)?.roomId ?: return

        viewModelScope.launch { letters.load(roomId) }
    }

    fun preview(url: String) {
        if (!asked.add(url)) {
            return
        }

        viewModelScope.launch {
            comments.linkPreview(url).onSuccess { preview -> _previews.update { it + (url to preview) } }
        }
    }

    fun write(replyTo: LetterDto? = null, editing: LetterDto? = null) {
        own.update { it.copy(writing = LetterWriting(replyTo, editing), failed = null) }
    }

    fun stopWriting() {
        if (own.value.opening is Opening.Open) {
            own.update { it.copy(writing = null) }
        }
    }

    fun attach(addresses: List<String>) {
        (val maxAttachments, val maxImageSize) = site.info.value ?: return

        viewModelScope.launch {
            val picked = withContext(Dispatchers.IO) { addresses.map { files.describe(it.toUri()) } }

            own.update { mine ->
                val writing = mine.writing ?: return@update mine
                (val pictures, val refusals) = fitting(writing.pictures, picked, maxAttachments, maxImageSize)

                mine.copy(writing = writing.copy(pictures = pictures, refusals = refusals))
            }
        }
    }

    fun detach(picture: Picture) {
        own.update { it.copy(writing = it.writing?.copy(pictures = it.writing.pictures - picture, refusals = emptyList())) }
    }

    fun send(html: String, empty: Boolean) {
        (val opening, val writing) = own.value
        (val replyTo, val editing, val pictures, val busy, val nonce) = writing ?: return

        if (busy || (empty && (pictures.isEmpty() || editing != null))) {
            return
        }

        own.update { it.copy(writing = writing.copy(busy = true, problem = null)) }

        viewModelScope.launch {
            val body = if (empty) "" else html
            val sent = when {
                editing != null -> letters.edit(editing, body)
                opening is Opening.First -> letters.sendFirst(opening.recipient.id, body, pictures, nonce).map { room ->
                    own.update { it.copy(writing = null) }
                    open(room.id)
                }
                opening is Opening.Open -> letters.send(opening.roomId, body, replyTo?.id, pictures, nonce)
                else -> return@launch
            }

            own.update { mine ->
                sent.fold(
                    onSuccess = { mine.copy(writing = null) },
                    onFailure = { error ->
                        val fallback = words(if (editing == null) R.string.letters_not_sent else R.string.letters_not_changed)

                        mine.copy(writing = mine.writing?.copy(busy = false, problem = formProblem(error, fallback)))
                    },
                )
            }
        }
    }

    fun delete(letter: LetterDto) {
        viewModelScope.launch {
            val problem = letters.delete(letter).exceptionOrNull()

            own.update { it.copy(failed = problem?.let { failed -> formProblem(failed, words(R.string.letters_not_deleted)) }) }
        }
    }

    fun leave() {
        val roomId = (own.value.opening as? Opening.Open)?.roomId ?: return

        viewModelScope.launch {
            val problem = letters.leave(roomId).exceptionOrNull()

            own.update { it.copy(failed = problem?.let { failed -> formProblem(failed, words(R.string.letters_conversation_not_removed)) }, left = problem == null) }
        }
    }

    fun report(letter: LetterDto) {
        reporting.open(ReportTarget("chat_message", letter.id, R.string.people_what_letter))
    }
}
