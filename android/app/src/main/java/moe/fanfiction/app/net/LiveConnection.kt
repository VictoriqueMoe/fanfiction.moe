package moe.fanfiction.app.net

import java.util.concurrent.atomic.AtomicReference
import javax.inject.Inject
import javax.inject.Singleton
import kotlin.random.Random
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.decodeFromJsonElement
import kotlinx.serialization.Serializable
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.inbox.InboxRepository
import moe.fanfiction.app.net.dto.CharacterEventDto
import moe.fanfiction.app.net.dto.CountDto
import moe.fanfiction.app.net.dto.FandomEventDto
import moe.fanfiction.app.net.dto.LetterDto
import moe.fanfiction.app.net.dto.LetterGoneDto
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.ReadReceiptDto
import moe.fanfiction.app.net.dto.RoomCountDto
import moe.fanfiction.app.net.dto.RoomRefDto
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener

private const val JOIN_ROOM = "join_room"
private const val LEAVE_ROOM = "leave_room"

@Serializable
private data class LiveMessageDto(val type: String = "", val data: JsonElement = JsonNull)

@Serializable
private data class LiveFrameDto(val type: String, val data: RoomRefDto)

sealed interface LiveEvent {
    data object Opened : LiveEvent

    data class Notification(val notification: NotificationDto) : LiveEvent

    data class Unread(val count: Int) : LiveEvent

    data class CharacterDetails(val characterId: String) : LiveEvent

    data class FandomCharacters(val fandomId: String) : LiveEvent

    data class Letter(val letter: LetterDto) : LiveEvent

    data class LetterEdited(val letter: LetterDto) : LiveEvent

    data class LetterGone(val gone: LetterGoneDto) : LiveEvent

    data class RoomRead(val count: RoomCountDto) : LiveEvent

    data class RoomUnread(val count: RoomCountDto) : LiveEvent

    data class LettersSeen(val receipt: ReadReceiptDto) : LiveEvent

    data class RoomGone(val roomId: String) : LiveEvent
}

fun liveEvent(text: String): LiveEvent? = try {
    (val type, val data) = siteJson.decodeFromString<LiveMessageDto>(text)

    when (type) {
        "notification" -> LiveEvent.Notification(siteJson.decodeFromJsonElement(data))
        "unread_count" -> LiveEvent.Unread(siteJson.decodeFromJsonElement<CountDto>(data).count)
        "character_details" -> LiveEvent.CharacterDetails(siteJson.decodeFromJsonElement<CharacterEventDto>(data).characterId)
        "fandom_characters" -> LiveEvent.FandomCharacters(siteJson.decodeFromJsonElement<FandomEventDto>(data).fandomId)
        "chat_message" -> LiveEvent.Letter(siteJson.decodeFromJsonElement(data))
        "chat_message_edited" -> LiveEvent.LetterEdited(siteJson.decodeFromJsonElement(data))
        "chat_message_deleted" -> LiveEvent.LetterGone(siteJson.decodeFromJsonElement(data))
        "chat_read" -> LiveEvent.RoomRead(siteJson.decodeFromJsonElement(data))
        "chat_unread_bumped" -> LiveEvent.RoomUnread(siteJson.decodeFromJsonElement(data))
        "chat_read_receipt" -> LiveEvent.LettersSeen(siteJson.decodeFromJsonElement(data))
        "chat_room_deleted" -> LiveEvent.RoomGone(siteJson.decodeFromJsonElement<RoomRefDto>(data).roomId)
        else -> null
    }
} catch (_: SerializationException) {
    null
}

fun roomFrame(type: String, roomId: String): String = siteJson.encodeToString(LiveFrameDto(type, RoomRefDto(roomId)))

fun reconnectDelay(attempt: Int, random: Random = Random): Duration {
    val longest = minOf(30.0, Math.pow(2.0, attempt.toDouble()))

    return (random.nextDouble() * longest).seconds
}

@Singleton
class LiveConnection @Inject constructor(private val client: OkHttpClient, private val inbox: InboxRepository) {
    private val _notifications = MutableSharedFlow<NotificationDto>(extraBufferCapacity = 16)

    private val _characterDetails = MutableSharedFlow<String>(extraBufferCapacity = 16)
    private val _fandomCharacters = MutableSharedFlow<String>(extraBufferCapacity = 16)
    private val _letters = MutableSharedFlow<LiveEvent>(extraBufferCapacity = 16)
    private val viewed = AtomicReference<String?>(null)
    private val socket = AtomicReference<WebSocket?>(null)

    val notifications: SharedFlow<NotificationDto> = _notifications
    val characterDetails: SharedFlow<String> = _characterDetails
    val fandomCharacters: SharedFlow<String> = _fandomCharacters
    val letters: SharedFlow<LiveEvent> = _letters

    fun view(roomId: String) {
        val before = viewed.getAndSet(roomId)

        if (before != null && before != roomId) {
            socket.get()?.send(roomFrame(LEAVE_ROOM, before))
        }

        socket.get()?.send(roomFrame(JOIN_ROOM, roomId))
    }

    fun stopViewing(roomId: String) {
        if (viewed.compareAndSet(roomId, null)) {
            socket.get()?.send(roomFrame(LEAVE_ROOM, roomId))
        }
    }

    suspend fun stayConnected() {
        var attempt = 0

        while (true) {
            connection().collect { event ->
                when (event) {
                    LiveEvent.Opened -> {
                        attempt = 0
                        viewed.get()?.let { socket.get()?.send(roomFrame(JOIN_ROOM, it)) }
                        inbox.refreshUnread()
                        _letters.emit(event)
                    }
                    is LiveEvent.Notification -> _notifications.emit(event.notification)
                    is LiveEvent.Unread -> inbox.setUnread(event.count)
                    is LiveEvent.CharacterDetails -> _characterDetails.emit(event.characterId)
                    is LiveEvent.FandomCharacters -> _fandomCharacters.emit(event.fandomId)
                    else -> _letters.emit(event)
                }
            }

            delay(reconnectDelay(attempt))
            attempt++
        }
    }

    private fun connection() = callbackFlow {
        val request = Request.Builder()
            .url("${BuildConfig.BASE_URL}/api/v1/ws")
            .header("Origin", BuildConfig.SITE_ORIGIN)
            .build()
        val opened = client.newWebSocket(
            request,
            object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    socket.set(webSocket)
                    trySend(LiveEvent.Opened)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    liveEvent(text)?.let(::trySend)
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(code, null)
                    channel.close()
                }

                override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                    channel.close()
                }
            },
        )

        awaitClose {
            socket.compareAndSet(opened, null)
            opened.close(1000, null)
        }
    }
}
