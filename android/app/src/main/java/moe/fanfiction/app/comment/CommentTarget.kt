package moe.fanfiction.app.comment

import androidx.annotation.Keep
import androidx.annotation.StringRes
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R

@Keep
enum class CommentKind(
    val place: String,
    val family: String,
    val report: String,
    @StringRes val page: Int,
    @StringRes val heading: Int = R.string.comment_comments,
) {
    Story("fanfics", "fanfic-comments", "fanfic_comment", R.string.comment_page_story),
    Chapter("fanfic-chapters", "chapter-comments", "chapter_comment", R.string.comment_page_chapter, R.string.comment_comments_on_chapter),
    Universe("universes", "universe-comments", "universe_comment", R.string.comment_page_universe),
    Lore("lore", "lore-comments", "lore_page_comment", R.string.comment_page_lore, R.string.comment_comments_on_page),
    Character("characters", "character-comments", "character_comment", R.string.comment_page_character),
    Announcement("announcements", "announcement-comments", "announcement_comment", R.string.comment_page_announcement),
    Suggestion("suggestions", "suggestion-comments", "suggestion_comment", R.string.comment_page_suggestion),
}

data class CommentTarget(val kind: CommentKind, val id: String, val storyId: String = "")

fun pageOf(target: CommentTarget, chapterNumber: Int): Destination {
    (val kind, val id, val storyId) = target

    return when (kind) {
        CommentKind.Story -> Destination.Story(id)
        CommentKind.Chapter -> Destination.Chapter(storyId, chapterNumber)
        CommentKind.Universe -> Destination.Universe(id)
        CommentKind.Lore -> Destination.Lore(id)
        CommentKind.Character -> Destination.Character(id)
        CommentKind.Announcement -> Destination.Announcement(id)
        CommentKind.Suggestion -> Destination.Suggestion(id)
    }
}
