package moe.fanfiction.app.inbox

import java.io.File
import moe.fanfiction.app.Destination
import moe.fanfiction.app.english
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

private const val ROOM = "0b8f4c9e-6a51-4f1e-9d0a-2f6f1f0f7a11"

class NotificationWordsTest {
    private val wren = UserDto(id = "1", username = "wren", displayName = "Wren")

    private fun note(type: String, referenceType: String = "fanfic", actor: UserDto = wren, message: String = "", count: Int = 1, reference: String = "r1") =
        NotificationDto(id = 7, type = type, referenceId = reference, referenceType = referenceType, actor = actor, message = message, count = count)

    @Test
    fun `every kind of notification the server has gets a sentence of its own`() {
        val types = Regex("NotificationType = \"([a-z_]+)\"").findAll(File("../../internal/dto/notification.go").readText()).map { it.groupValues[1] }.toList()

        assertTrue(types.size > 30)
        for (type in types) {
            assertNotEquals("$type has no sentence", Joined(listOf(Said("Wren"), words(R.string.inbox_did_something))), notificationSentence(note(type)))
        }
    }

    @Test
    fun `a kind the app does not know yet still reads as a sentence`() {
        assertEquals(Joined(listOf(Said("Wren"), words(R.string.inbox_did_something))), notificationSentence(note("brand_new")))
    }

    @Test
    fun `several at once are counted`() {
        assertEquals(
            words(R.string.inbox_actor_and_others_did, Said("Wren"), 3, words(R.string.inbox_liked_comment)),
            notificationSentence(note("comment_liked", count = 4)),
        )
        assertEquals(
            words(R.string.inbox_sent_letters, Said("Wren"), pluralWords(R.plurals.inbox_letters, 2)),
            notificationSentence(note("chat_message", count = 2)),
        )
        assertEquals(Joined(listOf(Said("Wren"), words(R.string.inbox_sent_letter))), notificationSentence(note("chat_message")))
        assertEquals("Wren did something on the site", english(notificationSentence(note("brand_new"))))
        assertEquals("Wren and 3 more liked your comment", english(notificationSentence(note("comment_liked", count = 4))))
        assertEquals("Wren sent you 2 letters", english(notificationSentence(note("chat_message", count = 2))))
        assertEquals("Wren sent you a letter", english(notificationSentence(note("chat_message"))))
        assertEquals("Someone posted a new chapter of a story you follow", english(notificationSentence(note("story_updated", actor = UserDto()))))
        assertEquals("A moderator dealt with your report", english(notificationSentence(note("report_resolved", actor = UserDto()))))
    }

    @Test
    fun `hidden writers and staff are not named`() {
        assertEquals(
            Joined(listOf(words(R.string.inbox_someone), words(R.string.inbox_posted_chapter))),
            notificationSentence(note("story_updated", actor = UserDto())),
        )
        assertEquals(
            Joined(listOf(words(R.string.inbox_a_moderator), words(R.string.inbox_dealt_with_report))),
            notificationSentence(note("report_resolved", actor = UserDto())),
        )
    }

    @Test
    fun `characters that are ready name the fandom once`() {
        val ready = note("characters_ready", "category", UserDto(), "Harbour of Glass")

        assertEquals(words(R.string.inbox_characters_ready, Said("Harbour of Glass")), notificationSentence(ready))
        assertEquals(Said(""), notificationDetail(ready))
        assertEquals("The characters for Harbour of Glass are ready to pick", english(notificationSentence(ready)))
    }

    @Test
    fun `each leads to its own page`() {
        assertEquals(Destination.Story("r1"), notificationDestination(note("author_posted", "fanfic")))
        assertEquals(Destination.ChapterLink("r1"), notificationDestination(note("story_updated", "chapter")))
        assertEquals(Destination.OnSite("/stories/r1#comment-c9"), notificationDestination(note("fanfic_commented", "fanfic_comment:c9")))
        assertEquals(Destination.OnSite("/chapters/r1#comment-c9"), notificationDestination(note("chapter_commented", "chapter_comment:c9")))
        assertEquals(Destination.Conversation(ROOM), notificationDestination(note("chat_message", "chat_message:m2", reference = ROOM)))
        assertEquals(Destination.OnSite("/categories/r1"), notificationDestination(note("characters_ready", "category")))
        assertEquals(Destination.Staff("reports"), notificationDestination(note("report", "report")))
    }

    @Test
    fun `pages the app has open in the app, and so do comments on them`() {
        val id = "4c7a57de-6a8f-4617-bee8-12b5c655eb9b"
        val comment = "1c0f2d7a-0b1e-4c56-9a11-7d2f3e4a5b6c"

        assertEquals(Destination.Fandom(id), notificationDestination(note("characters_ready", "category", reference = id)))
        assertEquals(Destination.Character(id), notificationDestination(note("character_edited", "character", reference = id)))
        assertEquals(Destination.Universe(id), notificationDestination(note("universe_updated", "universe", reference = id)))
        assertEquals(Destination.Lore(id), notificationDestination(note("lore_posted", "lore_page", reference = id)))
        assertEquals(Destination.Announcement(id), notificationDestination(note("announcement", "announcement", reference = id)))
        assertEquals(
            Destination.Comments(CommentKind.Lore, id, comment),
            notificationDestination(note("lore_commented", "lore_page_comment:$comment", reference = id)),
        )
        assertEquals(
            Destination.Comments(CommentKind.Story, id, comment),
            notificationDestination(note("fanfic_comment_reply", "fanfic_comment:$comment", reference = id)),
        )
        assertEquals(
            Destination.Comments(CommentKind.Chapter, id, comment),
            notificationDestination(note("chapter_commented", "chapter_comment:$comment", reference = id)),
        )
        assertEquals(
            Destination.Comments(CommentKind.Suggestion, id, comment),
            notificationDestination(note("suggestion_commented", "suggestion_comment:$comment", reference = id)),
        )
    }
}
