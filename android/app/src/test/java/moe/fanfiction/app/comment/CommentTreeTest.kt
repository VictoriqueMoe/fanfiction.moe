package moe.fanfiction.app.comment

import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.CommentDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class CommentTreeTest {
    private val wren = UserDto(id = "1", username = "wren", displayName = "Wren")

    private fun comment(id: String, vararg replies: CommentDto, parent: String? = null, author: UserDto? = wren, likes: Int = 0, liked: Boolean = false) =
        CommentDto(id = id, parentId = parent, author = author, replies = replies.toList(), likeCount = likes, userLiked = liked)

    private val threads = listOf(
        comment("a", comment("a1", comment("a1x", parent = "a1"), parent = "a"), comment("a2", parent = "a")),
        comment("b", comment("b1", parent = "b"), author = null),
        comment("stray", parent = "hidden"),
    )

    @Test
    fun `replies are listed under the comment they answer, each one level further in`() {
        val replies = repliesOf(threads)

        assertEquals(listOf("a", "a1", "a1x", "a2", "b", "b1", "stray"), replies.map { it.comment.id })
        assertEquals(listOf(0, 1, 2, 1, 0, 1, 0), replies.map { it.depth })
        assertEquals(listOf("a", "a", "a", "a", "b", "b", "stray"), replies.map { it.rootId })
    }

    @Test
    fun `a reply that was shown on its own is listed once when it comes back inside its thread`() {
        val both = listOf(comment("a", comment("a1", parent = "a")), comment("a1", parent = "a"))

        assertEquals(listOf("a", "a1"), repliesOf(both).map { it.comment.id })
        assertEquals(listOf(0, 1), repliesOf(both).map { it.depth })
    }

    @Test
    fun `a reply knows who it answers, and a hidden writer is not named`() {
        val replies = repliesOf(threads).associate { it.comment.id to it.answers }

        assertEquals(writerName(wren), replies["a1x"])
        assertEquals(words(R.string.comment_the_writer), replies["b1"])
        assertEquals(Said(""), replies["a"])
        assertEquals(words(R.string.comment_anonymous_writer), commenterName(null))
        assertEquals("Wren", english(replies["a1x"]))
        assertEquals("the writer", english(replies["b1"]))
        assertEquals("Anonymous (Writer)", english(commenterName(null)))
    }

    @Test
    fun `a comment is found however deep it is`() {
        assertEquals("a1x", threads.found("a1x")?.id)
        assertNull(threads.found("gone"))
    }

    @Test
    fun `a like changes only that comment, and is never counted twice`() {
        val liked = threads.changed("a1x") { liked(it, true) }
        val again = liked.changed("a1x") { liked(it, true) }

        assertEquals(1, liked.found("a1x")?.likeCount)
        assertEquals(liked, again)
        assertEquals(0, liked.changed("a1x") { liked(it, false) }.found("a1x")?.likeCount)
        assertEquals(0, liked(comment("z"), false).likeCount)
    }

    @Test
    fun `deleting a comment takes its replies with it and is counted with them`() {
        val left = threads.without("a1")

        assertEquals(listOf("a", "a2", "b", "b1", "stray"), repliesOf(left).map { it.comment.id })
        assertEquals(2, sizeOf(threads.found("a1") ?: comment("none")))
        assertEquals(listOf("b", "stray"), threads.without("a").map { it.id })
    }

    @Test
    fun `a thread's place on the site leaves out replies shown on their own`() {
        val mixed = listOf(comment("stray", parent = "hidden"), comment("a"), comment("b"))

        assertEquals(1, threadPlace(mixed, "b"))
        assertNull(threadPlace(mixed, "stray"))
        assertNull(threadPlace(mixed, "gone"))
    }

    @Test
    fun `up to three links get a preview, never a GIF, a mention or the same one twice`() {
        val body = "<p>See https://one.example/a, <a href=\"https://two.example\">this https://ignored.example</a> and " +
            "https://media1.giphy.com/media/x/giphy.gif @wren https://one.example/a https://three.example https://four.example</p>" +
            "<p><a href=\"javascript:alert(1)\">no</a></p>"

        assertEquals(listOf("https://one.example/a", "https://two.example", "https://three.example"), previewLinks(body))
        assertEquals(emptyList<String>(), previewLinks("<p>Nothing to open here.</p>"))
    }
}
