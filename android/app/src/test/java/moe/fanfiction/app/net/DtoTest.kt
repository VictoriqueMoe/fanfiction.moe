package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.LoginDto
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.net.dto.StoryDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class DtoTest {
    @Test
    fun `a story with everything optional left out is read`() {
        val story = siteJson.decodeFromString<StoryDto>("""{"id":"s1","title":"What the Tide Kept","anonymous":true}""")

        assertNull(story.author)
        assertNull(story.coverImageUrl)
        assertNull(story.viewerReading)
    }

    @Test
    fun `lists the site sends as null are empty`() {
        val story = siteJson.decodeFromString<StoryDto>("""{"id":"s1","title":"T","warnings":null,"genres":null}""")

        assertEquals(emptyList<String>(), story.warnings)
        assertEquals(emptyList<String>(), story.genres)
    }

    @Test
    fun `fields the app does not know are ignored`() {
        val chapter = siteJson.decodeFromString<ChapterDto>("""{"id":"c1","chapter_number":5,"has_next":true,"something_new":{"a":1}}""")

        assertEquals(5, chapter.chapterNumber)
        assertEquals(true, chapter.hasNext)
    }

    @Test
    fun `a notification from a hidden writer is read`() {
        val notification = siteJson.decodeFromString<NotificationDto>(
            """{"id":7,"type":"story_updated","reference_id":"c1","reference_type":"chapter","actor":{"id":"00000000-0000-0000-0000-000000000000","username":"","display_name":""},"read":false,"created_at":"2026-12-16T10:00:00Z","count":1}""",
        )

        assertEquals("", notification.actor.username)
        assertEquals("", notification.message)
    }

    @Test
    fun `logging in always asks to be remembered`() {
        assertEquals(
            """{"username":"wren","password":"p","remember":true}""",
            siteJson.encodeToString(LoginDto("wren", "p")),
        )
    }
}
