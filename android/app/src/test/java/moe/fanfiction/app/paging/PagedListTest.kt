package moe.fanfiction.app.paging

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.R
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.ui.Counted
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

class PagedListTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val asked = mutableListOf<Int>()

    private fun numbers(total: Int, capped: Boolean = false) = PagedList<Int>(CoroutineScope(Dispatchers.Main), { it }) { limit, offset ->
        asked += offset
        val from = minOf(offset, LAST_OFFSET)
        Result.success(Page((from until minOf(total, from + limit)).toList(), if (capped) minOf(total, 1000) else total, totalCapped = capped))
    }

    private fun PagedList<Int>.loadAll() {
        load()
        repeat(200) { loadMore() }
    }

    @Test
    fun `pages follow on until the end and then nothing more is asked for`() {
        val list = numbers(45)

        list.loadAll()

        assertEquals((0 until 45).toList(), list.state.value.items)
        assertEquals(listOf(0, 20, 40), asked)
        assertFalse(list.state.value.cutShort)
    }

    @Test
    fun `a list longer than the site can page through stops and says so`() {
        val list = numbers(5000)

        list.loadAll()

        assertEquals(LAST_OFFSET, asked.last())
        assertEquals(51, asked.size)
        assertEquals(1020, list.state.value.items.size)
        assertTrue(list.state.value.cutShort)
    }

    @Test
    fun `a total the site stopped counting at is not the end`() {
        val list = numbers(5000, capped = true)

        list.loadAll()

        assertEquals(1020, list.state.value.items.size)
        assertTrue(list.state.value.cutShort)
    }

    @Test
    fun `rows that leave the site's list do not make the next page skip any`() {
        val site = (0 until 60).toMutableList()
        val list = PagedList<Int>(CoroutineScope(Dispatchers.Main), { it }) { limit, offset ->
            Result.success(Page(site.drop(offset).take(limit), site.size))
        }
        list.load()

        site.removeAll(listOf(3, 4, 5))
        list.siteListGrew(by = -3)
        list.loadMore()

        assertEquals((0 until 40).toList(), list.state.value.items)
    }

    @Test
    fun `an empty last page does not wipe the count the site gave before`() {
        val list = PagedList<Int>(CoroutineScope(Dispatchers.Main), { it }) { limit, offset ->
            Result.success(if (offset == 0) Page((0 until limit).toList(), 25, hidden = 3) else Page(emptyList(), 0))
        }

        list.loadAll()

        assertEquals("25 and 3", with(list.state.value) { "$total and $hidden" })
        assertTrue(list.state.value.finished)
    }

    @Test
    fun `a failure keeps what is there, and trying again carries on from it`() {
        var online = true
        val list = PagedList<Int>(CoroutineScope(Dispatchers.Main), { it }) { limit, offset ->
            if (online) Result.success(Page((offset until offset + limit).toList(), 60)) else Result.failure(ApiError.Offline())
        }
        list.load()

        online = false
        list.loadMore()
        assertEquals(20, list.state.value.items.size)
        assertTrue(list.state.value.problem is ApiError.Offline)

        online = true
        list.retry()
        assertEquals(40, list.state.value.items.size)
    }

    @Test
    fun `rows the site sends on top of a page do not move where the next page starts`() {
        val offsets = mutableListOf<Int>()
        val list = PagedList<String>(CoroutineScope(Dispatchers.Main), { it }) { limit, offset ->
            offsets += offset
            Result.success(Page((offset until offset + limit).map { "thread $it" } + "extra $offset", 40, counted = limit))
        }

        list.load()
        list.loadMore()

        assertEquals(listOf(0, 20), offsets)
        assertEquals(42, list.state.value.items.size)
        assertFalse(list.state.value.hasMore)
    }

    @Test
    fun `counts say what is hidden`() {
        assertEquals(Counted(R.plurals.stories, 6, "6"), countLine(PagedState<Int>(total = 6), R.plurals.stories))
        assertEquals(
            words(R.string.shown_and_hidden, Counted(R.plurals.stories, 1, "1"), words(R.string.hidden_due_to_filters, "2")),
            countLine(PagedState<Int>(total = 1, hidden = 2), R.plurals.stories),
        )
        assertEquals(
            words(R.string.shown_and_hidden, Counted(R.plurals.stories, Int.MAX_VALUE, "1,000+"), words(R.string.hidden_due_to_filters, "1,000+")),
            countLine(PagedState<Int>(total = 1000, totalCapped = true, hidden = 1000, hiddenCapped = true), R.plurals.stories),
        )
    }
}
