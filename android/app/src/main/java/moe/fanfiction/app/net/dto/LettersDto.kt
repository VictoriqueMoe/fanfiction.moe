package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class RoomDto(
    val id: String = "",
    val members: List<UserDto> = emptyList(),
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("last_message_at") val lastMessageAt: String = "",
    @SerialName("other_read_at") val otherReadAt: String = "",
    val unread: Boolean = false,
)

@Serializable
data class RoomsDto(val rooms: List<RoomDto> = emptyList())

@Serializable
data class QuotedLetterDto(
    val id: String = "",
    @SerialName("sender_id") val senderId: String = "",
    @SerialName("sender_name") val senderName: String = "",
    val body: String = "",
)

@Serializable
data class LetterDto(
    val id: String = "",
    @SerialName("room_id") val roomId: String = "",
    val sender: UserDto = UserDto(),
    val body: String = "",
    @SerialName("created_at") val createdAt: String = "",
    val media: List<MediaDto> = emptyList(),
    @SerialName("reply_to") val replyTo: QuotedLetterDto? = null,
    @SerialName("edited_at") val editedAt: String = "",
    @SerialName("client_nonce") val clientNonce: String = "",
)

@Serializable
data class LettersDto(val messages: List<LetterDto> = emptyList(), val limit: Int = 0)

@Serializable
data class ResolvedDto(val room: RoomDto? = null, val recipient: UserDto = UserDto())

@Serializable
data class FirstLetterDto(val room: RoomDto = RoomDto(), val message: LetterDto = LetterDto())

@Serializable
data class LetterBodyDto(val body: String)

@Serializable
data class RoomRefDto(@SerialName("room_id") val roomId: String = "")

@Serializable
data class LetterGoneDto(@SerialName("room_id") val roomId: String = "", @SerialName("message_id") val messageId: String = "")

@Serializable
data class RoomCountDto(@SerialName("room_id") val roomId: String = "", val total: Int = 0)

@Serializable
data class ReadReceiptDto(
    @SerialName("room_id") val roomId: String = "",
    @SerialName("user_id") val userId: String = "",
    @SerialName("read_at") val readAt: String = "",
)
