package moe.fanfiction.app.inbox

import moe.fanfiction.app.Destination
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.net.dto.NotificationDto

private val verbs = mapOf(
    "mention" to "mentioned you",
    "comment_liked" to "liked your comment",
    "content_edited" to "edited your comment",
    "fanfic_commented" to "commented on your story",
    "fanfic_comment_reply" to "replied to your comment",
    "fanfic_comment_liked" to "liked your comment",
    "chapter_commented" to "commented on your chapter",
    "chapter_comment_reply" to "replied to your comment",
    "story_updated" to "posted a new chapter of a story you follow",
    "author_posted" to "posted a new story",
    "series_updated" to "added a story to a series you follow",
    "fandom_story" to "filed a new story in a fandom you follow",
    "universe_story" to "filed a new story in a universe you follow",
    "universe_lore" to "added a lore page to a universe you follow",
    "universe_character" to "added a character to a universe you follow",
    "character_story" to "wrote a story with a character you follow",
    "pairing_story" to "wrote a story with a relationship you follow",
    "universe_commented" to "commented on your universe",
    "universe_comment_reply" to "replied to your comment",
    "lore_commented" to "commented on your lore page",
    "lore_comment_reply" to "replied to your comment",
    "character_commented" to "commented on your character",
    "character_comment_reply" to "replied to your comment",
    "announcement_commented" to "commented on your announcement",
    "announcement_comment_reply" to "replied to your comment",
    "story_inspired" to "wrote a story inspired by yours",
    "chat_message" to "sent you a letter",
    "story_refiled" to "moved your story to another fandom",
    "character_removed" to "took a character off your story",
    "report" to "sent a report",
    "report_resolved" to "dealt with your report",
    "suggestion_made" to "made a suggestion",
    "suggestion_done" to "marked your suggestion as done",
    "suggestion_commented" to "commented on your suggestion",
    "suggestion_comment_reply" to "replied to your comment",
)

private val pages = mapOf(
    "category" to "/categories",
    "chapter" to "/chapters",
    "chapter_comment" to "/chapters",
    "universe" to "/universes",
    "universe_comment" to "/universes",
    "lore_page" to "/lore",
    "lore_page_comment" to "/lore",
    "character" to "/characters",
    "character_comment" to "/characters",
    "announcement" to "/announcements",
    "announcement_comment" to "/announcements",
    "suggestion" to "/suggestions",
    "suggestion_comment" to "/suggestions",
    "chat_message" to "/messages",
)

fun notificationSentence(notification: NotificationDto): String {
    if (notification.type == "characters_ready") {
        return "The characters for ${notification.message.ifEmpty { "your fandom" }} are ready to pick"
    }

    val unnamed = if (notification.type == "report_resolved") "A moderator" else "Someone"
    val actor = notification.actor.displayName.ifEmpty { notification.actor.username }.ifEmpty { unnamed }

    if (notification.type == "chat_message" && notification.count > 1) {
        return "$actor sent you ${notification.count} letters"
    }

    val others = if (notification.count > 1) " and ${notification.count - 1} more" else ""

    return "$actor$others ${verbs[notification.type] ?: "did something on the site"}"
}

fun notificationDetail(notification: NotificationDto): String =
    if (notification.type == "characters_ready") "" else notification.message

fun notificationDestination(notification: NotificationDto): Destination {
    val kind = notification.referenceType.substringBefore(':')
    val child = notification.referenceType.substringAfter(':', "")
    val id = notification.referenceId

    return when {
        kind == "report" -> Destination.OnSite("/admin/reports")
        kind == "report_resolved" -> Destination.Inbox
        kind == "chapter" -> Destination.ChapterLink(id)
        kind == "fanfic" -> Destination.Story(id)
        else -> {
            val anchor = if (kind == "chat_message") "message" else "comment"
            val page = "${pages[kind] ?: "/stories"}/$id"
            destinationOf(if (child.isEmpty()) page else "$page#$anchor-$child")
        }
    }
}
