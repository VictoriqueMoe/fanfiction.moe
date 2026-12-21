package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class NewFandomDto(val name: String, @SerialName("media_type") val mediaType: String, @SerialName("different_work") val differentWork: Boolean = false)

@Serializable
data class NewCharacterDto(
    val name: String,
    @SerialName("is_original") val isOriginal: Boolean,
    @SerialName("category_id") val categoryId: String? = null,
    @SerialName("new_fandom") val newFandom: Int? = null,
)

@Serializable
data class CharacterChoiceDto(val id: String? = null, val new: NewCharacterDto? = null)

@Serializable
data class PairingChoiceDto(val kind: String, val side: Boolean, val members: List<Int>)

@Serializable
data class StorySaveDto(
    val title: String,
    val summary: String,
    val notes: String,
    val rating: String,
    val warnings: List<String>,
    val language: String,
    val status: String,
    @SerialName("is_oneshot") val isOneshot: Boolean,
    val visibility: String,
    @SerialName("allow_download") val allowDownload: Boolean,
    val anonymous: Boolean,
    @SerialName("cover_caption") val coverCaption: String,
    @SerialName("category_ids") val categoryIds: List<String>,
    @SerialName("new_fandoms") val newFandoms: List<NewFandomDto>,
    val characters: List<CharacterChoiceDto>,
    val pairings: List<PairingChoiceDto>,
    val genres: List<String>,
    val tags: List<String>,
    @SerialName("inspired_by_ids") val inspiredByIds: List<String>,
    val body: String? = null,
    @SerialName("chapter_title") val chapterTitle: String? = null,
    @SerialName("chapter_notes_before") val chapterNotesBefore: String? = null,
    @SerialName("chapter_notes_after") val chapterNotesAfter: String? = null,
)

@Serializable
data class ChapterSaveDto(
    val title: String,
    val body: String,
    @SerialName("notes_before") val notesBefore: String,
    @SerialName("notes_after") val notesAfter: String,
    @SerialName("show_as_update") val showAsUpdate: Boolean? = null,
)

@Serializable
data class UrlsDto(val urls: List<String> = emptyList())

@Serializable
data class ImageDto(@SerialName("image_url") val imageUrl: String = "")

@Serializable
data class PositionDto(val position: Int)

@Serializable
data class TagDto(val tag: String = "", @SerialName("story_count") val storyCount: Int = 0, @SerialName("hidden_count") val hiddenCount: Int = 0)

@Serializable
data class TagsDto(val tags: List<TagDto> = emptyList())

@Serializable
data class FandomsDto(val categories: List<FandomDto> = emptyList())

@Serializable
data class UniversesDto(val universes: List<FandomDto> = emptyList())

@Serializable
data class NewUniverseDto(val name: String, val overview: String = "", @SerialName("cover_caption") val coverCaption: String = "")

@Serializable
data class NewUniverseNameDto(val name: String)

@Serializable
data class CharacterSaveDto(val name: String, val description: String, val backstory: String, @SerialName("is_open") val isOpen: Boolean)

@Serializable
data class RelatedDto(@SerialName("related_id") val relatedId: String, val label: String)

@Serializable
data class RelationshipsDto(val relationships: List<RelatedDto>)

@Serializable
data class UniverseSaveDto(
    val name: String,
    val tagline: String,
    val overview: String,
    @SerialName("cover_caption") val coverCaption: String,
    @SerialName("is_open") val isOpen: Boolean,
)

@Serializable
data class LoreSaveDto(val title: String, val body: String)

@Serializable
data class LoreOrderDto(@SerialName("page_ids") val pageIds: List<String>)

@Serializable
data class NamesDto(val names: List<String> = emptyList())

@Serializable
class NothingDto

@Serializable
data class SeriesSaveDto(
    val title: String,
    val summary: String,
    @SerialName("cover_caption") val coverCaption: String,
    @SerialName("is_complete") val isComplete: Boolean,
)

@Serializable
data class SeriesStoryDto(@SerialName("fanfic_id") val storyId: String)

@Serializable
data class SeriesOrderDto(@SerialName("fanfic_ids") val storyIds: List<String>)

@Serializable
data class ImportedStoryDto(val id: String = "", val title: String = "", val chapters: Int = 0, val notes: List<String> = emptyList())

@Serializable
data class ImportFailureDto(val title: String = "", val reason: String = "")

@Serializable
data class ImportResultDto(val format: String = "", val stories: List<ImportedStoryDto> = emptyList(), val failed: List<ImportFailureDto> = emptyList())
