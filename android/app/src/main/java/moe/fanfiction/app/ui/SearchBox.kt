package moe.fanfiction.app.ui

import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.input.ImeAction
import kotlin.time.Duration.Companion.milliseconds
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop

val typingPause = 200.milliseconds

@OptIn(FlowPreview::class)
@Composable
fun SearchBox(label: String, text: TextFieldState, onSearch: (String) -> Unit, modifier: Modifier = Modifier, onSubmit: (String) -> Unit = {}) {
    val search by rememberUpdatedState(onSearch)
    val focus = LocalFocusManager.current

    LaunchedEffect(text) {
        snapshotFlow { text.text.trim().toString() }.distinctUntilChanged().drop(1).debounce(typingPause).collectLatest { search(it) }
    }

    SiteField(
        label = label,
        state = text,
        modifier = modifier,
        keyboard = KeyboardOptions(imeAction = ImeAction.Search),
        onDone = {
            focus.clearFocus()
            onSubmit(text.text.trim().toString())
        },
    )
}
