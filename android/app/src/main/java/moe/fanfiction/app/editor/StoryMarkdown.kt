package moe.fanfiction.app.editor

import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.world.renderWith
import org.commonmark.ext.gfm.strikethrough.StrikethroughExtension
import org.jsoup.Jsoup
import org.jsoup.parser.Parser

private const val NO_BREAK = '\u00A0'
private val waitingPicture = Regex("<img $WAITING=\"([^\"]*)\" alt=\"([^\"]*)\">")
private val markdownExtensions = listOf(StrikethroughExtension.create())
private val special = Regex("[\\\\`*_\\[\\]<>~&]")
private val marked = Regex("^(#{1,6}(\\s|$)|[-+](\\s|$)|-{3,}\\s*$)")
private val counted = Regex("^(\\d+)([.)](\\s|$))")
private val kept = setOf("html", "head", "body", "title", "meta", "p", "br", "div", "strong", "b", "em", "i", "s", "del", "strike", "u", "code", "span", "a", "blockquote", "ul", "ol", "li", "hr", "img", "h1", "h2", "h3", "h4", "h5", "h6")
private val wraps = mapOf(MarkKind.Bold to "**", MarkKind.Italic to "*", MarkKind.Strike to "~~", MarkKind.Code to "`")

data class HtmlCheck(val unsupported: List<String>, val outsidePictures: Int)

private fun escaped(words: String, first: Boolean): String {
    val inside = special.replace(words) { "\\${it.value}" }

    return when {
        !first -> inside
        marked.containsMatchIn(inside) -> "\\$inside"
        else -> counted.replace(inside) { "${it.groupValues[1]}\\${it.groupValues[2]}" }
    }
}

private fun Draft.marksIn(line: Line): List<Mark> = marks.filter { it.end > line.words && it.start < line.end }

private fun Draft.plain(line: Line, index: Int): Boolean {
    (val block, val align, val width) = styleAt(index)
    val on = marksIn(line)
    val spans = on.filter { it.kind != MarkKind.Link }
    val tangled = spans.any { one -> spans.any { other -> one !== other && one.start <= other.end && other.start <= one.end } }
    val crossing = on.filter { it.kind == MarkKind.Link }.any { link -> spans.any { it.start < link.start && it.end > link.start || it.start < link.end && it.end > link.end } }

    return align == Align.Left &&
        block != Block.Waiting &&
        !(block == Block.Picture && width > 0) &&
        on.none { it.kind == MarkKind.Colour || it.kind == MarkKind.Underline } &&
        !tangled &&
        !crossing &&
        SOFT_BREAK !in text.substring(line.words, line.end) &&
        !(block == Block.Paragraph && line.marker.isEmpty() && line.words == line.end)
}

private fun Draft.inlineMarkdown(line: Line): String {
    val on = marksIn(line)
    val cuts = (on.flatMap { listOf(it.start, it.end) } + line.words + line.end).filter { it in line.words..line.end }.distinct().sorted()

    return cuts.zipWithNext().joinToString("") { [from, to] ->
        val here = on.filter { it.start <= from && it.end >= to }
        val words = text.substring(from, to).replace("$GUARD", "")
        val core = words.trim(' ', NO_BREAK)
        val lead = words.takeWhile { it == ' ' || it == NO_BREAK }
        val trail = words.takeLastWhile { it == ' ' || it == NO_BREAK }.takeIf { core.isNotEmpty() }.orEmpty()
        val wrap = here.firstNotNullOfOrNull { wraps[it.kind] }.orEmpty()
        val link = here.firstOrNull { it.kind == MarkKind.Link }
        val marked = if (core.isEmpty()) "" else "$wrap${if (wrap == "`") core else escaped(core, from == line.words)}$wrap"

        if (link == null) "$lead$marked$trail" else "$lead[$marked](${link.address})$trail"
    }
}

private fun Draft.blockMarkdown(line: Line, index: Int): String {
    (val block, val address, val alt) = styleAt(index)

    return when (block) {
        Block.Divider -> "---"
        Block.Picture -> "![${special.replace(alt) { "\\${it.value}" }}]($address)"
        Block.Heading -> "## ${inlineMarkdown(line)}"
        Block.Subheading -> "### ${inlineMarkdown(line)}"
        else -> inlineMarkdown(line)
    }
}

private fun Draft.lineMarkdown(line: Line, index: Int): String {
    val list = when (line.list) {
        LineKind.Bullets -> "- "
        LineKind.Numbers -> "${line.number}. "
        else -> ""
    }

    return (if (line.quote) "> " else "") + list + blockMarkdown(line, index)
}

fun Draft.toMarkdown(): String {
    val lines = linesOf(text).withIndex().toList().dropLastWhile { [_, line] -> text.substring(line.words, line.end).isBlank() }
    val units = mutableListOf<MutableList<IndexedValue<Line>>>()

    for (entry in lines) {
        (val quote, val list) = entry.value
        val above = units.lastOrNull()?.last()?.value
        val joins = above != null && (quote || list != null) && above.quote == quote && (quote || above.list == list)

        if (joins) {
            units.last() += entry
        } else {
            units += mutableListOf(entry)
        }
    }

    return units.joinToString("\n\n") { unit ->
        val quoted = unit.first().value.quote
        val listed = unit.all { it.value.list != null }

        when {
            unit.any { [index, line] -> !plain(line, index) } -> html(unit)
            quoted && !listed -> unit.joinToString("\n>\n") { [index, line] -> lineMarkdown(line, index) }
            else -> unit.joinToString("\n") { [index, line] -> lineMarkdown(line, index) }
        }
    }
}

fun chapterHtml(markdown: String): String = draftOf(renderWith(markdownExtensions, markdown), rich = true).toHtml()

fun chapterMarkdown(html: String): String = draftOf(html, rich = true).toMarkdown()

fun importedMarkdown(html: String): String = chapterMarkdown(Jsoup.parse(html).body().html())

fun waitingIn(markdown: CharSequence): List<LineStyle> = waitingPicture.findAll(markdown).map { found ->
    val [_, address, alt] = found.groupValues

    LineStyle(Block.Waiting, address = Parser.unescapeEntities(address, true), alt = Parser.unescapeEntities(alt, true))
}.toList()

fun checkImport(html: String): HtmlCheck {
    val elements = Jsoup.parse(html).allElements
    val outside = elements.count { it.normalName() == "img" && !it.attr("src").startsWith(STORY_PICTURES) }
    val unsupported = elements.map { it.normalName() }.filter { it !in kept && it != "#root" }.distinct()

    return HtmlCheck(unsupported, outside)
}

fun outsideWords(count: Int): Words = plainPluralWords(R.plurals.editor_outside_pictures, count)
