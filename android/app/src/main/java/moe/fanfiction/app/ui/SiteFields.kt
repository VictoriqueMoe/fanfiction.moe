package moe.fanfiction.app.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.KeyboardActionHandler
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CheckboxDefaults
import androidx.compose.material3.OutlinedSecureTextField
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextFieldLabelScope
import androidx.compose.runtime.Composable
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentType
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp

@Composable
fun SiteField(
    label: String,
    state: TextFieldState,
    modifier: Modifier = Modifier,
    problem: String? = null,
    secret: Boolean = false,
    fills: ContentType? = null,
    keyboard: KeyboardOptions = KeyboardOptions.Default,
    onDone: (() -> Unit)? = null,
    limit: InputTransformation? = null,
    enabled: Boolean = true,
) {
    (val paper, val ink, val muted, val accent, val danger) = Site.colours
    val shape = RoundedCornerShape(12.dp)
    val name: @Composable TextFieldLabelScope.() -> Unit = { Text(label) }
    val help: (@Composable () -> Unit)? = problem?.let { { Text(it, color = danger) } }
    val done = onDone?.let { action -> KeyboardActionHandler { action() } }
    val colors = OutlinedTextFieldDefaults.colors(
        focusedContainerColor = paper,
        unfocusedContainerColor = paper,
        errorContainerColor = paper,
        focusedBorderColor = accent,
        unfocusedBorderColor = ink,
        unfocusedLabelColor = muted,
    )
    val field = modifier.fillMaxWidth().semantics {
        if (fills != null) {
            contentType = fills
        }
    }

    if (secret) {
        OutlinedSecureTextField(
            state = state,
            modifier = field,
            label = name,
            supportingText = help,
            isError = problem != null,
            keyboardOptions = keyboard,
            onKeyboardAction = done,
            shape = shape,
            colors = colors,
        )
    } else {
        OutlinedTextField(
            state = state,
            modifier = field,
            enabled = enabled,
            label = name,
            supportingText = help,
            isError = problem != null,
            inputTransformation = limit,
            lineLimits = TextFieldLineLimits.SingleLine,
            keyboardOptions = keyboard,
            onKeyboardAction = done,
            shape = shape,
            colors = colors,
        )
    }
}

@Composable
fun SiteTextArea(label: String, state: TextFieldState, modifier: Modifier = Modifier, limit: InputTransformation? = null) {
    (val paper, val ink, val muted, val accent) = Site.colours

    OutlinedTextField(
        state = state,
        modifier = modifier.fillMaxWidth(),
        label = { Text(label) },
        inputTransformation = limit,
        lineLimits = TextFieldLineLimits.MultiLine(minHeightInLines = 3),
        keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
        shape = RoundedCornerShape(12.dp),
        colors = OutlinedTextFieldDefaults.colors(
            focusedContainerColor = paper,
            unfocusedContainerColor = paper,
            focusedBorderColor = accent,
            unfocusedBorderColor = ink,
            unfocusedLabelColor = muted,
        ),
    )
}

@Composable
fun rememberField(vararg emptiedBy: Any?, text: String = ""): TextFieldState =
    rememberSaveable(*emptiedBy, saver = TextFieldState.Saver) { TextFieldState(text) }

@Composable
fun SiteCheckbox(
    label: String,
    checked: Boolean,
    onChange: (Boolean) -> Unit,
    modifier: Modifier = Modifier,
    hint: String? = null,
    enabled: Boolean = true,
) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 48.dp)
            .toggleable(value = checked, enabled = enabled, role = Role.Checkbox, onValueChange = onChange),
    ) {
        Checkbox(
            checked = checked,
            onCheckedChange = null,
            enabled = enabled,
            colors = CheckboxDefaults.colors(uncheckedColor = Site.colours.ink, checkedColor = Site.colours.accent),
        )
        Column {
            Text(label)
            if (hint != null) {
                Text(hint, style = SiteText.small, color = Site.colours.muted)
            }
        }
    }
}
