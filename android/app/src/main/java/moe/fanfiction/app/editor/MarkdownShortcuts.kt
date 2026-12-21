package moe.fanfiction.app.editor

import moe.fanfiction.app.world.renderWith
import org.commonmark.ext.gfm.strikethrough.StrikethroughExtension

private val shortcutExtensions = listOf(StrikethroughExtension.create())
private val worded = setOf(Block.Paragraph, Block.Heading, Block.Subheading)

val headingMarks = Regex("^#{1,6}\\s+")

data class TextEdit(val text: String, val start: Int, val end: Int)

private fun runLength(text: String, character: Char, fromEnd: Boolean): Int =
    if (fromEnd) text.takeLastWhile { it == character }.length else text.takeWhile { it == character }.length

private fun isWrapped(before: String, after: String, marker: String): Boolean {
    val run = minOf(runLength(before, marker[0], fromEnd = true), runLength(after, marker[0], fromEnd = false))

    return if (marker.length == 1) run == 1 || run >= 3 else run >= marker.length
}

fun wrapInline(edit: TextEdit, marker: String, fallback: String): TextEdit {
    (val text, val start, val end) = edit
    val before = text.substring(0, start)
    val selected = text.substring(start, end)
    val after = text.substring(end)

    if (isWrapped(before, after, marker)) {
        return TextEdit(before.dropLast(marker.length) + selected + after.drop(marker.length), start - marker.length, end - marker.length)
    }

    val inner = selected.ifEmpty { fallback }
    val from = start + marker.length

    return TextEdit(before + marker + inner + marker + after, from, from + inner.length)
}

fun wrapLink(edit: TextEdit, fallback: String): TextEdit {
    (val text, val start, val end) = edit
    val label = text.substring(start, end).ifEmpty { fallback }
    val address = "https://"
    val from = start + label.length + 3

    return TextEdit(text.substring(0, start) + "[$label]($address)" + text.substring(end), from, from + address.length)
}

fun prefixLines(edit: TextEdit, replaces: Regex? = null, prefix: (Int) -> String): TextEdit {
    (val text, val start, val end) = edit
    val from = text.lastIndexOf('\n', start - 1) + 1
    val to = text.indexOf('\n', end).takeIf { it >= 0 } ?: text.length
    val lines = text.substring(from, to).split('\n')
    val already = lines.withIndex().all { [index, line] -> line.startsWith(prefix(index)) }
    val changed = lines.mapIndexed { index, line ->
        when {
            already -> line.drop(prefix(index).length)
            replaces == null -> prefix(index) + line
            else -> prefix(index) + line.replace(replaces, "")
        }
    }.joinToString("\n")

    return TextEdit(text.substring(0, from) + changed + text.substring(to), from, from + changed.length)
}

fun replaceParagraphs(edit: TextEdit, change: (String) -> String): TextEdit {
    (val text, val start, val end) = edit
    val previous = if (start == 0) -1 else text.lastIndexOf("\n\n", start - 1)
    val from = if (previous == -1) 0 else previous + 2
    val to = text.indexOf("\n\n", end).takeIf { it >= 0 } ?: text.length
    val changed = change(text.substring(from, to))

    return TextEdit(text.substring(0, from) + changed + text.substring(to), from, from + changed.length)
}

fun replaceSelection(edit: TextEdit, fallback: String, change: (String) -> String): TextEdit {
    (val text, val start, val end) = edit
    val changed = change(text.substring(start, end).ifEmpty { fallback })

    return TextEdit(text.substring(0, start) + changed + text.substring(end), start, start + changed.length)
}

fun insertBlock(edit: TextEdit, block: String): TextEdit {
    (val text, val start, val end) = edit
    val before = text.substring(0, start).trimEnd()
    val after = text.substring(end).trimStart()
    val head = if (before.isEmpty()) "" else "$before\n\n"
    val tail = if (after.isEmpty()) "" else "\n\n$after"
    val caret = head.length + block.length

    return TextEdit(head + block + tail, caret, caret)
}

private fun read(markdown: String): Draft = draftOf(renderWith(shortcutExtensions, markdown), rich = true)

fun alignedMarkdown(source: String, align: Align): String {
    val draft = read(source)
    val loose = linesOf(draft.text).withIndex().filter { [index, line] -> !line.quote && line.list == null && draft.styleAt(index).block in worded }.map { it.index }

    return draft.copy(styles = draft.styles + loose.associateWith { draft.styleAt(it).copy(align = align) }).toMarkdown()
}

fun colouredMarkdown(source: String, colour: String): String = source.split('\n').joinToString("\n") { words ->
    val draft = read(words)
    val line = linesOf(draft.text).singleOrNull()
    val paragraph = line != null && line.start < line.end && !line.quote && line.list == null && draft.styleAt(0).block == Block.Paragraph

    if (paragraph) "<span style=\"color: $colour\">${draft.toHtml().removePrefix("<p>").removeSuffix("</p>")}</span>" else words
}
