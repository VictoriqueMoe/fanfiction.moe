package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class SimilarDto(val id: String = "", val name: String = "", @SerialName("media_type") val mediaType: String = "")

@Serializable
data class WaitingFandomDto(
    val id: String = "",
    val name: String = "",
    @SerialName("media_type") val mediaType: String = "",
    val status: String = "",
    @SerialName("created_by") val createdBy: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("story_count") val storyCount: Int = 0,
    val similar: List<SimilarDto> = emptyList(),
)

@Serializable
data class WaitingFandomsDto(val categories: List<WaitingFandomDto> = emptyList(), val total: Int = 0)

@Serializable
data class WaitingCharacterDto(
    val id: String = "",
    val name: String = "",
    @SerialName("category_id") val categoryId: String = "",
    @SerialName("category_name") val categoryName: String = "",
    @SerialName("created_by") val createdBy: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("story_count") val storyCount: Int = 0,
    val similar: List<SimilarDto> = emptyList(),
)

@Serializable
data class WaitingCharactersDto(val characters: List<WaitingCharacterDto> = emptyList(), val total: Int = 0)

@Serializable
data class NameDto(val name: String)

@Serializable
data class MediaTypeDto(@SerialName("media_type") val mediaType: String)

@Serializable
data class IntoDto(@SerialName("into_id") val intoId: String)

@Serializable
data class MoveToDto(@SerialName("move_to_id") val moveToId: String)

@Serializable
data class CategoryIdDto(@SerialName("category_id") val categoryId: String)

@Serializable
data class FiledStoryDto(
    val id: String = "",
    val title: String = "",
    val status: String = "",
    @SerialName("author_username") val authorUsername: String = "",
    @SerialName("author_display_name") val authorDisplayName: String = "",
    val characters: List<String> = emptyList(),
)

@Serializable
data class FiledStoriesDto(val stories: List<FiledStoryDto> = emptyList(), val total: Int = 0)

@Serializable
data class SelectionDto(
    @SerialName("fanfic_ids") val storyIds: List<String>,
    val everything: Boolean,
    val author: String,
    val search: String,
)

@Serializable
data class StoryCharactersAskDto(val selection: SelectionDto, @SerialName("target_id") val targetId: String)

@Serializable
data class MovingCharacterDto(
    val id: String = "",
    val name: String = "",
    val official: Boolean = false,
    val status: String = "",
    @SerialName("story_count") val storyCount: Int = 0,
    val likely: List<String> = emptyList(),
)

@Serializable
data class StoryCharactersDto(val stories: Int = 0, val characters: List<MovingCharacterDto> = emptyList())

@Serializable
data class CharacterMatchDto(val id: String, @SerialName("into_id") val intoId: String?)

@Serializable
data class MoveStoriesDto(val selection: SelectionDto, @SerialName("target_id") val targetId: String, val characters: List<CharacterMatchDto>)

@Serializable
data class MovedDto(val moved: Int = 0)
