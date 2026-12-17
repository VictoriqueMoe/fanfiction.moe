package moe.fanfiction.app.push

import moe.fanfiction.app.Destination

enum class PushChannel(val id: String, val title: String) {
    Replies("replies", "Replies and comments"),
    Stories("stories", "Stories you follow"),
    Messages("messages", "Messages"),
    Other("other", "Everything else"),
}

data class Push(val type: String, val id: Long, val count: Int)

private val stories = mapOf(
    "story_updated" to "New chapter in a story you follow",
    "author_posted" to "New story from a writer you follow",
    "series_updated" to "New story in a series you follow",
    "fandom_story" to "New story in a fandom you follow",
    "universe_story" to "New story in a universe you follow",
    "universe_lore" to "New lore page in a universe you follow",
    "universe_character" to "New character in a universe you follow",
    "character_story" to "New story with a character you follow",
    "pairing_story" to "New story with a relationship you follow",
)

private val others = mapOf(
    "content_edited" to "Your comment was edited",
    "story_inspired" to "Someone wrote a story inspired by yours",
    "story_refiled" to "Your story was moved to another fandom",
    "character_removed" to "A character was taken off your story",
    "characters_ready" to "Characters you were waiting for are ready to pick",
    "report" to "New report",
    "report_resolved" to "Your report was dealt with",
    "suggestion_made" to "New suggestion",
    "suggestion_done" to "Your suggestion was marked as done",
)

private val comments = mapOf(
    "fanfic_commented" to "New comment on your story",
    "chapter_commented" to "New comment on your chapter",
    "universe_commented" to "New comment on your universe",
    "lore_commented" to "New comment on your lore page",
    "character_commented" to "New comment on your character",
    "announcement_commented" to "New comment on your announcement",
    "suggestion_commented" to "New comment on your suggestion",
)

fun pushOf(data: Map<String, String>): Push? {
    val type = data["type"] ?: return null
    val id = data["id"]?.toLongOrNull() ?: return null

    return Push(type, id, data["count"]?.toIntOrNull() ?: 1)
}

fun shortSentence(push: Push): String = when {
    push.type == "chat_message" && push.count > 1 -> "${push.count} new letters"
    push.type == "chat_message" -> "New letter"
    push.type == "mention" -> "Someone mentioned you"
    push.type.endsWith("comment_liked") -> "Someone liked your comment"
    push.type.endsWith("_comment_reply") -> "Someone replied to your comment"
    else -> stories[push.type] ?: comments[push.type] ?: others[push.type] ?: "New notification"
}

fun channelOf(type: String): PushChannel = when {
    type == "chat_message" -> PushChannel.Messages
    type in stories -> PushChannel.Stories
    type == "mention" || type in comments || type.endsWith("comment_liked") || type.endsWith("_comment_reply") -> PushChannel.Replies
    else -> PushChannel.Other
}

fun pathOf(destination: Destination): String = when (destination) {
    is Destination.Story -> "/stories/${destination.id}"
    is Destination.Chapter -> "/stories/${destination.storyId}/chapters/${destination.number}"
    is Destination.ChapterLink -> "/chapters/${destination.chapterId}"
    is Destination.OnSite -> destination.path
}
