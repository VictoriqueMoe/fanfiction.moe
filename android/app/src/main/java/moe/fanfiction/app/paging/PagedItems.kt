package moe.fanfiction.app.paging

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Modifier
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.ui.Site

fun <T : Any> LazyListScope.pagedItems(
    state: PagedState<T>,
    key: (T) -> Any,
    empty: String,
    onMore: () -> Unit,
    onRetry: () -> Unit,
    onLogIn: () -> Unit,
    row: @Composable (T) -> Unit,
) {
    items(state.items, key = key) { row(it) }
    listEnd(state, empty, onMore, onRetry, onLogIn)
}

fun <T> LazyListScope.listEnd(
    state: PagedState<T>,
    empty: String,
    onMore: () -> Unit,
    onRetry: () -> Unit,
    onLogIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    item(key = "end of the list") {
        Box(modifier) {
            ListEnd(state, empty, onMore, onRetry, onLogIn)
        }
    }
}

@Composable
private fun <T> ListEnd(state: PagedState<T>, empty: String, onMore: () -> Unit, onRetry: () -> Unit, onLogIn: () -> Unit) {
    val problem = state.problem

    when {
        problem != null -> ProblemView(problem, onRetry, onLogIn)
        state.loading -> Text("Loading…", color = Site.colours.muted)
        state.items.isEmpty() && state.hidden > 0 -> Text("Nothing to show: ${hiddenWords(state.hidden, state.hiddenCapped)}.")
        state.items.isEmpty() -> Text(empty)
        state.cutShort -> Text("The list stops here. Search or filter to reach the rest.", color = Site.colours.muted)
        state.hasMore -> LaunchedEffect(state.next) { onMore() }
    }
}
