package moe.fanfiction.app.inbox

import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.ui.words

private val verbs = mapOf(
    "mention" to R.string.inbox_mentioned_you,
    "comment_liked" to R.string.inbox_liked_comment,
    "content_edited" to R.string.inbox_edited_comment,
    "fanfic_commented" to R.string.inbox_commented_story,
    "fanfic_comment_reply" to R.string.inbox_replied_comment,
    "fanfic_comment_liked" to R.string.inbox_liked_comment,
    "chapter_commented" to R.string.inbox_commented_chapter,
    "chapter_comment_reply" to R.string.inbox_replied_comment,
    "story_updated" to R.string.inbox_posted_chapter,
    "author_posted" to R.string.inbox_posted_story,
    "series_updated" to R.string.inbox_added_to_series,
    "fandom_story" to R.string.inbox_filed_in_fandom,
    "universe_story" to R.string.inbox_filed_in_universe,
    "universe_lore" to R.string.inbox_added_lore,
    "universe_character" to R.string.inbox_added_character,
    "character_story" to R.string.inbox_wrote_with_character,
    "pairing_story" to R.string.inbox_wrote_with_relationship,
    "universe_commented" to R.string.inbox_commented_universe,
    "universe_comment_reply" to R.string.inbox_replied_comment,
    "lore_commented" to R.string.inbox_commented_lore,
    "lore_comment_reply" to R.string.inbox_replied_comment,
    "character_commented" to R.string.inbox_commented_character,
    "character_comment_reply" to R.string.inbox_replied_comment,
    "announcement_commented" to R.string.inbox_commented_announcement,
    "announcement_comment_reply" to R.string.inbox_replied_comment,
    "story_inspired" to R.string.inbox_wrote_inspired,
    "chat_message" to R.string.inbox_sent_letter,
    "story_refiled" to R.string.inbox_moved_story,
    "character_removed" to R.string.inbox_took_character,
    "report" to R.string.inbox_sent_report,
    "report_resolved" to R.string.inbox_dealt_with_report,
    "suggestion_made" to R.string.inbox_made_suggestion,
    "suggestion_done" to R.string.inbox_marked_suggestion_done,
    "suggestion_commented" to R.string.inbox_commented_suggestion,
    "suggestion_comment_reply" to R.string.inbox_replied_comment,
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

fun notificationSentence(notification: NotificationDto): Words {
    if (notification.type == "characters_ready") {
        return words(R.string.inbox_characters_ready, if (notification.message.isEmpty()) words(R.string.inbox_your_fandom) else Said(notification.message))
    }

    val unnamed = if (notification.type == "report_resolved") R.string.inbox_a_moderator else R.string.inbox_someone
    val name = notification.actor.displayName.ifEmpty { notification.actor.username }
    val actor = if (name.isEmpty()) words(unnamed) else Said(name)

    if (notification.type == "chat_message" && notification.count > 1) {
        return words(R.string.inbox_sent_letters, actor, plainPluralWords(R.plurals.inbox_letters, notification.count))
    }

    val verb = words(verbs[notification.type] ?: R.string.inbox_did_something)

    return if (notification.count > 1) words(R.string.inbox_actor_and_others_did, actor, notification.count - 1, verb) else Joined(listOf(actor, verb))
}

fun notificationDetail(notification: NotificationDto): Words =
    Said(if (notification.type == "characters_ready") "" else notification.message)

fun notificationDestination(notification: NotificationDto): Destination {
    val kind = notification.referenceType.substringBefore(':')
    val child = notification.referenceType.substringAfter(':', "")
    val id = notification.referenceId

    return when {
        kind == "report" -> Destination.Staff("reports")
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
