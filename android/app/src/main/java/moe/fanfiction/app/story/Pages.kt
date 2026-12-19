package moe.fanfiction.app.story

data class Leaf(val lines: List<Int>, val gap: Int, val staysWithNext: Boolean = false)

data class Slice(val leaf: Int, val from: Int, val to: Int)

data class Laid(val slice: Slice, val top: Int, val height: Int)

fun topOf(leaf: Leaf, line: Int): Int = if (line == 0) 0 else leaf.lines[line - 1]

private fun heightOf(leaves: List<Leaf>, slice: Slice): Int {
    (val leaf, val from, val to) = slice
    val cut = leaves[leaf]

    return cut.lines[to - 1] - topOf(cut, from)
}

private fun isWhole(leaves: List<Leaf>, slice: Slice): Boolean {
    (val leaf, val from, val to) = slice

    return from == 0 && to == leaves[leaf].lines.size
}

fun layOut(page: List<Slice>, leaves: List<Leaf>): List<Laid> {
    var bottom = 0

    return page.mapIndexed { index, slice ->
        val top = if (index == 0) 0 else bottom + leaves[slice.leaf].gap
        val height = heightOf(leaves, slice)
        bottom = top + height

        Laid(slice, top, height)
    }
}

fun cutPages(leaves: List<Leaf>, height: Int): List<List<Slice>> {
    val pages = mutableListOf<List<Slice>>()
    var page = listOf<Slice>()
    var used = 0

    fun turnOver() {
        val headings = page.takeLastWhile { leaves[it.leaf].staysWithNext && isWhole(leaves, it) }
        val carried = if (headings.size == page.size) emptyList() else headings

        pages += page.dropLast(carried.size)
        page = carried
        used = layOut(carried, leaves).lastOrNull()?.let { (val top, val height) -> top + height } ?: 0
    }

    for ([index, leaf] in leaves.withIndex()) {
        var from = 0

        while (from < leaf.lines.size) {
            val gap = if (page.isEmpty()) 0 else leaf.gap
            val top = topOf(leaf, from)
            val room = height - used - gap
            var to = from

            while (to < leaf.lines.size && leaf.lines[to] - top <= room) {
                to++
            }

            val cutsHeading = leaf.staysWithNext && from == 0 && to < leaf.lines.size

            if ((to == from || cutsHeading) && page.isNotEmpty()) {
                turnOver()
                continue
            }

            if (to == from) {
                to = from + 1
            }

            page = page + Slice(index, from, to)
            used += gap + leaf.lines[to - 1] - top
            from = to

            if (from < leaf.lines.size) {
                turnOver()
            }
        }
    }

    if (page.isNotEmpty()) {
        pages += page
    }

    return pages
}

fun pageHolding(pages: List<List<Slice>>, leaf: Int, line: Int): Int {
    val exact = pages.indexOfFirst { page -> page.any { (val held = leaf, val from, val to) -> held == leaf && line >= from && line < to } }

    if (exact >= 0) {
        return exact
    }

    return pages.indexOfFirst { page -> page.any { it.leaf >= leaf } }.takeIf { it >= 0 } ?: maxOf(0, pages.lastIndex)
}
