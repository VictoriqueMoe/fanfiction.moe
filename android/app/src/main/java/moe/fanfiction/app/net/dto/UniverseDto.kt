package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class UniverseRowDto(
    val id: String = "",
    val name: String = "",
    val tagline: String = "",
    @SerialName("cover_image_url") val coverImageUrl: String = "",
    val owner: UserDto = UserDto(),
    @SerialName("story_count") val storyCount: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
    @SerialName("character_count") val characterCount: Int = 0,
)

@Serializable
data class UniverseListDto(val universes: List<UniverseRowDto> = emptyList(), val total: Int = 0)

@Serializable
data class LoreRowDto(
    val id: String = "",
    val title: String = "",
    @SerialName("updated_at") val updatedAt: String = "",
)

@Serializable
data class LoreListDto(val pages: List<LoreRowDto> = emptyList())

@Serializable
data class LorePageDto(
    val id: String = "",
    @SerialName("universe_id") val universeId: String = "",
    @SerialName("universe_name") val universeName: String = "",
    @SerialName("owner_id") val ownerId: String = "",
    val title: String = "",
    val body: String = "",
    @SerialName("updated_at") val updatedAt: String = "",
    val previous: LoreRowDto? = null,
    val next: LoreRowDto? = null,
)

@Serializable
data class AnnouncementDto(
    val id: String = "",
    val author: UserDto? = null,
    val title: String = "",
    val body: String = "",
    val excerpt: String = "",
    val pinned: Boolean = false,
    @SerialName("comment_count") val commentCount: Int = 0,
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("updated_at") val updatedAt: String = "",
)

@Serializable
data class AnnouncementListDto(val announcements: List<AnnouncementDto> = emptyList(), val total: Int = 0)

@Serializable
data class LatestAnnouncementDto(val announcement: AnnouncementDto? = null)
