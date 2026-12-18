package moe.fanfiction.app.comment

import androidx.annotation.Keep
import moe.fanfiction.app.Destination

@Keep
enum class CommentKind(val place: String, val family: String, val report: String, val page: String, val heading: String = "Comments") {
    Story("fanfics", "fanfic-comments", "fanfic_comment", "story"),
    Chapter("fanfic-chapters", "chapter-comments", "chapter_comment", "chapter", "Comments on this chapter"),
    Universe("universes", "universe-comments", "universe_comment", "universe"),
    Lore("lore", "lore-comments", "lore_page_comment", "lore page", "Comments on this page"),
    Character("characters", "character-comments", "character_comment", "character"),
    Announcement("announcements", "announcement-comments", "announcement_comment", "announcement"),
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
    }
}
