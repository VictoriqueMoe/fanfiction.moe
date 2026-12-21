package moe.fanfiction.app.comment

import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.CommentDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Segment
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.segmentsOf
import moe.fanfiction.app.ui.words
import org.jsoup.Jsoup
import org.jsoup.nodes.Element
import org.jsoup.nodes.TextNode

private const val MOST_PREVIEWS = 3
private val safeLink = Regex("^(https?:|mailto:)", RegexOption.IGNORE_CASE)

data class Reply(val comment: CommentDto, val depth: Int, val rootId: String, val answers: Words)

fun commenterName(author: UserDto?): Words = if (author == null) words(R.string.comment_anonymous_writer) else writerName(author)

fun answeredName(author: UserDto?): Words = if (author == null) words(R.string.comment_the_writer) else writerName(author)

fun repliesOf(threads: List<CommentDto>): List<Reply> = buildList {
    val listed = mutableSetOf<String>()

    fun walk(comment: CommentDto, depth: Int, rootId: String, answers: Words) {
        if (!listed.add(comment.id)) {
            return
        }

        add(Reply(comment, depth, rootId, answers))

        for (reply in comment.replies) {
            walk(reply, depth + 1, rootId, answeredName(comment.author))
        }
    }

    for (thread in threads) {
        walk(thread, 0, thread.id, Said(""))
    }
}

fun sizeOf(comment: CommentDto): Int = 1 + comment.replies.sumOf(::sizeOf)

fun List<CommentDto>.found(id: String): CommentDto? = firstNotNullOfOrNull { if (it.id == id) it else it.replies.found(id) }

fun List<CommentDto>.changed(id: String, change: (CommentDto) -> CommentDto): List<CommentDto> = map { comment ->
    if (comment.id == id) change(comment) else comment.copy(replies = comment.replies.changed(id, change))
}

fun List<CommentDto>.without(id: String): List<CommentDto> = filter { it.id != id }.map { it.copy(replies = it.replies.without(id)) }

fun liked(comment: CommentDto, liked: Boolean): CommentDto =
    if (comment.userLiked == liked) comment else comment.copy(userLiked = liked, likeCount = maxOf(0, comment.likeCount + if (liked) 1 else -1))

fun threadPlace(threads: List<CommentDto>, rootId: String): Int? {
    val root = threads.firstOrNull { it.id == rootId }

    return if (root == null || root.parentId != null) null else threads.takeWhile { it.id != rootId }.count { it.parentId == null }
}

fun previewLinks(html: String): List<String> {
    val links = mutableListOf<String>()

    fun gather(text: String) {
        links += segmentsOf(text).filterIsInstance<Segment.Link>().map { it.url }
    }

    Jsoup.parseBodyFragment(html).body().traverse { node, _ ->
        if (node is Element && node.normalName() == "a") {
            gather(node.attr("href").takeIf { safeLink.containsMatchIn(it) }.orEmpty())
        } else if (node is TextNode && node.parent()?.closest("a") == null) {
            gather(node.wholeText)
        }
    }

    return links.distinct().take(MOST_PREVIEWS)
}
