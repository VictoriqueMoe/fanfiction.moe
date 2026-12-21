package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class NotificationDto(
    val id: Long,
    val type: String,
    @SerialName("reference_id") val referenceId: String = "",
    @SerialName("reference_type") val referenceType: String = "",
    val actor: UserDto = UserDto(),
    val message: String = "",
    val read: Boolean = false,
    @SerialName("created_at") val createdAt: String = "",
    val count: Int = 1,
)

@Serializable
data class NotificationListDto(
    val notifications: List<NotificationDto> = emptyList(),
    val total: Int = 0,
    val limit: Int = 0,
    val offset: Int = 0,
)

@Serializable
data class CountDto(val count: Int = 0)

@Serializable
data class PhoneDto(@SerialName("installation_id") val installationId: String)
