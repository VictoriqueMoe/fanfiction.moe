package moe.fanfiction.app.editor

import org.jsoup.Jsoup
import org.jsoup.nodes.Element
import org.jsoup.nodes.Entities
import org.jsoup.nodes.Node
import org.jsoup.nodes.TextNode

private val spaces = Regex("[ \\t\\r\\n\\u000C]+")
private val blocks = setOf("p", "blockquote", "ul", "ol", "li", "br")

private val tags = mapOf(
    MarkKind.Link to "a",
    MarkKind.Bold to "strong",
    MarkKind.Italic to "em",
    MarkKind.Strike to "s",
)

private fun opening(mark: Mark): String =
    if (mark.kind == MarkKind.Link) "<a href=\"${Entities.escape(mark.address)}\">" else "<${tags[mark.kind]}>"

private fun Draft.inline(start: Int, end: Int): String {
    val cuts = (marks.flatMap { listOf(it.start, it.end) } + start + end).filter { it in start..end }.distinct().sorted()

    return cuts.zipWithNext().joinToString("") { [from, to] ->
        val on = marks.filter { it.start <= from && it.end >= to }.sortedBy { it.kind }
        val closing = on.reversed().joinToString("") { "</${tags[it.kind]}>" }

        "${on.joinToString("", transform = ::opening)}${Entities.escape(text.substring(from, to))}$closing"
    }
}

private fun listTag(list: LineKind?): String = if (list == LineKind.Numbers) "ol" else "ul"

fun Draft.toHtml(): String {
    val lines = linesOf(text).dropLastWhile { text.substring(it.words, it.end).isBlank() }
    val html = StringBuilder()
    var quote = false
    var list: LineKind? = null

    fun change(toQuote: Boolean, toList: LineKind?) {
        if (toQuote == quote && toList == list) {
            return
        }

        if (list != null) {
            html.append("</${listTag(list)}>")
        }
        if (toQuote != quote) {
            html.append(if (toQuote) "<blockquote>" else "</blockquote>")
        }
        if (toList != null) {
            html.append("<${listTag(toList)}>")
        }
        quote = toQuote
        list = toList
    }

    for (line in lines) {
        val words = "<p>${inline(line.words, line.end)}</p>"

        change(line.quote, line.list)
        html.append(if (line.list == null) words else "<li>$words</li>")
    }
    change(toQuote = false, toList = null)

    return html.toString()
}

private class Place(val quote: Boolean = false, val list: LineKind? = null) {
    private var number = 0

    fun marker(): String {
        val listed = when (list) {
            LineKind.Bullets -> BULLET
            LineKind.Numbers -> "${++number}. "
            else -> ""
        }

        return (if (quote) QUOTE else "") + listed
    }

    fun interrupted() {
        number = 0
    }
}

private class DraftReader {
    val text = StringBuilder()
    val marks = mutableListOf<Mark>()
    private var begun = false
    private var open = false

    fun children(parent: Element, place: Place) {
        for (node in parent.childNodes()) {
            walk(node, place)
        }
    }

    private fun walk(node: Node, place: Place) {
        when (node) {
            is TextNode -> words(node.wholeText.replace(spaces, " "), place)
            is Element -> element(node, place)
        }
    }

    private fun line(marker: String) {
        if (begun) {
            text.append('\n')
        }

        text.append(marker)
        begun = true
        open = true
    }

    private fun words(raw: String, place: Place) {
        val shown = if (open && !text.endsWith(' ') && !text.endsWith('\n')) raw else raw.removePrefix(" ")

        if (shown.isEmpty()) {
            return
        }

        if (!open) {
            line(place.marker())
        }

        text.append(shown)
    }

    private fun element(element: Element, place: Place) {
        when (element.normalName()) {
            "br" -> {
                line(Place(place.quote).marker())
                place.interrupted()
            }
            "p", "div" -> paragraph(element, place)
            "blockquote" -> nested(element, Place(quote = true), place)
            "ul" -> nested(element, Place(place.quote, LineKind.Bullets), place)
            "ol" -> nested(element, Place(place.quote, LineKind.Numbers), place)
            "li" -> block { children(element, place) }
            "strong", "b" -> marked(MarkKind.Bold, "", element, place)
            "em", "i" -> marked(MarkKind.Italic, "", element, place)
            "s", "del", "strike" -> marked(MarkKind.Strike, "", element, place)
            "a" -> marked(MarkKind.Link, element.attr("href"), element, place)
            else -> children(element, place)
        }
    }

    private fun nested(element: Element, inside: Place, outside: Place) {
        block { children(element, inside) }
        outside.interrupted()
    }

    private fun block(read: () -> Unit) {
        open = false
        read()
        open = false
    }

    private fun paragraph(element: Element, place: Place) {
        block {
            if (element.childNodes().isEmpty()) {
                line(place.marker())
            }
            children(element, place)
        }
    }

    private fun marked(kind: MarkKind, address: String, element: Element, place: Place) {
        if (!open && element.text().isNotBlank()) {
            line(place.marker())
        }

        val start = text.length
        children(element, place)

        if (text.length > start) {
            marks += Mark(kind, start, text.length, address)
        }
    }
}

fun draftOf(html: String): Draft {
    val reader = DraftReader()
    reader.children(Jsoup.parseBodyFragment(html).body(), Place())
    val draft = Draft(reader.text.toString(), tidy(reader.marks))

    return draft.copy(typing = draft.kindsAt(draft.text.length))
}

private fun shape(element: Element): String {
    val name = element.normalName()
    val inside = element.children().joinToString("", transform = ::shape)
    val loose = name == "li" && element.children().none { it.normalName() in blocks }

    return if (name in blocks) "$name(${if (loose) "p()" else inside})" else inside
}

private fun shapeOf(html: String): String = shape(Jsoup.parseBodyFragment(html).body()).replace(Regex("(p\\(\\))+$"), "")

fun changesShape(html: String): Boolean = shapeOf(html) != shapeOf(draftOf(html).toHtml())
