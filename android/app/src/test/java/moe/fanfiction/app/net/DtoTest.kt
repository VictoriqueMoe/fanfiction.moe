package moe.fanfiction.app.net

import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.CommentListDto
import moe.fanfiction.app.net.dto.GifDto
import moe.fanfiction.app.net.dto.GifFavouriteDto
import moe.fanfiction.app.net.dto.GifFavouritesDto
import moe.fanfiction.app.net.dto.GifListDto
import moe.fanfiction.app.net.dto.LoginDto
import moe.fanfiction.app.net.dto.MediaDto
import moe.fanfiction.app.net.dto.NewCommentDto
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
    fun `a comment thread is read with its replies, pictures and hidden writer`() {
        val list = siteJson.decodeFromString<CommentListDto>(
            """{"comments":[{"id":"c1","body":"<p>Hi</p>","media":[{"id":3,"media_url":"/uploads/fanfics/a.webp","sort_order":0}],"like_count":2,"user_liked":true,"is_author":true,"replies":[{"id":"c2","parent_id":"c1","author":{"id":"u","username":"wren","display_name":"Wren"},"body":"","media":null,"like_count":0,"user_liked":false,"is_author":false,"created_at":"2026-12-16T10:00:00Z","updated_at":"2026-12-17T10:00:00Z"}],"created_at":"2026-12-16T09:00:00Z"}],"total":1,"limit":20,"offset":0}""",
        )
        val thread = list.comments.single()

        assertNull(thread.author)
        assertNull(thread.updatedAt)
        assertEquals("/uploads/fanfics/a.webp", thread.media.single().mediaUrl)
        assertEquals("c1", thread.replies.single().parentId)
        assertEquals(emptyList<MediaDto>(), thread.replies.single().media)
    }

    @Test
    fun `a new comment names what it answers only when it is a reply`() {
        assertEquals("""{"body":"<p>Hi</p>"}""", siteJson.encodeToString(NewCommentDto("<p>Hi</p>")))
        assertEquals("""{"body":"<p>Hi</p>","parent_id":"c1"}""", siteJson.encodeToString(NewCommentDto("<p>Hi</p>", "c1")))
    }

    @Test
    fun `GIF lists the site sends as null are empty`() {
        assertEquals(emptyList<GifDto>(), siteJson.decodeFromString<GifListDto>("""{"data":null,"pagination":{"total_count":0}}""").data)
        assertEquals(emptyList<GifFavouriteDto>(), siteJson.decodeFromString<GifFavouritesDto>("""{"data":null,"total":0}""").data)
    }

    @Test
    fun `logging in always asks to be remembered`() {
        assertEquals(
            """{"username":"wren","password":"p","remember":true}""",
            siteJson.encodeToString(LoginDto("wren", "p")),
        )
    }
}
