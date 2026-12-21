package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class BookmarkDto(
    val notes: String = "",
    @SerialName("is_private") val isPrivate: Boolean = true,
    @SerialName("is_rec") val isRec: Boolean = false,
)

@Serializable
data class BookmarkItemDto(val fanfic: StoryDto, val bookmark: BookmarkDto)

@Serializable
data class BookmarkListDto(
    val bookmarks: List<BookmarkItemDto> = emptyList(),
    val total: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
)

@Serializable
data class SeriesDto(
    val id: String,
    val title: String = "",
    val author: UserDto = UserDto(),
    val summary: String = "",
    @SerialName("cover_image_url") val coverImageUrl: String? = null,
    @SerialName("cover_caption") val coverCaption: String = "",
    @SerialName("is_complete") val isComplete: Boolean = false,
    @SerialName("story_count") val storyCount: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
    val stories: List<StoryDto> = emptyList(),
    @SerialName("updated_at") val updatedAt: String = "",
)

@Serializable
data class SeriesListDto(val series: List<SeriesDto> = emptyList(), val total: Int = 0)

@Serializable
data class FollowedItemDto(
    val kind: String = "",
    val id: String = "",
    val title: String = "",
    val username: String = "",
)

@Serializable
data class FollowedListDto(
    val subscriptions: List<FollowedItemDto> = emptyList(),
    val counts: Map<String, Int> = emptyMap(),
    val total: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
)
