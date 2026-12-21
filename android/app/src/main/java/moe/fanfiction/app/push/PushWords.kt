package moe.fanfiction.app.push

import androidx.annotation.StringRes
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.ui.words

enum class PushChannel(val id: String, @StringRes val title: Int) {
    Replies("replies", R.string.push_channel_replies),
    Stories("stories", R.string.push_channel_stories),
    Messages("messages", R.string.push_channel_messages),
    Other("other", R.string.push_channel_other),
}

data class Push(val type: String, val id: Long, val count: Int)

private val stories = mapOf(
    "story_updated" to R.string.push_story_updated,
    "author_posted" to R.string.push_author_posted,
    "series_updated" to R.string.push_series_updated,
    "fandom_story" to R.string.push_fandom_story,
    "universe_story" to R.string.push_universe_story,
    "universe_lore" to R.string.push_universe_lore,
    "universe_character" to R.string.push_universe_character,
    "character_story" to R.string.push_character_story,
    "pairing_story" to R.string.push_pairing_story,
)

private val others = mapOf(
    "content_edited" to R.string.push_content_edited,
    "story_inspired" to R.string.push_story_inspired,
    "story_refiled" to R.string.push_story_refiled,
    "character_removed" to R.string.push_character_removed,
    "characters_ready" to R.string.push_characters_ready,
    "report" to R.string.push_report,
    "report_resolved" to R.string.push_report_resolved,
    "suggestion_made" to R.string.push_suggestion_made,
    "suggestion_done" to R.string.push_suggestion_done,
)

private val comments = mapOf(
    "fanfic_commented" to R.string.push_fanfic_commented,
    "chapter_commented" to R.string.push_chapter_commented,
    "universe_commented" to R.string.push_universe_commented,
    "lore_commented" to R.string.push_lore_commented,
    "character_commented" to R.string.push_character_commented,
    "announcement_commented" to R.string.push_announcement_commented,
    "suggestion_commented" to R.string.push_suggestion_commented,
)

fun pushOf(data: Map<String, String>): Push? {
    val type = data["type"] ?: return null
    val id = data["id"]?.toLongOrNull() ?: return null

    return Push(type, id, data["count"]?.toIntOrNull() ?: 1)
}

fun shortSentence(push: Push): Words = when {
    push.type == "chat_message" && push.count > 1 -> plainPluralWords(R.plurals.push_new_letters, push.count)
    push.type == "chat_message" -> words(R.string.push_new_letter)
    push.type == "mention" -> words(R.string.push_someone_mentioned)
    push.type.endsWith("comment_liked") -> words(R.string.push_someone_liked)
    push.type.endsWith("_comment_reply") -> words(R.string.push_someone_replied)
    else -> words(stories[push.type] ?: comments[push.type] ?: others[push.type] ?: R.string.push_new_notification)
}

fun channelOf(type: String): PushChannel = when {
    type == "chat_message" -> PushChannel.Messages
    type in stories -> PushChannel.Stories
    type == "mention" || type in comments || type.endsWith("comment_liked") || type.endsWith("_comment_reply") -> PushChannel.Replies
    else -> PushChannel.Other
}
