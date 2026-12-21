package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CategoryDto(val id: String, val name: String, val kind: String = "")

@Serializable
data class CharacterDto(
    val id: String,
    val name: String,
    @SerialName("is_original") val isOriginal: Boolean = false,
    @SerialName("fan_made") val fanMade: Boolean = false,
    @SerialName("category_id") val categoryId: String? = null,
)

@Serializable
data class PairingDto(
    val kind: String,
    val side: Boolean = false,
    @SerialName("character_ids") val characterIds: List<String> = emptyList(),
)

@Serializable
data class ReadingStateDto(
    @SerialName("chapter_number") val chapterNumber: Int = 0,
    @SerialName("read_through") val readThrough: Int = 0,
)

@Serializable
data class StoryDto(
    val id: String,
    val title: String,
    val author: UserDto? = null,
    val anonymous: Boolean = false,
    val summary: String = "",
    val rating: String = "not_rated",
    val warnings: List<String> = emptyList(),
    val language: String = "",
    val status: String = "",
    @SerialName("is_oneshot") val isOneshot: Boolean = false,
    @SerialName("cover_image_url") val coverImageUrl: String? = null,
    @SerialName("cover_thumbnail_url") val coverThumbnailUrl: String? = null,
    val categories: List<CategoryDto> = emptyList(),
    val characters: List<CharacterDto> = emptyList(),
    val pairings: List<PairingDto> = emptyList(),
    val genres: List<String> = emptyList(),
    @SerialName("word_count") val wordCount: Int = 0,
    @SerialName("chapter_count") val chapterCount: Int = 0,
    @SerialName("updated_at") val updatedAt: String = "",
    @SerialName("viewer_reading") val viewerReading: ReadingStateDto? = null,
)

@Serializable
data class FacetsDto(
    val category: Map<String, Int> = emptyMap(),
    val language: Map<String, Int> = emptyMap(),
    val genre: Map<String, Int> = emptyMap(),
    val status: Map<String, Int> = emptyMap(),
    val rating: Map<String, Int> = emptyMap(),
    val length: Map<String, Int> = emptyMap(),
    @SerialName("category_names") val categoryNames: Map<String, String> = emptyMap(),
)

@Serializable
data class StoryListDto(
    val fanfics: List<StoryDto> = emptyList(),
    val total: Int = 0,
    @SerialName("total_capped") val totalCapped: Boolean = false,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
    @SerialName("hidden_capped") val hiddenCapped: Boolean = false,
    val facets: FacetsDto? = null,
)

@Serializable
data class ChapterSummaryDto(
    val id: String,
    @SerialName("chapter_number") val chapterNumber: Int,
    val title: String = "",
    @SerialName("word_count") val wordCount: Int = 0,
    @SerialName("comment_count") val commentCount: Int = 0,
    @SerialName("waiting_pictures") val waitingPictures: Int = 0,
)

@Serializable
data class SeriesPartDto(
    val id: String,
    val title: String = "",
    val position: Int = 0,
    @SerialName("part_count") val partCount: Int = 0,
)

@Serializable
data class InspirationDto(
    val id: String,
    val title: String = "",
    val author: UserDto? = null,
    val anonymous: Boolean = false,
)

@Serializable
data class InspiredDto(
    val stories: List<InspirationDto> = emptyList(),
    val total: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
)

@Serializable
data class StoryDetailDto(
    val id: String,
    val title: String,
    val author: UserDto? = null,
    val anonymous: Boolean = false,
    val summary: String = "",
    val notes: String = "",
    val rating: String = "not_rated",
    val warnings: List<String> = emptyList(),
    val language: String = "",
    val status: String = "",
    val visibility: String = "",
    @SerialName("is_oneshot") val isOneshot: Boolean = false,
    @SerialName("cover_image_url") val coverImageUrl: String? = null,
    val categories: List<CategoryDto> = emptyList(),
    val characters: List<CharacterDto> = emptyList(),
    val pairings: List<PairingDto> = emptyList(),
    val genres: List<String> = emptyList(),
    @SerialName("word_count") val wordCount: Int = 0,
    @SerialName("chapter_count") val chapterCount: Int = 0,
    val chapters: List<ChapterSummaryDto> = emptyList(),
    @SerialName("reading_progress") val readingProgress: Int = 0,
    @SerialName("read_through") val readThrough: Int = 0,
    val tags: List<String> = emptyList(),
    @SerialName("cover_thumbnail_url") val coverThumbnailUrl: String? = null,
    @SerialName("cover_caption") val coverCaption: String = "",
    @SerialName("view_count") val viewCount: Int = 0,
    @SerialName("comment_count") val commentCount: Int = 0,
    @SerialName("kudos_count") val kudosCount: Int = 0,
    @SerialName("bookmark_count") val bookmarkCount: Int = 0,
    @SerialName("published_at") val publishedAt: String? = null,
    @SerialName("updated_at") val updatedAt: String = "",
    @SerialName("edited_at") val editedAt: String = "",
    @SerialName("allow_download") val allowDownload: Boolean = false,
    @SerialName("allow_kudos") val allowKudos: Boolean = false,
    @SerialName("viewer_blocked") val viewerBlocked: Boolean = false,
    @SerialName("viewer_kudos") val viewerKudos: Boolean = false,
    @SerialName("viewer_bookmark") val viewerBookmark: BookmarkDto? = null,
    @SerialName("viewer_subscribed") val viewerSubscribed: Boolean = false,
    val series: List<SeriesPartDto> = emptyList(),
    @SerialName("inspired_by") val inspiredBy: List<InspirationDto> = emptyList(),
    @SerialName("can_edit") val canEdit: Boolean = false,
    @SerialName("can_add_chapter") val canAddChapter: Boolean = false,
)

@Serializable
data class ChapterDto(
    val id: String,
    @SerialName("chapter_number") val chapterNumber: Int,
    val title: String = "",
    val body: String = "",
    @SerialName("notes_before") val notesBefore: String = "",
    @SerialName("notes_after") val notesAfter: String = "",
    @SerialName("word_count") val wordCount: Int = 0,
    @SerialName("has_prev") val hasPrev: Boolean = false,
    @SerialName("has_next") val hasNext: Boolean = false,
)

@Serializable
data class ChapterRefDto(
    @SerialName("fanfic_id") val storyId: String,
    @SerialName("chapter_number") val chapterNumber: Int,
)

@Serializable
data class ReadingItemDto(
    val fanfic: StoryDto,
    @SerialName("chapter_number") val chapterNumber: Int = 0,
    @SerialName("read_through") val readThrough: Int = 0,
)

@Serializable
data class ReadingListDto(val items: List<ReadingItemDto> = emptyList())

@Serializable
data class PlaceDto(@SerialName("chapter_number") val chapterNumber: Int)

@Serializable
data class ReadCheckDto(@SerialName("turnstile_token") val turnstileToken: String)

@Serializable
data class LanguageDto(val code: String = "", val name: String = "")

@Serializable
data class LanguagesDto(val languages: List<LanguageDto> = emptyList())
