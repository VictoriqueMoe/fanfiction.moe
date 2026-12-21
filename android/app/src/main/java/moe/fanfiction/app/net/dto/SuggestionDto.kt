package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class SuggestionDto(
    val id: String = "",
    val author: UserDto = UserDto(),
    val body: String = "",
    val status: String = "",
    @SerialName("comment_count") val commentCount: Int = 0,
    @SerialName("edited_at") val editedAt: String = "",
    @SerialName("created_at") val createdAt: String = "",
)

@Serializable
data class SuggestionListDto(val suggestions: List<SuggestionDto> = emptyList(), val total: Int = 0)

@Serializable
data class SuggestionBodyDto(val body: String)

@Serializable
data class SuggestionStatusDto(val status: String)
