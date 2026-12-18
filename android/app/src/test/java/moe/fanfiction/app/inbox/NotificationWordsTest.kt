package moe.fanfiction.app.inbox

import java.io.File
import moe.fanfiction.app.Destination
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.UserDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class NotificationWordsTest {
    private val wren = UserDto(id = "1", username = "wren", displayName = "Wren")

    private fun note(type: String, referenceType: String = "fanfic", actor: UserDto = wren, message: String = "", count: Int = 1, reference: String = "r1") =
        NotificationDto(id = 7, type = type, referenceId = reference, referenceType = referenceType, actor = actor, message = message, count = count)

    @Test
    fun `every kind of notification the server has gets a sentence of its own`() {
        val types = Regex("NotificationType = \"([a-z_]+)\"").findAll(File("../../internal/dto/notification.go").readText()).map { it.groupValues[1] }.toList()

        assertTrue(types.size > 30)
        for (type in types) {
            assertFalse("$type has no sentence", notificationSentence(note(type)).contains("did something"))
        }
    }

    @Test
    fun `a kind the app does not know yet still reads as a sentence`() {
        assertEquals("Wren did something on the site", notificationSentence(note("brand_new")))
    }

    @Test
    fun `several at once are counted`() {
        assertEquals("Wren and 3 more liked your comment", notificationSentence(note("comment_liked", count = 4)))
        assertEquals("Wren sent you 2 letters", notificationSentence(note("chat_message", count = 2)))
        assertEquals("Wren sent you a letter", notificationSentence(note("chat_message")))
    }

    @Test
    fun `hidden writers and staff are not named`() {
        assertEquals("Someone posted a new chapter of a story you follow", notificationSentence(note("story_updated", actor = UserDto())))
        assertEquals("A moderator dealt with your report", notificationSentence(note("report_resolved", actor = UserDto())))
    }

    @Test
    fun `characters that are ready name the fandom once`() {
        val ready = note("characters_ready", "category", UserDto(), "Harbour of Glass")

        assertEquals("The characters for Harbour of Glass are ready to pick", notificationSentence(ready))
        assertEquals("", notificationDetail(ready))
    }

    @Test
    fun `each leads to its own page`() {
        assertEquals(Destination.Story("r1"), notificationDestination(note("author_posted", "fanfic")))
        assertEquals(Destination.ChapterLink("r1"), notificationDestination(note("story_updated", "chapter")))
        assertEquals(Destination.OnSite("/stories/r1#comment-c9"), notificationDestination(note("fanfic_commented", "fanfic_comment:c9")))
        assertEquals(Destination.OnSite("/chapters/r1#comment-c9"), notificationDestination(note("chapter_commented", "chapter_comment:c9")))
        assertEquals(Destination.OnSite("/messages/r1#message-m2"), notificationDestination(note("chat_message", "chat_message:m2")))
        assertEquals(Destination.OnSite("/categories/r1"), notificationDestination(note("characters_ready", "category")))
        assertEquals(Destination.OnSite("/admin/reports"), notificationDestination(note("report", "report")))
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
            Destination.OnSite("/suggestions/$id#comment-$comment"),
            notificationDestination(note("suggestion_commented", "suggestion_comment:$comment", reference = id)),
        )
    }
}
