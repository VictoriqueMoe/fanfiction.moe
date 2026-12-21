package moe.fanfiction.app.ui

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.BaselineShift
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withLink
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.em
import org.jsoup.Jsoup
import org.jsoup.nodes.Element
import org.jsoup.nodes.Node
import org.jsoup.nodes.TextNode

sealed interface Block {
    data class Paragraph(val text: AnnotatedString, val align: TextAlign? = null) : Block

    data class Heading(val text: AnnotatedString, val level: Int, val align: TextAlign? = null) : Block

    data class Quote(val blocks: List<Block>) : Block

    data class BulletList(val items: List<List<Block>>) : Block

    data class NumberedList(val start: Int, val items: List<List<Block>>) : Block

    data class Code(val text: String) : Block

    data class Picture(
        val url: String,
        val description: String,
        val width: Int?,
        val height: Int?,
        val widest: Int? = null,
        val tallest: Int? = null,
    ) : Block

    data object Rule : Block
}

private const val GIF_WIDEST = 288
private const val GIF_TALLEST = 256
private val headings = setOf("h1", "h2", "h3", "h4", "h5", "h6")
private val containers = setOf(
    "p", "div", "section", "article", "aside", "header", "footer", "main", "figure", "figcaption", "details", "summary",
    "dl", "dt", "dd", "table", "caption", "thead", "tbody", "tfoot", "tr", "center", "address",
)
private val spaces = Regex("[ \\t\\r\\n\\u000C]+")
private val shortHex = Regex("#([0-9a-fA-F])([0-9a-fA-F])([0-9a-fA-F])")
private val longHex = Regex("#([0-9a-fA-F]{6})")
private val rgb = Regex("rgb\\(\\s*(\\d{1,3})\\s*,\\s*(\\d{1,3})\\s*,\\s*(\\d{1,3})\\s*\\)")
private val codeStyle = SpanStyle(fontFamily = FontFamily.Monospace)

private fun styleValue(element: Element, name: String): String? =
    element.attr("style").split(";").firstNotNullOfOrNull { rule ->
        val [key, value] = rule.split(":", limit = 2).takeIf { it.size == 2 } ?: return@firstNotNullOfOrNull null
        value.trim().takeIf { key.trim().equals(name, ignoreCase = true) }
    }

private fun colourOf(value: String?): Color? {
    if (value == null) {
        return null
    }

    shortHex.matchEntire(value)?.let { match ->
        val [r, g, b] = match.destructured
        return Color("FF$r$r$g$g$b$b".toLong(16))
    }

    longHex.matchEntire(value)?.let { match ->
        return Color("FF${match.groupValues[1]}".toLong(16))
    }

    return rgb.matchEntire(value)?.let { match ->
        val [r, g, b] = match.destructured
        Color(r.toInt().coerceAtMost(255), g.toInt().coerceAtMost(255), b.toInt().coerceAtMost(255))
    }
}

private fun alignOf(element: Element): TextAlign? = when (styleValue(element, "text-align")) {
    "left" -> TextAlign.Left
    "right" -> TextAlign.Right
    "center" -> TextAlign.Center
    "justify" -> TextAlign.Justify
    else -> null
}

private fun tagStyle(tag: String): SpanStyle? = when (tag) {
    "b", "strong" -> SpanStyle(fontWeight = FontWeight.Bold)
    "i", "em", "cite", "dfn", "var" -> SpanStyle(fontStyle = FontStyle.Italic)
    "u", "ins" -> SpanStyle(textDecoration = TextDecoration.Underline)
    "s", "strike", "del" -> SpanStyle(textDecoration = TextDecoration.LineThrough)
    "code", "kbd", "samp", "tt" -> codeStyle
    "sub" -> SpanStyle(baselineShift = BaselineShift.Subscript, fontSize = 0.75.em)
    "sup" -> SpanStyle(baselineShift = BaselineShift.Superscript, fontSize = 0.75.em)
    "small" -> SpanStyle(fontSize = 0.85.em)
    "big" -> SpanStyle(fontSize = 1.2.em)
    else -> null
}

private data class Inline(val style: SpanStyle = SpanStyle(), val link: String? = null) {
    fun plus(next: SpanStyle): Inline {
        val decorations = listOfNotNull(style.textDecoration, next.textDecoration)
        val merged = style.merge(next)

        return copy(style = if (decorations.size < 2) merged else merged.copy(textDecoration = TextDecoration.combine(decorations)))
    }
}

private class TextWalker(private val baseUrl: String, private val findLinks: Boolean) {
    val blocks = mutableListOf<Block>()
    private var line = AnnotatedString.Builder()
    private var plain = StringBuilder()
    private var heading: Int? = null
    private var align: TextAlign? = null

    fun children(parent: Element, inline: Inline = Inline()) {
        for (node in parent.childNodes()) {
            walk(node, inline)
        }
    }

    fun flush() {
        val start = plain.indexOfFirst { !it.isWhitespace() }

        if (start >= 0) {
            val text = line.toAnnotatedString().subSequence(start, plain.indexOfLast { !it.isWhitespace() } + 1)
            val level = heading
            blocks += if (level == null) Block.Paragraph(text, align) else Block.Heading(text, level, align)
        }

        line = AnnotatedString.Builder()
        plain = StringBuilder()
    }

    private fun walk(node: Node, inline: Inline) {
        when (node) {
            is TextNode -> text(node.wholeText, inline)
            is Element -> element(node, inline)
        }
    }

