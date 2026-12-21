package moe.fanfiction.app.write

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.flow.drop
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.editor.EditorState
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteTextArea
import moe.fanfiction.app.ui.dashedLine

@Composable
fun FormField(
    label: String,
    value: String,
    onChange: (String) -> Unit,
    modifier: Modifier = Modifier,
    restored: Int = 0,
    limit: InputTransformation? = null,
    secret: Boolean = false,
    keyboard: KeyboardOptions = KeyboardOptions.Default,
    lines: Boolean = false,
) {
    val state = remember(restored) { TextFieldState(value) }
    val report by rememberUpdatedState(onChange)

    LaunchedEffect(state) {
        snapshotFlow { state.text.toString() }.drop(1).collect { report(it) }
    }

    if (lines) {
        SiteTextArea(label, state, modifier, limit)
    } else {
        SiteField(label, state, modifier, secret = secret, keyboard = keyboard, limit = limit)
    }
}

@Composable
fun FormEditor(label: String, html: String, onChange: (String) -> Unit, restored: Int = 0, hint: String = "", most: Int = 0) {
    val editor = remember(restored) { EditorState(html) }
    val report by rememberUpdatedState(onChange)

    LaunchedEffect(editor) {
        snapshotFlow { editor.html }.drop(1).collect { report(it) }
    }

    TextEditor(label, editor, hint = hint, below = {
        if (most > 0) {
            val length = textLength(editor.draft.text)

            Text(stringResource(R.string.write_characters_of, counted(length), counted(most)), color = if (length > most) Site.colours.danger else Site.colours.muted)
        }
    })
}

@Composable
fun KeptNotice(kept: String?, offered: Boolean, onCarryOn: () -> Unit, onDiscard: () -> Unit) {
    if (kept == null) {
        return
    }

    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(kept)
        if (offered) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SiteButton(stringResource(R.string.write_carry_on), onCarryOn)
                SiteButton(stringResource(R.string.write_discard_them), onDiscard, primary = false)
            }
        }
    }
}

@Composable
fun ChosenRow(name: String, hint: String, onRemove: () -> Unit, modifier: Modifier = Modifier, remove: String = stringResource(R.string.remove)) {
    FlowRow(
        horizontalArrangement = Arrangement.SpaceBetween,
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = modifier.fillMaxWidth().dashedLine(Site.colours.rule),
    ) {
        Column(Modifier.weight(1f)) {
            Text(name)
            if (hint.isNotEmpty()) {
                Hint(hint)
            }
        }
        SiteButton(remove, onRemove, primary = false, small = true)
    }
}
