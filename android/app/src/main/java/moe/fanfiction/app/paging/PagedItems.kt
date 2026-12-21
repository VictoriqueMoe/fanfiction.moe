package moe.fanfiction.app.paging

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf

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
    empty: Words,
    onMore: () -> Unit,
    onRetry: () -> Unit,
    onLogIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    item(key = "end of the list") {
        Box(modifier) {
            ListEnd(state, textOf(empty), onMore, onRetry, onLogIn)
        }
    }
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
        state.loading -> Text(stringResource(R.string.loading), color = Site.colours.muted)
        state.items.isEmpty() && state.hidden > 0 -> Text(stringResource(R.string.paging_nothing_to_show, textOf(hidden(state.hidden, state.hiddenCapped))))
        state.items.isEmpty() -> Text(empty)
        state.cutShort -> Text(stringResource(R.string.paging_cut_short), color = Site.colours.muted)
        state.hasMore -> LaunchedEffect(state.next) { onMore() }
    }
}
