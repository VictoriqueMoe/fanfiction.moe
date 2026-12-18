package moe.fanfiction.app.net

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
import moe.fanfiction.app.net.dto.NotificationDto
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener

@Serializable
private data class LiveMessageDto(val type: String = "", val data: JsonElement = JsonNull)

sealed interface LiveEvent {
    data object Opened : LiveEvent

    data class Notification(val notification: NotificationDto) : LiveEvent

    data class Unread(val count: Int) : LiveEvent

    data class CharacterDetails(val characterId: String) : LiveEvent
}

fun liveEvent(text: String): LiveEvent? = try {
    val message = siteJson.decodeFromString<LiveMessageDto>(text)

    when (message.type) {
        "notification" -> LiveEvent.Notification(siteJson.decodeFromJsonElement(message.data))
        "unread_count" -> LiveEvent.Unread(siteJson.decodeFromJsonElement<CountDto>(message.data).count)
        "character_details" -> LiveEvent.CharacterDetails(siteJson.decodeFromJsonElement<CharacterEventDto>(message.data).characterId)
        else -> null
    }
} catch (_: SerializationException) {
    null
}

fun reconnectDelay(attempt: Int, random: Random = Random): Duration {
    val longest = minOf(30.0, Math.pow(2.0, attempt.toDouble()))

    return (random.nextDouble() * longest).seconds
}

@Singleton
class LiveConnection @Inject constructor(private val client: OkHttpClient, private val inbox: InboxRepository) {
    private val _notifications = MutableSharedFlow<NotificationDto>(extraBufferCapacity = 16)

    private val _characterDetails = MutableSharedFlow<String>(extraBufferCapacity = 16)

    val notifications: SharedFlow<NotificationDto> = _notifications
    val characterDetails: SharedFlow<String> = _characterDetails

    suspend fun stayConnected() {
        var attempt = 0

        while (true) {
            connection().collect { event ->
                when (event) {
                    LiveEvent.Opened -> {
                        attempt = 0
                        inbox.refreshUnread()
                    }
                    is LiveEvent.Notification -> _notifications.emit(event.notification)
                    is LiveEvent.Unread -> inbox.setUnread(event.count)
                    is LiveEvent.CharacterDetails -> _characterDetails.emit(event.characterId)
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
        val socket = client.newWebSocket(
            request,
            object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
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

        awaitClose { socket.close(1000, null) }
    }
}
