package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class MediaDto(
    val id: Int = 0,
    @SerialName("media_url") val mediaUrl: String = "",
    val filename: String = "",
)

@Serializable
data class CommentDto(
    val id: String = "",
    @SerialName("parent_id") val parentId: String? = null,
    val author: UserDto? = null,
    val body: String = "",
    val media: List<MediaDto> = emptyList(),
    @SerialName("like_count") val likeCount: Int = 0,
    @SerialName("user_liked") val userLiked: Boolean = false,
    @SerialName("is_author") val isAuthor: Boolean = false,
    val replies: List<CommentDto> = emptyList(),
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("updated_at") val updatedAt: String? = null,
)

@Serializable
data class CommentListDto(val comments: List<CommentDto> = emptyList(), val total: Int = 0)

@Serializable
data class LikerListDto(val likers: List<UserDto> = emptyList(), val total: Int = 0)

@Serializable
data class NewCommentDto(val body: String, @SerialName("parent_id") val parentId: String? = null)

@Serializable
data class CommentBodyDto(val body: String)

@Serializable
data class CreatedDto(val id: String = "")

@Serializable
data class LinkPreviewDto(
    val url: String = "",
    val type: String = "",
    val title: String = "",
    val description: String = "",
    val image: String = "",
    @SerialName("site_name") val siteName: String = "",
    @SerialName("video_id") val videoId: String = "",
)

@Serializable
data class GifImageDto(val url: String = "", val width: String = "", val height: String = "")

@Serializable
data class GifDto(val id: String = "", val title: String = "", val images: Map<String, GifImageDto> = emptyMap())

@Serializable
data class GifListDto(val data: List<GifDto> = emptyList())

@Serializable
data class GifFavouriteDto(
    @SerialName("giphy_id") val giphyId: String = "",
    val url: String = "",
    val title: String = "",
    @SerialName("preview_url") val previewUrl: String = "",
    val width: Int = 0,
    val height: Int = 0,
)

@Serializable
data class GifFavouritesDto(val data: List<GifFavouriteDto> = emptyList(), val total: Int = 0)
