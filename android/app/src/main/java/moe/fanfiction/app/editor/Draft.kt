package moe.fanfiction.app.editor

import kotlinx.serialization.Serializable

enum class MarkKind {
    Link,
    Bold,
    Italic,
    Strike,
    Underline,
    Code,
    Colour,
}

enum class LineKind {
    Quote,
    Bullets,
    Numbers,
}

enum class Block {
    Paragraph,
    Heading,
    Subheading,
    Divider,
    Picture,
    Waiting,
}

enum class Align {
    Left,
    Centre,
    Right,
    Justify,
}

@Serializable
data class Mark(val kind: MarkKind, val start: Int, val end: Int, val address: String = "")

@Serializable
data class LineStyle(
    val block: Block = Block.Paragraph,
    val align: Align = Align.Left,
    val address: String = "",
    val alt: String = "",
    val width: Int = 0,
    val height: Int = 0,
)

@Serializable
data class Draft(
    val text: String = "",
    val marks: List<Mark> = emptyList(),
    val from: Int = text.length,
    val to: Int = from,
    val typing: Set<MarkKind> = emptySet(),
    val styles: Map<Int, LineStyle> = emptyMap(),
)

data class Line(val start: Int, val end: Int, val quote: Boolean, val list: LineKind?, val number: Int, val marker: String) {
    val words: Int
        get() = start + marker.length

    val listStart: Int
        get() = if (quote) start + QUOTE.length else start
}

val wholeBlocks = setOf(Block.Divider, Block.Picture, Block.Waiting)

const val QUOTE = "> "
const val BULLET = "• "
private val markers = Regex("^(> )?(?:(• )|(\\d{1,9})\\. )?")
private val typedBullet = Regex("^(?:> )?[-*]$")
private val written = listOf(MarkKind.Bold, MarkKind.Italic, MarkKind.Strike)
private val scheme = Regex("^(https?://|mailto:)", RegexOption.IGNORE_CASE)

fun linesOf(text: String): List<Line> {
    val lines = mutableListOf<Line>()
    var start = 0

    for (words in text.split('\n')) {
        val found = markers.find(words)?.groupValues ?: listOf("", "", "", "")
        val [_, quoted, bullet, counted] = found
        val quote = quoted.isNotEmpty()
        val number = counted.toIntOrNull() ?: 0
        val above = lines.lastOrNull()
        val follows = above?.list == LineKind.Numbers && above.quote == quote && number == above.number + 1
        val list = when {
            bullet.isNotEmpty() -> LineKind.Bullets
            number == 1 || follows -> LineKind.Numbers
            else -> null
        }
        val listed = when (list) {
            LineKind.Bullets -> BULLET
            LineKind.Numbers -> "$counted. "
            else -> ""
        }

        lines += Line(start, start + words.length, quote, list, if (list == LineKind.Numbers) number else 0, quoted + listed)
        start += words.length + 1
    }

    return lines
}

fun tidy(marks: List<Mark>): List<Mark> {
    val joined = mutableListOf<Mark>()

    for (mark in marks.filter { it.start < it.end }.sortedWith(compareBy({ it.kind }, { it.start }))) {
        val last = joined.lastOrNull()

        if (last != null && last.kind == mark.kind && last.address == mark.address && mark.start <= last.end) {
            joined[joined.lastIndex] = last.copy(end = maxOf(last.end, mark.end))
        } else {
            joined += mark
        }
    }

    return joined
}

private fun List<Mark>.without(kind: MarkKind, start: Int, end: Int): List<Mark> = flatMap { mark ->
    if (mark.kind != kind || mark.end <= start || mark.start >= end) {
        listOf(mark)
    } else {
        listOf(mark.copy(end = minOf(mark.end, start)), mark.copy(start = maxOf(mark.start, end)))
    }
}.filter { it.start < it.end }

private fun Draft.covered(kind: MarkKind, start: Int, end: Int): Boolean {
    val parts = linesOf(text).map { maxOf(it.words, start) to minOf(it.end, end) }.filter { [first, last] -> first < last }

    return parts.isNotEmpty() && parts.all { [first, last] -> marks.any { it.kind == kind && it.start <= first && it.end >= last } }
}

fun Draft.kindsAt(caret: Int): Set<MarkKind> =
    if (caret == 0) emptySet() else written.filter { covered(it, caret - 1, caret) }.toSet()

