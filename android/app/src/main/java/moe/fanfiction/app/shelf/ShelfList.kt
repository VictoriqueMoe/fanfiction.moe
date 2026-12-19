package moe.fanfiction.app.shelf

import javax.inject.Inject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch
import moe.fanfiction.app.SiteVisits
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState

private const val NEVER = -1

class ShelfTools @Inject constructor(
    val account: AccountRepository,
    val changes: ShelfChanges,
    val shelf: ShelfRepository,
    val visits: SiteVisits,
)

class ShelfList<T>(
    scope: CoroutineScope,
    private val part: ShelfPart,
    private val tools: ShelfTools,
    key: (T) -> Any,
    private val fetch: suspend (ShelfRequest) -> Result<Page<T>>,
) {
    private val _search = MutableStateFlow("")
    private val list = PagedList(scope, key) { limit, offset ->
        tools.account.known().fold(
            onSuccess = { reader ->
                if (reader is Account.Member) {
                    fetch(ShelfRequest(reader.user.username, _search.value.ifEmpty { null }, limit, offset))
                } else {
                    Result.failure(ApiError.SignedOut())
                }
            },
            onFailure = { Result.failure(it) },
        )
    }
    private var seen = NEVER
    private var seenVisits = 0
    private var wanted = false

    val search: StateFlow<String> = _search
    val state: StateFlow<PagedState<T>> = list.state

    init {
        scope.launch {
            tools.account.memberId.collect { member ->
                if (member != null && wanted) {
                    restart()
                } else {
                    wanted = false
                    seen = NEVER
                    list.clear()
                }
            }
        }
    }

    fun shown() {
        wanted = true

        if (seen != tools.changes.version(part) || seenVisits != tools.visits.returns) {
            refresh()
        }
    }

    fun refresh() {
        caughtUp()
        list.load()
    }

    fun look(text: String) {
        if (text != _search.value) {
            _search.value = text
            restart()
        }
    }

    fun restart() {
        caughtUp()
        list.clear()
        list.load()
    }

    fun change(edit: (List<T>) -> List<T>) {
        list.change(edit)
    }

    fun siteListGrew(by: Int) {
        list.siteListGrew(by)
    }

    fun changedHere(grewBy: Int, edit: (List<T>) -> List<T>) {
        list.change(edit)
        list.siteListGrew(grewBy)
        caughtUp()
    }

    private fun caughtUp() {
        seen = tools.changes.version(part)
        seenVisits = tools.visits.returns
    }

    fun loadMore() {
        list.loadMore()
    }

    fun retry() {
        list.retry()
    }
}
