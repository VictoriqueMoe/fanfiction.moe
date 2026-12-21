package moe.fanfiction.app.editor

import org.jsoup.Jsoup
import org.jsoup.nodes.Element
import org.jsoup.nodes.Entities
import org.jsoup.nodes.Node
import org.jsoup.nodes.TextNode

const val SOFT_BREAK = '\u2028'
const val GUARD = '\u2060'
const val DIVIDER = "* * *"
const val STORY_PICTURES = "/uploads/story-images/"
const val WAITING = "data-picture-waiting"

private val spaces = Regex("[ \\t\\r\\n\\u000C]+")
private val looksMarked = Regex("^(> |• |\\d{1,9}\\. )")
private val web = Regex("^https?://", RegexOption.IGNORE_CASE)
private val blocks = setOf("p", "blockquote", "ul", "ol", "li", "br")
private val inline = setOf("strong", "b", "em", "i", "s", "del", "strike", "u", "code", "span", "a", "br")
private val alignment = Regex("text-align:\\s*(left|center|right|justify)", RegexOption.IGNORE_CASE)
private val colouring = Regex("(?:^|;)\\s*color:\\s*(#[0-9a-f]{6}|#[0-9a-f]{3}|rgb\\(\\s*\\d{1,3}\\s*,\\s*\\d{1,3}\\s*,\\s*\\d{1,3}\\s*\\))", RegexOption.IGNORE_CASE)
private val headings = mapOf("h1" to Block.Heading, "h2" to Block.Heading, "h3" to Block.Subheading, "h4" to Block.Subheading, "h5" to Block.Subheading, "h6" to Block.Subheading)
private val aligns = mapOf("left" to Align.Left, "center" to Align.Centre, "right" to Align.Right, "justify" to Align.Justify)

private val tags = mapOf(
    MarkKind.Link to "a",
    MarkKind.Bold to "strong",
    MarkKind.Italic to "em",
    MarkKind.Strike to "s",
    MarkKind.Underline to "u",
    MarkKind.Code to "code",
    MarkKind.Colour to "span",
)

fun pictureWords(style: LineStyle): String {
    val name = if (style.block == Block.Waiting) "Picture to upload" else "Picture"

    return if (style.alt.isEmpty()) name else "$name: ${style.alt}"
}

private fun opening(mark: Mark): String = when (mark.kind) {
    MarkKind.Link -> "<a href=\"${Entities.escape(mark.address)}\">"
    MarkKind.Colour -> "<span style=\"color: ${Entities.escape(mark.address)};\">"
    else -> "<${tags[mark.kind]}>"
}

private fun Draft.inline(start: Int, end: Int): String {
    val cuts = (marks.flatMap { listOf(it.start, it.end) } + start + end).filter { it in start..end }.distinct().sorted()

    return cuts.zipWithNext().joinToString("") { [from, to] ->
        val on = marks.filter { it.start <= from && it.end >= to }.sortedBy { it.kind }
        val closing = on.reversed().joinToString("") { "</${tags[it.kind]}>" }
        val words = Entities.escape(text.substring(from, to).replace("$GUARD", "")).replace("$SOFT_BREAK", "<br>")

        "${on.joinToString("", transform = ::opening)}$words$closing"
    }
}

private fun listTag(list: LineKind?): String = if (list == LineKind.Numbers) "ol" else "ul"

private fun sized(style: LineStyle): String =
    if (style.width > 0 && style.height > 0) " width=\"${style.width}\" height=\"${style.height}\"" else ""

private fun aligned(style: LineStyle): String = when (style.align) {
    Align.Left -> ""
    Align.Centre -> " style=\"text-align: center;\""
    Align.Right -> " style=\"text-align: right;\""
    Align.Justify -> " style=\"text-align: justify;\""
}

private fun Draft.block(line: Line, style: LineStyle): String = when (style.block) {
    Block.Divider -> "<hr>"
    Block.Picture -> "<img src=\"${Entities.escape(style.address)}\" alt=\"${Entities.escape(style.alt)}\"${sized(style)}>"
    Block.Waiting -> "<img $WAITING=\"${Entities.escape(style.address)}\" alt=\"${Entities.escape(style.alt)}\">"
    Block.Heading -> "<h2${aligned(style)}>${inline(line.words, line.end)}</h2>"
    Block.Subheading -> "<h3${aligned(style)}>${inline(line.words, line.end)}</h3>"
    Block.Paragraph -> "<p${aligned(style)}>${inline(line.words, line.end)}</p>"
}

fun Draft.toHtml(): String = html(linesOf(text).withIndex().toList().dropLastWhile { [_, line] -> text.substring(line.words, line.end).isBlank() })

