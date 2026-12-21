package moe.fanfiction.app.paging

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

const val PAGE_SIZE = 20
const val LAST_OFFSET = 1000

data class Page<T>(
    val items: List<T>,
    val total: Int,
    val hidden: Int = 0,
    val totalCapped: Boolean = false,
    val hiddenCapped: Boolean = false,
    val counted: Int = items.size,
)

data class PagedState<T>(
    val items: List<T> = emptyList(),
    val total: Int = 0,
    val hidden: Int = 0,
    val totalCapped: Boolean = false,
    val hiddenCapped: Boolean = false,
    val next: Int = 0,
    val finished: Boolean = false,
    val loading: Boolean = true,
    val refreshing: Boolean = false,
    val problem: Throwable? = null,
) {
    val hasMore: Boolean
        get() = !finished && next <= LAST_OFFSET

    val cutShort: Boolean
        get() = !finished && next > LAST_OFFSET
}

class PagedList<T>(
    private val scope: CoroutineScope,
    private val key: (T) -> Any,
    private val fetch: suspend (limit: Int, offset: Int) -> Result<Page<T>>,
) {
    private val _state = MutableStateFlow(PagedState<T>())
    private var job: Job? = null
    private var fromTop = true

    val state: StateFlow<PagedState<T>> = _state

    fun load() {
        request(offset = 0)
    }

    fun loadMore() {
        val state = _state.value

        if (!state.loading && state.problem == null && state.hasMore) {
            request(state.next)
        }
    }

    fun retry() {
        request(if (fromTop) 0 else _state.value.next)
    }

    fun clear() {
        job?.cancel()
        _state.value = PagedState()
    }

    fun change(edit: (List<T>) -> List<T>) {
        _state.update { it.copy(items = edit(it.items)) }
    }

    fun siteListGrew(by: Int) {
        _state.update { it.copy(next = maxOf(0, it.next + by), total = maxOf(0, it.total + by)) }
    }

    private fun request(offset: Int) {
        job?.cancel()
        fromTop = offset == 0
        _state.update { it.copy(loading = true, refreshing = fromTop && it.items.isNotEmpty(), problem = null) }
        job = scope.launch {
            fetch(PAGE_SIZE, offset)
                .onSuccess { page -> _state.update { it.with(page, offset) } }
                .onFailure { problem -> _state.update { it.copy(loading = false, refreshing = false, problem = problem) } }
        }
    }

    private fun PagedState<T>.with(page: Page<T>, offset: Int): PagedState<T> {
        val before = if (offset == 0) emptyList() else items
        val next = offset + page.counted

        if (offset > 0 && page.items.isEmpty()) {
            return copy(finished = true, loading = false)
        }

        return PagedState(
            items = (before + page.items).distinctBy(key),
            total = page.total,
            hidden = page.hidden,
            totalCapped = page.totalCapped,
            hiddenCapped = page.hiddenCapped,
            next = next,
            finished = page.items.isEmpty() || (!page.totalCapped && next >= page.total),
            loading = false,
        )
    }
}
