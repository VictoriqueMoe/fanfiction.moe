package moe.fanfiction.app

import kotlinx.serialization.Serializable

@Serializable
data object HomeRoute

@Serializable
data object LoginRoute

@Serializable
data object TwoFactorRoute

@Serializable
data object InboxRoute

@Serializable
data object LanguagesRoute

@Serializable
data class StoryRoute(val id: String)

@Serializable
data class ChapterRoute(val storyId: String, val number: Int)