fun Draft.html(lines: List<IndexedValue<Line>>): String {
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

    for ([index, line] in lines) {
        val words = block(line, styles[index] ?: LineStyle())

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

private class DraftReader(private val rich: Boolean) {
    val text = StringBuilder()
    val marks = mutableListOf<Mark>()
    val styles = mutableMapOf<Int, LineStyle>()
    private var count = 0
    private var open = false
    private var ahead: String? = null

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
        if (count > 0) {
            text.append('\n')
        }

        text.append(marker)
        count++
        open = true
    }

    private fun words(raw: String, place: Place) {
        val shown = if (open && !text.endsWith(' ') && !text.endsWith('\n') && !text.endsWith(SOFT_BREAK)) raw else raw.removePrefix(" ")

        if (shown.isEmpty()) {
            return
        }

        if (!open) {
            begin(place, shown)
        }

        text.append(shown)
    }

    private fun begin(place: Place, words: String) {
        line(place.marker())
        if (rich && place.list == null && looksMarked.containsMatchIn((ahead ?: words).trimStart())) {
            text.append(GUARD)
        }
    }

    private fun element(element: Element, place: Place) {
        val name = element.normalName()

        when {
            name == "br" && rich && open -> text.append(SOFT_BREAK)
            name == "br" -> {
                line(Place(place.quote).marker())
                place.interrupted()
            }
            name == "p" || name == "div" -> paragraph(element, place, Block.Paragraph)
            rich && name in headings -> paragraph(element, place, headings.getValue(name))
            rich && name == "hr" -> alone(LineStyle(Block.Divider), place)
            rich && name == "img" -> picture(element, place)
            name == "blockquote" -> nested(element, Place(quote = true), place)
            name == "ul" -> nested(element, Place(place.quote, LineKind.Bullets), place)
            name == "ol" -> nested(element, Place(place.quote, LineKind.Numbers), place)
            name == "li" -> block { children(element, place) }
            name == "strong" || name == "b" -> marked(MarkKind.Bold, "", element, place)
            name == "em" || name == "i" -> marked(MarkKind.Italic, "", element, place)
            name == "s" || name == "del" || name == "strike" -> marked(MarkKind.Strike, "", element, place)
            name == "a" -> marked(MarkKind.Link, element.attr("href"), element, place)
            rich && name == "u" -> marked(MarkKind.Underline, "", element, place)
            rich && name == "code" -> marked(MarkKind.Code, "", element, place)
            rich && name == "span" -> coloured(element, place)
            element.isBlock -> block { children(element, place) }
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

    private fun paragraph(element: Element, place: Place, kind: Block) {
        val first = count
        val align = alignment.find(element.attr("style"))?.groupValues?.get(1)?.lowercase()?.let(aligns::get) ?: Align.Left

        ahead = element.text()
        block {
            if (element.childNodes().isEmpty()) {
                line(place.marker())
            }
            children(element, place)
        }
        ahead = null

        if (rich && (kind != Block.Paragraph || align != Align.Left)) {
            for (index in first until count) {
                styles[index] = (styles[index] ?: LineStyle(kind)).copy(align = align)
            }
        }
    }

    private fun alone(style: LineStyle, place: Place) {
        block {
            line(place.marker())
            text.append(labelOf(style))
            styles[count - 1] = style
        }
    }

    private fun picture(element: Element, place: Place) {
        val alt = element.attr("alt").replace(spaces, " ").trim()
        val source = element.attr("src")
        val style = if (source.startsWith(STORY_PICTURES)) {
            LineStyle(Block.Picture, address = source, alt = alt, width = element.attr("width").toIntOrNull() ?: 0, height = element.attr("height").toIntOrNull() ?: 0)
        } else {
            LineStyle(Block.Waiting, address = element.attr(WAITING).ifEmpty { source }.takeIf(web::containsMatchIn).orEmpty(), alt = alt)
        }

        alone(style, place)
    }

    private fun coloured(element: Element, place: Place) {
        val colour = colouring.find(element.attr("style"))?.groupValues?.get(1)

        if (colour == null) {
            children(element, place)
        } else {
            marked(MarkKind.Colour, colour, element, place)
        }
    }

    private fun marked(kind: MarkKind, address: String, element: Element, place: Place) {
        if (!open && element.text().isNotBlank()) {
            begin(place, element.text().trimStart())
        }

        val start = text.length
        children(element, place)

        if (text.length > start) {
            marks += Mark(kind, start, text.length, address)
        }
    }
}

fun draftOf(html: String, rich: Boolean = false): Draft {
    val reader = DraftReader(rich)
    reader.children(Jsoup.parseBodyFragment(html).body(), Place())
    val draft = Draft(reader.text.toString(), tidy(reader.marks), styles = reader.styles)

    return draft.copy(typing = draft.kindsAt(draft.text.length))
}

private fun shape(element: Element): String {
    val name = element.normalName()
    val inside = element.children().joinToString("", transform = ::shape)
    val loose = name == "li" && element.children().none { it.normalName() in blocks }

    return if (name in blocks) "$name(${if (loose) "p()" else inside})" else inside
}

private fun richShape(element: Element): String {
    val name = element.normalName()
    val inside = element.children().joinToString("", transform = ::richShape)
    val loose = name == "li" && element.children().none { it.normalName() !in inline }

    return when {
        name == "body" || name in inline -> inside
        name == "img" -> "img()"
        else -> "$name(${if (loose) "p()" else inside})"
    }
}

private fun shapeOf(html: String, rich: Boolean): String {
    val body = Jsoup.parseBodyFragment(html).body()

    return (if (rich) richShape(body) else shape(body)).replace(Regex("(p\\(\\))+$"), "")
}

fun changesShape(html: String, rich: Boolean = false): Boolean = shapeOf(html, rich) != shapeOf(draftOf(html, rich).toHtml(), rich)