fun Draft.replace(start: Int, end: Int, with: String): Draft {
    val grown = with.length - (end - start)

    fun opening(at: Int) = when {
        at >= end -> at + grown
        at < start -> at
        else -> start + with.length
    }

    fun closing(at: Int) = when {
        at <= start -> at
        at >= end -> at + grown
        else -> start
    }

    return copy(
        text = text.replaceRange(start, end, with),
        marks = tidy(marks.map { it.copy(start = opening(it.start), end = closing(it.end)) }),
        from = opening(from),
        to = opening(to),
        styles = restyled(start, end, with),
    )
}

private fun Draft.restyled(start: Int, end: Int, with: String): Map<Int, LineStyle> {
    if (styles.isEmpty()) {
        return styles
    }

    val first = text.substring(0, start).count { it == '\n' }
    val removed = text.substring(start, end).count { it == '\n' }
    val added = with.count { it == '\n' }
    val fromLineStart = start == 0 || text[start - 1] == '\n'
    val pushesDown = start == end && fromLineStart && (with.endsWith('\n') || (added > 0 && styles[first]?.block in wholeBlocks))
    val dropsWholeLines = fromLineStart && removed > 0 && with.isEmpty()
    val lineEnd = text.indexOf('\n', start).let { if (it < 0) text.length else it }
    val replacesBlock = fromLineStart && start < end && end >= lineEnd && styles[first]?.block in wholeBlocks
    val carried = styles[first]?.takeIf { it.block == Block.Paragraph && it.align != Align.Left && !pushesDown }?.let { LineStyle(align = it.align) }
    val moved = styles.mapNotNull { [line, style] ->
        when {
            pushesDown && line >= first -> line + added to style
            line < first -> line to style
            dropsWholeLines && line < first + removed -> null
            dropsWholeLines -> line - removed to style
            line == first && replacesBlock -> null
            line == first -> line to style
            line <= first + removed -> null
            else -> line - removed + added to style
        }
    }.toMap()

    return if (carried == null) moved else moved + (first + 1..first + added).associateWith { carried }
}

fun Draft.typed(newText: String, newFrom: Int, newTo: Int): Draft {
    val followed = follow(newText, newFrom, newTo)
    val grewBy = newText.length - text.length
    val atCaret = newFrom == newTo

    if (newText == text) {
        return followed
    }

    if (breaksBlock(newText)) {
        return this
    }

    val edited = when {
        atCaret && grewBy == 1 && newFrom > 0 -> followed.carriedOn(newFrom - 1)
        atCaret && grewBy == -1 && from == to -> followed.unmarked(this, newFrom)
        else -> followed
    }

    return edited.recounted(this).settled()
}

fun Draft.follow(newText: String, newFrom: Int, newTo: Int): Draft {
    if (newText == text) {
        val kinds = when {
            newFrom == from && newTo == to -> typing
            newFrom < newTo -> written.filter { covered(it, newFrom, newTo) }.toSet()
            else -> kindsAt(newFrom)
        }

        return copy(from = newFrom, to = newTo, typing = kinds)
    }

    var after = 0
    while (after < minOf(text.length, newText.length - newTo) && text[text.length - 1 - after] == newText[newText.length - 1 - after]) {
        after++
    }

    var before = 0
    while (before < minOf(text.length, newText.length) - after && text[before] == newText[before]) {
        before++
    }

    val oldEnd = text.length - after
    val newEnd = newText.length - after
    val keptEnd = before + minOf(oldEnd - before, newEnd - before)
    val edited = replace(before, oldEnd, newText.substring(before, newEnd)).copy(from = newFrom, to = newTo)
    val marks = written.fold(edited.marks) { marks, kind ->
        val replaced = if (before < oldEnd && covered(kind, before, oldEnd)) listOf(Mark(kind, before, keptEnd)) else emptyList()
        val added = if (kind in typing) listOf(Mark(kind, keptEnd, newEnd)) else emptyList()

        marks.without(kind, before, newEnd) + replaced + added
    }

    return edited.copy(marks = tidy(marks))
}

private fun Draft.carriedOn(at: Int): Draft {
    val lines = linesOf(text)
    val index = lines.indexOfFirst { at in it.start..it.end }
    val line = lines[index]
    val below = lines.getOrNull(index + 1)

    return when {
        text[at] == ' ' && typedBullet.matches(text.substring(line.start, at)) -> replace(at - 1, at + 1, BULLET)
        text[at] != '\n' || below == null || line.marker.isEmpty() -> this
        line.words == at && below.start == below.end -> replace(if (line.list == null) line.start else line.listStart, at + 1, "")
        else -> replace(at + 1, at + 1, markerBelow(line))
    }
}

