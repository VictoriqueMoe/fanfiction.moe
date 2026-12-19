package moe.fanfiction.app

import kotlinx.serialization.Serializable
import moe.fanfiction.app.comment.CommentKind

@Serializable
data object HomeRoute

@Serializable
data object LoginRoute

@Serializable
data object TwoFactorRoute

@Serializable
data object InboxRoute

@Serializable
data object MenuRoute

@Serializable
data object LanguagesRoute

@Serializable
data object BrowseRoute

@Serializable
data class KindRoute(val slug: String)

@Serializable
data object NoFandomRoute

@Serializable
data class FandomRoute(val id: String)

@Serializable
data class CastRoute(val fandomId: String)

@Serializable
data class SearchRoute(
    val q: String = "",
    val tag: String = "",
    val category: String = "",
    val language: String = "",
    val genre: String = "",
    val status: String = "",
    val rating: String = "",
    val length: String = "",
)

@Serializable
data class ShelfRoute(val tab: String = "")

@Serializable
data class CharacterRoute(val id: String)

@Serializable
data class SeriesRoute(val id: String)

@Serializable
data class ProfileRoute(val username: String, val tab: String = "")

@Serializable
data object UniversesRoute

@Serializable
data class UniverseRoute(val id: String, val tab: String = "")

@Serializable
data class LoreRoute(val pageId: String)

@Serializable
data object AnnouncementsRoute

@Serializable
data class AnnouncementRoute(val id: String)

@Serializable
data class CommentsRoute(
    val kind: CommentKind,
    val id: String,
    val comment: String = "",
    val storyId: String = "",
    val number: Int = 0,
    val title: String = "",
)

@Serializable
data class StoryRoute(val id: String)

@Serializable
data class ChapterRoute(val storyId: String, val number: Int, val fromEnd: Boolean = false)

@Serializable
data class WholeStoryRoute(val storyId: String)
