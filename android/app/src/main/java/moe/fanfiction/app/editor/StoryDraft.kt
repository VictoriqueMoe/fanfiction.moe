package moe.fanfiction.app.editor

private const val OPAQUE = 0xFF000000.toInt()
private const val HEX = 16
private val shortHex = Regex("^#([0-9a-f])([0-9a-f])([0-9a-f])$", RegexOption.IGNORE_CASE)
private val longHex = Regex("^#([0-9a-f]{6})$", RegexOption.IGNORE_CASE)
private val rgb = Regex("^rgb\\(\\s*(\\d{1,3})\\s*,\\s*(\\d{1,3})\\s*,\\s*(\\d{1,3})\\s*\\)$", RegexOption.IGNORE_CASE)

fun colourValue(text: String): Int? {
    val trimmed = text.trim()
    val short = shortHex.find(trimmed)?.groupValues?.drop(1)?.joinToString("") { it + it }
    val hex = short ?: longHex.find(trimmed)?.groupValues?.get(1)
    val parts = rgb.find(trimmed)?.groupValues?.drop(1)?.map { it.toInt() }

    return when {
        hex != null -> OPAQUE or hex.toInt(HEX)
        parts != null && parts.all { it in 0..255 } -> OPAQUE or (parts[0] shl 16) or (parts[1] shl 8) or parts[2]
        else -> null
    }
}

fun hexOf(colour: Int): String = "#%06x".format(colour and 0xFFFFFF)

fun Draft.styleAt(line: Int): LineStyle = styles[line] ?: LineStyle()

private fun Draft.chosenIndexes(): List<Int> = linesOf(text).withIndex().filter { [_, line] -> line.start <= to && line.end >= from }.map { it.index }

private fun Draft.restyle(change: (LineStyle) -> LineStyle): Draft {
    val changed = chosenIndexes().filter { styleAt(it).block !in wholeBlocks }.associateWith { change(styleAt(it)) }

    return copy(styles = (styles + changed).filterValues { it != LineStyle() })
}

fun Draft.isBlock(block: Block): Boolean = chosenIndexes().all { styleAt(it).block == block }

fun Draft.toggleBlock(block: Block): Draft {
    val to = if (isBlock(block)) Block.Paragraph else block

    return restyle { it.copy(block = to) }
}

fun Draft.alignment(): Align = chosenIndexes().map { styleAt(it).align }.distinct().singleOrNull() ?: Align.Left

fun Draft.align(align: Align): Draft = restyle { it.copy(align = align) }

fun Draft.colourHere(): String? = marks.firstOrNull { it.kind == MarkKind.Colour && it.start <= from && it.end >= to && from < to }?.address

fun Draft.colour(colour: String?): Draft {
    if (from == to) {
        return this
    }

    val cleared = marks.flatMap { mark ->
        if (mark.kind != MarkKind.Colour || mark.end <= from || mark.start >= to) {
            listOf(mark)
        } else {
            listOf(mark.copy(end = minOf(mark.end, from)), mark.copy(start = maxOf(mark.start, to)))
        }
    }

    return copy(marks = tidy(cleared + listOfNotNull(colour?.let { Mark(MarkKind.Colour, from, to, it) })))
}

fun Draft.insert(style: LineStyle): Draft {
    val lines = linesOf(text)
    val index = lines.indexOfLast { it.start <= to }
    (val start, val end) = lines[index]
    val words = labelOf(style)
    val empty = start == end && styleAt(index).block !in wholeBlocks
    val at = if (empty) index else index + 1
    val last = at >= lines.size - (if (empty) 1 else 0)
    val added = if (empty) replace(start, end, words) else replace(end, end, "\n$words")
    val after = (if (empty) start else end + 1) + words.length
    val open = if (last) added.replace(after, after, "\n") else added
    val caret = minOf(after + 1, open.text.length)

    return open.copy(styles = open.styles + (at to style), from = caret, to = caret).recounted(this)
}

fun labelOf(style: LineStyle): String = if (style.block == Block.Divider) DIVIDER else pictureWords(style)

fun Draft.settled(): Draft {
    var draft = this

    for ([index, style] in styles.toList().sortedByDescending { it.first }) {
        val line = linesOf(draft.text).getOrNull(index)

        if (style.block !in wholeBlocks || line == null) {
            continue
        }

        val label = labelOf(style)
        val words = draft.text.substring(line.words, line.end)
        val before = line.end - label.length

        draft = when {
            words == label -> draft
            words.isEmpty() -> draft.copy(styles = draft.styles - index)
            words.startsWith(label) -> draft.replace(line.words + label.length, line.words + label.length, "\n")
            words.endsWith(label) -> draft.replace(before, before, "\n").let { split ->
                split.copy(
                    styles = split.styles - index + (index + 1 to style),
                    from = if (draft.from <= before) draft.from else split.from,
                    to = if (draft.to <= before) draft.to else split.to,
                )
            }
            else -> draft.replace(line.words, line.end, label).let { mended -> mended.copy(styles = mended.styles + (index to style)) }
        }
    }

    return draft
}

fun Draft.breaksBlock(newText: String): Boolean {
    if (styles.none { it.value.block in wholeBlocks }) {
        return false
    }

    val after = text.commonSuffixWith(newText).length
    val start = minOf(text.commonPrefixWith(newText).length, text.length - after, newText.length - after)
    val end = text.length - after
    val added = newText.length - after - start
    val lines = linesOf(text)

    return styles.filterValues { it.block in wholeBlocks }.keys.mapNotNull(lines::getOrNull).any { line ->
        val covered = start <= line.start && end >= line.end
        val inside = (start < line.end && end > line.words) || (start == end && start > line.words && start < line.end)
        val joined = end == line.start && start < end && added == 0 && start > 0 && text[start - 1] != '\n'

        !covered && (inside || joined)
    }
}

fun Draft.pictures(): List<Pair<Int, LineStyle>> = styles.filterValues { it.block == Block.Picture || it.block == Block.Waiting }.toList().sortedBy { it.first }

fun Draft.withPicture(index: Int, style: LineStyle): Draft {
    (val words, val end) = linesOf(text).getOrNull(index) ?: return this
    val changed = replace(words, end, pictureWords(style))

    return changed.copy(styles = changed.styles + (index to style))
}

fun Draft.withoutLine(index: Int): Draft {
    val lines = linesOf(text)
    (val start, val end) = lines.getOrNull(index) ?: return this
    val removed = when {
        index < lines.lastIndex -> replace(start, end + 1, "")
        index > 0 -> replace(start - 1, end, "")
        else -> replace(start, end, "")
    }

    return if (lines.size == 1) removed.copy(styles = emptyMap()) else removed
}

fun waiting(html: String): Int = draftOf(html, rich = true).styles.count { it.value.block == Block.Waiting }
