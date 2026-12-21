package moe.fanfiction.app.story

import org.junit.Assert.assertEquals
import org.junit.Test

class PagesTest {
    private fun lines(count: Int, each: Int = 10) = List(count) { (it + 1) * each }

    @Test
    fun `text that fits stays on one page, with its gaps counted`() {
        val leaves = listOf(Leaf(lines(3), gap = 0), Leaf(lines(2), gap = 5))

        assertEquals(listOf(listOf(Slice(0, 0, 3), Slice(1, 0, 2))), cutPages(leaves, height = 55))
    }

    @Test
    fun `a long paragraph is split between lines, and carries on at the top of the next page`() {
        val pages = cutPages(listOf(Leaf(lines(7), gap = 5)), height = 30)

        assertEquals(listOf(listOf(Slice(0, 0, 3)), listOf(Slice(0, 3, 6)), listOf(Slice(0, 6, 7))), pages)
    }

    @Test
    fun `the gap before a paragraph can push it to the next page, where it has no gap`() {
        val leaves = listOf(Leaf(lines(2), gap = 0), Leaf(lines(1), gap = 5), Leaf(lines(2), gap = 5))
        val pages = cutPages(leaves, height = 30)

        assertEquals(listOf(listOf(Slice(0, 0, 2)), listOf(Slice(1, 0, 1), Slice(2, 0, 1)), listOf(Slice(2, 1, 2))), pages)
        assertEquals(listOf(Laid(Slice(1, 0, 1), 0, 10), Laid(Slice(2, 0, 1), 15, 10)), layOut(pages[1], leaves))
    }

    @Test
    fun `a heading never ends a page`() {
        val leaves = listOf(Leaf(lines(2), gap = 0), Leaf(lines(1), gap = 0, staysWithNext = true), Leaf(lines(2), gap = 0))

        assertEquals(listOf(listOf(Slice(0, 0, 2)), listOf(Slice(1, 0, 1), Slice(2, 0, 2))), cutPages(leaves, height = 30))
    }

    @Test
    fun `a heading of several lines moves whole to the next page, and is only cut when no page could hold it`() {
        val leaves = listOf(Leaf(lines(2), gap = 0), Leaf(lines(2), gap = 0, staysWithNext = true), Leaf(lines(1), gap = 0))

        assertEquals(listOf(listOf(Slice(0, 0, 2)), listOf(Slice(1, 0, 2), Slice(2, 0, 1))), cutPages(leaves, height = 30))
        assertEquals(
            listOf(listOf(Slice(0, 0, 3)), listOf(Slice(0, 3, 4))),
            cutPages(listOf(Leaf(lines(4), gap = 0, staysWithNext = true)), height = 30),
        )
    }

    @Test
    fun `a heading with nothing before it stays where it is when what follows cannot fit`() {
        val leaves = listOf(Leaf(lines(1), gap = 0, staysWithNext = true), Leaf(listOf(30), gap = 0))

        assertEquals(listOf(listOf(Slice(0, 0, 1)), listOf(Slice(1, 0, 1))), cutPages(leaves, height = 30))
    }

    @Test
    fun `a picture is never split, and one taller than the page still gets a page`() {
        val leaves = listOf(Leaf(lines(2), gap = 0), Leaf(listOf(25), gap = 0), Leaf(listOf(90), gap = 0), Leaf(lines(1), gap = 0))

        assertEquals(
            listOf(listOf(Slice(0, 0, 2)), listOf(Slice(1, 0, 1)), listOf(Slice(2, 0, 1)), listOf(Slice(3, 0, 1))),
            cutPages(leaves, height = 30),
        )
    }

    @Test
    fun `nothing to show makes no pages`() {
        assertEquals(emptyList<List<Slice>>(), cutPages(emptyList(), height = 30))
        assertEquals(emptyList<List<Slice>>(), cutPages(listOf(Leaf(emptyList(), gap = 0)), height = 30))
    }

    @Test
    fun `a place in the text is found again after the pages are cut differently`() {
        val small = cutPages(listOf(Leaf(lines(2), gap = 0), Leaf(lines(9), gap = 0)), height = 30)
        val large = cutPages(listOf(Leaf(lines(2), gap = 0), Leaf(lines(9), gap = 0)), height = 60)

        assertEquals(2, pageHolding(small, leaf = 1, line = 5))
        assertEquals(1, pageHolding(large, leaf = 1, line = 5))
        assertEquals(0, pageHolding(large, leaf = 0, line = 0))
    }

    @Test
    fun `a place that is no longer there falls to the nearest page after it, or the last`() {
        val pages = cutPages(listOf(Leaf(lines(3), gap = 0), Leaf(lines(3), gap = 0)), height = 30)

        assertEquals(1, pageHolding(pages, leaf = 1, line = 40))
        assertEquals(1, pageHolding(pages, leaf = 9, line = 0))
        assertEquals(0, pageHolding(emptyList(), leaf = 0, line = 0))
    }
}
