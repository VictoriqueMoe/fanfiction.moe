package moe.fanfiction.app.letters

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.flow.updateAndGet
import kotlinx.coroutines.withContext
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.UNOPENED
import moe.fanfiction.app.net.LettersApi
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.net.LiveEvent
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.LetterBodyDto
import moe.fanfiction.app.net.dto.LetterDto
import moe.fanfiction.app.net.dto.ResolvedDto
import moe.fanfiction.app.net.dto.RoomDto
import okhttp3.MultipartBody

private const val BAD_REQUEST = 400
private const val BODY = "body"
private const val NONCE = "client_nonce"
private const val REPLY_TO = "reply_to_id"
private const val MEDIA = "media"

data class LettersState(
    val rooms: List<RoomDto>? = null,
    val threads: Map<String, Thread> = emptyMap(),
    val unread: Int = 0,
    val viewing: String? = null,
    val viewers: Int = 0,
    val gone: Set<String> = emptySet(),
)

fun LettersState.withRoom(room: RoomDto): LettersState {
    val listed = rooms.orEmpty()

    return copy(rooms = if (listed.any { it.id == room.id }) listed.map { if (it.id == room.id) room else it } else listOf(room) + listed)
}

fun LettersState.newestFirst(): LettersState = copy(rooms = rooms?.sortedByDescending { it.lastMessageAt })

fun reloaded(thread: Thread, page: List<LetterDto>, limit: Int): Thread {
    val newest = page.maxOfOrNull { it.createdAt }.orEmpty()
    val since = thread.letters.filter { held -> held.createdAt > newest && page.none { it.id == held.id } }

    return thread.copy(letters = page.sortedBy { it.createdAt } + since, hasEarlier = page.size >= limit, loading = false, stale = false)
}

fun LettersState.changeRoom(roomId: String, change: (RoomDto) -> RoomDto): LettersState =
    copy(rooms = rooms?.map { if (it.id == roomId) change(it) else it })

fun LettersState.changeThread(roomId: String, change: (Thread) -> Thread): LettersState {
    val thread = threads[roomId] ?: return this

    return copy(threads = threads + (roomId to change(thread)))
}

fun LettersState.after(event: LiveEvent, viewerId: String): LettersState = when (event) {
    is LiveEvent.Letter -> {
        (val roomId, val sender, val createdAt) = event.letter
        val fromOther = sender.id != viewerId

        changeThread(roomId) { it.copy(letters = withLetter(it.letters, event.letter)) }
            .changeRoom(roomId) { it.copy(lastMessageAt = createdAt, unread = it.unread || fromOther) }
            .newestFirst()
    }
    LiveEvent.Opened -> copy(threads = threads.mapValues { (roomId, thread) -> if (roomId == viewing) thread else thread.copy(stale = true) })
    is LiveEvent.LetterEdited -> changeThread(event.letter.roomId) { thread ->
        thread.copy(letters = thread.letters.map { if (it.id == event.letter.id) event.letter else it })
    }
    is LiveEvent.LetterGone -> changeThread(event.gone.roomId) { thread -> thread.copy(letters = thread.letters.filter { it.id != event.gone.messageId }) }
    is LiveEvent.RoomRead -> changeRoom(event.count.roomId) { it.copy(unread = false) }.copy(unread = event.count.total)
    is LiveEvent.RoomUnread -> changeRoom(event.count.roomId) { it.copy(unread = true) }.copy(unread = event.count.total)
    is LiveEvent.LettersSeen -> changeRoom(event.receipt.roomId) { it.copy(otherReadAt = event.receipt.readAt) }
    is LiveEvent.RoomGone -> copy(rooms = rooms?.filter { it.id != event.roomId }, threads = threads - event.roomId, gone = gone + event.roomId)
    else -> this
}

