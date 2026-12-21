package moe.fanfiction.app.ui

sealed interface Segment {
    data class Words(val text: String) : Segment

    data class Link(val url: String) : Segment

    data class Gif(val url: String) : Segment

    data class Mention(val username: String) : Segment
}

private val token = Regex("https?://[^\\s<>\"]+|\\B@[a-zA-Z0-9_]+(?:-[a-zA-Z0-9_]+)*")
private val trailing = Regex("[.,;:!?)\\]'\"]+$")
private val gif = Regex("^https?://(?:i\\.giphy\\.com(?:[/?#]|$)|media\\d*\\.giphy\\.com/media/)", RegexOption.IGNORE_CASE)

fun segmentsOf(text: String): List<Segment> = buildList {
    var at = 0

    fun words(end: Int) {
        if (end > at) {
            add(Segment.Words(text.substring(at, end)))
        }
    }

    for (found in token.findAll(text)) {
        val start = found.range.first
        val value = found.value.replace(trailing, "")

        words(start)
        add(
            when {
                value.startsWith("@") -> Segment.Mention(value.drop(1))
                gif.containsMatchIn(value) -> Segment.Gif(value)
                else -> Segment.Link(value)
            },
        )
        at = start + value.length
    }
    words(text.length)
}