private fun markerBelow(line: Line): String {
    val quote = if (line.quote) QUOTE else ""

    return when (line.list) {
        LineKind.Bullets -> quote + BULLET
        LineKind.Numbers -> "$quote${line.number + 1}. "
        else -> quote
    }
}

private fun Draft.unmarked(before: Draft, caret: Int): Draft {
    val line = linesOf(before.text).first { caret in it.start..it.end }

    if (line.marker.isEmpty() || before.from != line.words || caret != line.words - 1) {
        return this
    }

    return replace(if (line.list == null) line.start else line.listStart, caret, "")
}

fun Draft.recounted(before: Draft): Draft {
    val was = linesOf(before.text)
    val now = linesOf(text)

    if ((was + now).none { it.list == LineKind.Numbers }) {
        return this
    }

    fun words(draft: Draft, line: Line) = draft.text.substring(line.start, line.end)

    val same = was.asReversed().zip(now.asReversed()).takeWhile { [old, new] -> words(before, old) == words(this, new) }.size
    var draft = this
    var shift = 0
    var above: Line? = null

    for ([index, line] in now.withIndex()) {
        val fromEnd = now.size - index
        val counted = line.list == LineKind.Numbers || (fromEnd <= same && was[was.size - fromEnd].list == LineKind.Numbers)

        if (!counted) {
            above = null
            continue
        }

        val number = if (above?.quote == line.quote) above.number + 1 else 1
        val digits = text.substring(line.listStart).takeWhile { it.isDigit() }
        val start = line.listStart + shift

        if (digits != "$number") {
            draft = draft.replace(start, start + digits.length, "$number")
            shift += "$number".length - digits.length
        }
        above = line.copy(number = number)
    }

    return draft
}

fun Draft.isOn(kind: MarkKind): Boolean = when {
    from < to -> covered(kind, from, to)
    kind == MarkKind.Link -> linkHere() != null
    else -> kind in typing
}

fun Draft.toggle(kind: MarkKind): Draft = when {
    from == to -> copy(typing = if (kind in typing) typing - kind else typing + kind)
    covered(kind, from, to) -> copy(marks = tidy(marks.without(kind, from, to)), typing = typing - kind)
    else -> copy(marks = tidy(marks + Mark(kind, from, to)), typing = typing + kind)
}

private fun Line.has(kind: LineKind): Boolean = if (kind == LineKind.Quote) quote else list == kind

private fun Draft.chosenLines(): List<Line> = linesOf(text).filter { it.start <= to && it.end >= from }

fun Draft.isOn(kind: LineKind): Boolean = chosenLines().all { it.has(kind) }

fun Draft.toggle(kind: LineKind): Draft {
    val lines = chosenLines()
    val takingOff = lines.all { it.has(kind) }

    return lines.withIndex().reversed().fold(this) { draft, [index, line] ->
        when {
            kind == LineKind.Quote && takingOff -> draft.replace(line.start, line.listStart, "")
            kind == LineKind.Quote -> draft.replace(line.start, line.listStart, QUOTE)
            takingOff -> draft.replace(line.listStart, line.words, "")
            kind == LineKind.Bullets -> draft.replace(line.listStart, line.words, BULLET)
            else -> draft.replace(line.listStart, line.words, "${index + 1}. ")
        }
    }.recounted(this)
}

fun Draft.linkHere(): Mark? = marks.firstOrNull { it.kind == MarkKind.Link && it.start <= from && it.end >= to }

fun Draft.link(address: String): Draft {
    val typed = address.trim()
    val full = if (typed.isEmpty() || scheme.containsMatchIn(typed)) typed else "https://$typed"
    val here = linkHere()
    val start = if (from < to) from else here?.start ?: from
    val end = if (from < to) to else here?.end ?: to

    if (full.isEmpty()) {
        return copy(marks = tidy(marks.without(MarkKind.Link, start, end)))
    }

    if (start == end) {
        val added = replace(start, end, full)

        return added.copy(marks = tidy(added.marks + Mark(MarkKind.Link, start, start + full.length, full)))
    }

    return copy(marks = tidy(marks.without(MarkKind.Link, start, end) + Mark(MarkKind.Link, start, end, full)))
}