@Singleton
class LettersRepository @Inject constructor(
    private val api: LettersApi,
    private val calls: SiteCalls,
    private val live: LiveConnection,
    private val files: PictureFiles,
) {
    private val _state = MutableStateFlow(LettersState())

    val state: StateFlow<LettersState> = _state

    suspend fun watch(viewerId: String) {
        live.letters.collect { event ->
            _state.update { it.after(event, viewerId) }

            if (event == LiveEvent.Opened) {
                refreshUnread()
                refreshRooms()
                _state.value.viewing?.let { load(it) }
            }

            if (event is LiveEvent.Letter && _state.value.rooms?.none { it.id == event.letter.roomId } == true) {
                refreshRooms()
            }
        }
    }

    fun forget() {
        _state.value = LettersState()
    }

    suspend fun refreshUnread(): Result<Unit> = calls.call { api.unreadCount().count }.map { count -> _state.update { it.copy(unread = count) } }

    suspend fun refreshRooms(): Result<Unit> = calls.call { api.rooms().rooms }.map { rooms -> _state.update { it.copy(rooms = rooms) } }

    suspend fun room(roomId: String): Result<RoomDto> = calls.call { api.room(roomId) }.onSuccess { room -> _state.update { it.withRoom(room) } }

    suspend fun load(roomId: String) {
        val before = _state.value.threads[roomId] ?: Thread()

        _state.update { it.copy(threads = it.threads + (roomId to before.copy(loading = true, problem = null))) }

        val answer = calls.call { api.letters(roomId, null, LETTERS_PAGE) }

        _state.update { state ->
            val thread = state.threads[roomId] ?: Thread()

            state.copy(
                threads = state.threads + (
                    roomId to answer.fold(
                        onSuccess = { (val messages, val limit) -> reloaded(thread, messages, limit) },
                        onFailure = { thread.copy(loading = false, problem = it) },
                    )
                    ),
            )
        }
    }

    suspend fun loadEarlier(roomId: String) {
        (val letters, val hasEarlier, val loading) = _state.value.threads[roomId] ?: return
        val oldest = letters.firstOrNull() ?: return

        if (loading || !hasEarlier) {
            return
        }

        _state.update { it.changeThread(roomId) { now -> now.copy(loading = true, problem = null) } }

        val answer = calls.call { api.letters(roomId, earlierThan(oldest), LETTERS_PAGE) }

        _state.update { state ->
            state.changeThread(roomId) { now ->
                answer.fold(
                    onSuccess = { (val messages, val limit) -> now.copy(letters = withEarlier(now.letters, messages), hasEarlier = messages.size >= limit, loading = false) },
                    onFailure = { now.copy(loading = false, problem = it) },
                )
            }
        }
    }

    private suspend fun parts(body: String, replyTo: String?, pictures: List<Picture>, nonce: String): Result<List<MultipartBody.Part>> {
        val unread = withContext(Dispatchers.IO) { pictures.firstOrNull { !files.canRead(it) } }

        if (unread != null) {
            return Result.failure(ApiError.Other(BAD_REQUEST, UNOPENED, unread.name))
        }

        val text = listOfNotNull(
            MultipartBody.Part.createFormData(BODY, body),
            MultipartBody.Part.createFormData(NONCE, nonce),
            replyTo?.let { MultipartBody.Part.createFormData(REPLY_TO, it) },
        )

        return Result.success(text + pictures.map { MultipartBody.Part.createFormData(MEDIA, it.name, files.body(it)) })
    }

    suspend fun send(roomId: String, body: String, replyTo: String?, pictures: List<Picture>, nonce: String): Result<Unit> {
        val form = parts(body, replyTo, pictures, nonce).getOrElse { return Result.failure(it) }

        return calls.call { api.send(roomId, form) }.map { letter ->
            _state.update { state ->
                state.changeThread(roomId) { it.copy(letters = withLetter(it.letters, letter)) }.changeRoom(roomId) { it.copy(lastMessageAt = letter.createdAt, unread = false) }
            }
        }
    }

    suspend fun resolve(userId: String): Result<ResolvedDto> = calls.call { api.resolve(userId) }.onSuccess { (val room) ->
        if (room != null) {
            _state.update { it.withRoom(room) }
        }
    }

    suspend fun sendFirst(userId: String, body: String, pictures: List<Picture>, nonce: String): Result<RoomDto> {
        val form = parts(body, null, pictures, nonce).getOrElse { return Result.failure(it) }

        return calls.call { api.sendFirst(userId, form) }.map { (val room, val message) ->
            _state.update { it.withRoom(room).copy(threads = it.threads + (room.id to Thread(letters = listOf(message)))) }

            room
        }
    }

    suspend fun markRead(roomId: String): Result<Unit> = calls.call { api.markRead(roomId) }.onSuccess {
        _state.update { it.changeRoom(roomId) { room -> room.copy(unread = false) } }
        refreshUnread()
    }

    suspend fun leave(roomId: String): Result<Unit> = calls.call { api.leave(roomId) }.onSuccess {
        _state.update { it.copy(rooms = it.rooms?.filter { room -> room.id != roomId }, threads = it.threads - roomId) }
        refreshUnread()
    }

    suspend fun edit(letter: LetterDto, body: String): Result<Unit> = calls.call { api.edit(letter.id, LetterBodyDto(body)) }.map { edited ->
        _state.update { state -> state.changeThread(letter.roomId) { thread -> thread.copy(letters = thread.letters.map { if (it.id == edited.id) edited else it }) } }
    }

    suspend fun delete(letter: LetterDto): Result<Unit> = calls.call { api.delete(letter.id) }.onSuccess {
        _state.update { state -> state.changeThread(letter.roomId) { thread -> thread.copy(letters = thread.letters.filter { it.id != letter.id }) } }
    }

    fun view(roomId: String) {
        _state.update { it.copy(viewing = roomId, viewers = if (it.viewing == roomId) it.viewers + 1 else 1) }
        live.view(roomId)
    }

    fun stopViewing(roomId: String) {
        val left = _state.updateAndGet {
            when {
                it.viewing != roomId -> it
                it.viewers > 1 -> it.copy(viewers = it.viewers - 1)
                else -> it.copy(viewing = null, viewers = 0)
            }
        }

        if (left.viewing != roomId) {
            live.stopViewing(roomId)
        }
    }
}