    private fun text(raw: String, inline: Inline) {
        val collapsed = raw.replace(spaces, " ")
        val atStart = plain.isEmpty() || plain.last() == ' ' || plain.last() == '\n'
        val shown = if (atStart) collapsed.removePrefix(" ") else collapsed

        if (!findLinks || inline.link != null) {
            append(shown, inline)
            return
        }

        for (segment in segmentsOf(shown)) {
            when (segment) {
                is Segment.Words -> append(segment.text, inline)
                is Segment.Link -> append(segment.url, inline.copy(link = segment.url))
                is Segment.Mention -> append("@${segment.username}", inline.copy(link = "$baseUrl/users/${segment.username}"))
                is Segment.Gif -> block { blocks += Block.Picture(segment.url, "GIF", null, null, GIF_WIDEST, GIF_TALLEST) }
            }
        }
    }

    private fun append(value: String, inline: Inline) {
        if (value.isEmpty()) {
            return
        }

        plain.append(value)

        if (inline.link == null) {
            line.withStyle(inline.style) { append(value) }
        } else {
            line.withLink(LinkAnnotation.Url(inline.link)) { withStyle(inline.style) { append(value) } }
        }
    }

    private fun element(element: Element, inline: Inline) {
        when (val tag = element.normalName()) {
            "script", "style", "template" -> return
            "br" -> append("\n", inline)
            "hr" -> block { blocks += Block.Rule }
            "img" -> picture(element)
            "pre" -> block { code(element) }
            "blockquote" -> block { inside(element, inline).takeIf { it.isNotEmpty() }?.let { blocks += Block.Quote(it) } }
            "ul", "ol" -> block { list(element, inline) }
            "a" -> children(element, link(element, inline))
            "q" -> {
                append("“", inline)
                children(element, inline)
                append("”", inline)
            }
            "rt" -> {
                val bracketed = element.parent()?.selectFirst("> rp") != null
                append(if (bracketed) "" else "(", inline)
                children(element, inline)
                append(if (bracketed) "" else ")", inline)
            }
            "td", "th" -> {
                children(element, if (tag == "th") inline.plus(SpanStyle(fontWeight = FontWeight.Bold)) else inline)
                append("  ", inline)
            }
            in headings -> lines(element, inline, tag.last().digitToInt())
            in containers -> lines(element, inline, null)
            else -> children(element, styled(element, inline))
        }
    }

    private fun block(add: () -> Unit) {
        flush()
        add()
    }

    private fun lines(element: Element, inline: Inline, level: Int?) {
        flush()

        val outerHeading = heading
        val outerAlign = align
        heading = level ?: heading
        align = alignOf(element) ?: align

        children(element, styled(element, inline))
        flush()

        heading = outerHeading
        align = outerAlign
    }

    private fun inside(element: Element, inline: Inline): List<Block> {
        val inner = TextWalker(baseUrl, findLinks)
        inner.children(element, inline)
        inner.flush()

        return inner.blocks
    }

    private fun list(element: Element, inline: Inline) {
        val items = element.children().map { inside(it, inline) }.filter { it.isNotEmpty() }

        if (items.isEmpty()) {
            return
        }

        blocks += if (element.normalName() == "ul") {
            Block.BulletList(items)
        } else {
            Block.NumberedList(element.attr("start").toIntOrNull() ?: 1, items)
        }
    }

    private fun code(element: Element) {
        val text = element.wholeText().trim('\n')

        if (text.isNotBlank()) {
            blocks += Block.Code(text)
        }
    }

    private fun picture(element: Element) {
        val source = element.attr("src")

        if (source.isEmpty()) {
            return
        }

        flush()
        blocks += Block.Picture(
            url = onSite(source),
            description = element.attr("alt"),
            width = element.attr("width").toIntOrNull(),
            height = element.attr("height").toIntOrNull(),
        )
    }

    private fun link(element: Element, inline: Inline): Inline {
        val address = onSite(element.attr("href"))
        val allowed = listOf("https://", "http://", "mailto:").any { address.startsWith(it, ignoreCase = true) }

        return if (allowed) inline.copy(link = address) else inline
    }

    private fun styled(element: Element, inline: Inline): Inline {
        val tagged = tagStyle(element.normalName())?.let(inline::plus) ?: inline
        val colour = colourOf(styleValue(element, "color"))

        return if (colour == null) tagged else tagged.plus(SpanStyle(color = colour))
    }

    private fun onSite(address: String): String = if (address.startsWith("/")) "$baseUrl$address" else address
}

private fun wordsOf(block: Block): String = when (block) {
    is Block.Paragraph -> block.text.text
    is Block.Heading -> block.text.text
    is Block.Quote -> block.blocks.joinToString(" ", transform = ::wordsOf)
    is Block.BulletList -> block.items.flatten().joinToString(" ", transform = ::wordsOf)
    is Block.NumberedList -> block.items.flatten().joinToString(" ", transform = ::wordsOf)
    is Block.Code -> block.text
    is Block.Picture -> ""
    Block.Rule -> ""
}

fun plainText(html: String, baseUrl: String): String =
    richText(html, baseUrl).map(::wordsOf).filter { it.isNotEmpty() }.joinToString(" ").replace('\n', ' ')

fun richText(html: String, baseUrl: String, findLinks: Boolean = false): List<Block> {
    val walker = TextWalker(baseUrl, findLinks)
    walker.children(Jsoup.parseBodyFragment(html).body())
    walker.flush()

    return walker.blocks
}
