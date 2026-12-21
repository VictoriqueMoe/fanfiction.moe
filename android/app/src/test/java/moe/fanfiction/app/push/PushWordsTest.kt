package moe.fanfiction.app.push

import java.io.File
import moe.fanfiction.app.Destination
import moe.fanfiction.app.english
import moe.fanfiction.app.R
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PushWordsTest {
    private val types = Regex("NotificationType = \"([a-z_]+)\"").findAll(File("../../internal/dto/notification.go").readText()).map { it.groupValues[1] }.toList()

    @Test
    fun `every kind the server sends has a sentence of its own before the site answers`() {
        assertTrue(types.size > 30)
        for (type in types) {
            assertNotEquals("$type has no short sentence", words(R.string.push_new_notification), shortSentence(Push(type, 1, 1)))
        }
    }

    @Test
    fun `a kind the app does not know yet still shows`() {
        assertEquals(words(R.string.push_new_notification), shortSentence(Push("brand_new", 1, 1)))
        assertEquals(PushChannel.Other, channelOf("brand_new"))
    }

    @Test
    fun `letters are counted`() {
        assertEquals(words(R.string.push_new_letter), shortSentence(Push("chat_message", 1, 1)))
        assertEquals(pluralWords(R.plurals.push_new_letters, 3), shortSentence(Push("chat_message", 1, 3)))
        assertEquals("New notification", english(shortSentence(Push("brand_new", 1, 1))))
        assertEquals("New letter", english(shortSentence(Push("chat_message", 1, 1))))
        assertEquals("3 new letters", english(shortSentence(Push("chat_message", 1, 3))))
    }

    @Test
    fun `people can silence each group on its own`() {
        assertEquals(PushChannel.Stories, channelOf("story_updated"))
        assertEquals(PushChannel.Replies, channelOf("chapter_comment_reply"))
        assertEquals(PushChannel.Replies, channelOf("mention"))
        assertEquals(PushChannel.Messages, channelOf("chat_message"))
        assertEquals(PushChannel.Other, channelOf("report_resolved"))
    }

    @Test
    fun `a push without a kind or a number is ignored`() {
        assertNull(pushOf(mapOf("id" to "7")))
        assertNull(pushOf(mapOf("type" to "mention", "id" to "seven")))
        assertEquals(Push("mention", 7, 1), pushOf(mapOf("type" to "mention", "id" to "7")))
    }

    @Test
    fun `letters from one conversation replace each other, and nothing else does`() {
        val first = NotificationDto(id = 1, type = "chat_message", referenceId = "room")
        val later = NotificationDto(id = 9, type = "chat_message", referenceId = "room")

        assertEquals(tagOf(first), tagOf(later))
        assertNotEquals(tagOf(NotificationDto(id = 1, type = "mention", referenceId = "room")), tagOf(NotificationDto(id = 9, type = "mention", referenceId = "room")))
    }

    @Test
    fun `tapping leads where the inbox would`() {
        val id = "0b8f4c9e-6a51-4f1e-9d0a-2f6f1f0f7a11"

        for (destination in listOf(Destination.Story(id), Destination.Chapter(id, 5), Destination.ChapterLink(id), Destination.Inbox, Destination.Conversation(id))) {
            assertEquals(destination, destinationOf(destination.path))
        }

        assertEquals(Destination.Conversation(id), destinationOf("/messages/$id#message-2"))
    }
}
