package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class FandomKindDto(
    val slug: String = "",
    val name: String = "",
    @SerialName("category_count") val categoryCount: Int = 0,
    @SerialName("story_count") val storyCount: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
)

@Serializable
data class BrowseDto(
    @SerialName("media_types") val kinds: List<FandomKindDto> = emptyList(),
    val universes: FandomKindDto = FandomKindDto(),
    @SerialName("no_fandom") val noFandom: FandomKindDto = FandomKindDto(),
)

@Serializable
data class FandomRowDto(
    val id: String,
    val name: String = "",
    val status: String = "",
    @SerialName("story_count") val storyCount: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
    @SerialName("follower_count") val followerCount: Int = 0,
)

@Serializable
data class FandomListDto(
    @SerialName("media_type") val kind: FandomKindDto = FandomKindDto(),
    val categories: List<FandomRowDto> = emptyList(),
    val total: Int = 0,
)

@Serializable
data class FandomDto(
    val id: String,
    val name: String = "",
    val kind: String = "",
    @SerialName("media_type") val mediaType: String? = null,
    val aliases: List<String> = emptyList(),
    val status: String = "",
    @SerialName("merged_into") val mergedInto: String? = null,
)

@Serializable
data class CastMemberDto(
    val id: String,
    val name: String = "",
    @SerialName("is_original") val isOriginal: Boolean = false,
    @SerialName("fan_made") val fanMade: Boolean = false,
    val aliases: List<String> = emptyList(),
)

@Serializable
data class CastDto(val characters: List<CastMemberDto> = emptyList())

@Serializable
data class GenresDto(val genres: List<String> = emptyList())

@Serializable
data class SearchResultDto(
    val type: String = "",
    val id: String = "",
    @SerialName("parent_title") val parentTitle: String? = null,
    val title: String = "",
    val url: String = "",
    val author: UserDto = UserDto(),
    @SerialName("story_count") val storyCount: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
)

@Serializable
data class SearchResultsDto(val results: List<SearchResultDto> = emptyList())

@Serializable
data class FollowingDto(val subscribed: Boolean = false)
