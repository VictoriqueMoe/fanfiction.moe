package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.RadioButton
import androidx.compose.material3.RadioButtonDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import androidx.compose.ui.window.DialogWindowProvider
import androidx.core.view.WindowCompat
import moe.fanfiction.app.R

private const val ENOUGH_TO_SEARCH = 12
private val pickShape = RoundedCornerShape(12.dp)

@Composable
fun SitePickOne(label: String, choices: List<Choice<String>>, chosen: String, onChoose: (String) -> Unit, modifier: Modifier = Modifier) {
    var picking by rememberSaveable { mutableStateOf(false) }

    PickRow(label, choices.firstOrNull { it.value == chosen }?.label ?: chosen, modifier) { picking = true }

    if (picking) {
        PickPage(label, choices, onClose = { picking = false }) { choice ->
            SiteRadio(choice.label, choice.value == chosen, {
                onChoose(choice.value)
                picking = false
            })
        }
    }
}

@Composable
fun SitePickSeveral(
    label: String,
    choices: List<Choice<String>>,
    chosen: List<String>,
    most: Int,
    none: String,
    onChoose: (List<String>) -> Unit,
    modifier: Modifier = Modifier,
) {
    var picking by rememberSaveable { mutableStateOf(false) }
    val names = chosen.map { value -> choices.firstOrNull { it.value == value }?.label ?: value }

    PickRow(label, names.joinToString(", ").ifEmpty { none }, modifier) { picking = true }

    if (picking) {
        PickPage(label, choices, hint = if (most < choices.size) stringResource(R.string.ui_pick_up_to, most) else "", onClose = { picking = false }) { choice ->
            val on = choice.value in chosen

            if (on || chosen.size < most) {
                SiteCheckbox(choice.label, on, { onChoose(if (it) chosen + choice.value else chosen - choice.value) })
            } else {
                Text(choice.label, color = Site.colours.muted, modifier = Modifier.padding(vertical = 13.dp))
            }
        }
    }
}

@Composable
fun SiteRadio(label: String, chosen: Boolean, onChoose: () -> Unit, modifier: Modifier = Modifier, hint: String? = null) {
    (val ink, val muted, val accent) = Site.colours

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 48.dp)
            .selectable(selected = chosen, role = Role.RadioButton, onClick = onChoose),
    ) {
        RadioButton(selected = chosen, onClick = null, colors = RadioButtonDefaults.colors(selectedColor = accent, unselectedColor = ink))
        Column {
            Text(label)
            if (hint != null) {
                Text(hint, style = SiteText.small, color = muted)
            }
        }
    }
}

@Composable
private fun PickRow(label: String, value: String, modifier: Modifier, onClick: () -> Unit) {
    (val page, val ink, val muted) = Site.colours

    FlowRow(
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalArrangement = Arrangement.Center,
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = modifier
            .fillMaxWidth()
            .inkBorder(pickShape, ink, 1.dp)
            .clip(pickShape)
            .background(page)
            .clickable(role = Role.DropdownList, onClick = onClick)
            .defaultMinSize(minHeight = 50.dp)
            .padding(horizontal = 14.dp, vertical = 12.dp),
    ) {
        Text(label, style = SiteText.small, color = muted)
        Text(value)
    }
}

@Composable
private fun DialogBars() {
    val view = LocalView.current
    val light = Site.colours === lightPalette

    SideEffect {
        val window = (view.parent as? DialogWindowProvider)?.window ?: return@SideEffect

        with(WindowCompat.getInsetsController(window, view)) {
            isAppearanceLightStatusBars = light
            isAppearanceLightNavigationBars = light
        }
    }
}

@Composable
private fun PickPage(title: String, choices: List<Choice<String>>, hint: String = "", onClose: () -> Unit, row: @Composable (Choice<String>) -> Unit) {
    val search = rememberTextFieldState()
    val shown = choices.filter { it.label.contains(search.text.trim(), ignoreCase = true) }

    Dialog(onClose, DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false)) {
        DialogBars()
        Column(
            verticalArrangement = Arrangement.spacedBy(10.dp),
            modifier = Modifier.fillMaxSize().background(Site.colours.paper).safeDrawingPadding().imePadding().padding(horizontal = 16.dp, vertical = 10.dp),
        ) {
            FlowRow(
                horizontalArrangement = Arrangement.SpaceBetween,
                itemVerticalAlignment = Alignment.CenterVertically,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text(title, style = SiteText.title, modifier = Modifier.semantics { heading() })
                SiteButton(stringResource(R.string.done), onClose)
            }
            if (hint.isNotEmpty()) {
                Text(hint, style = SiteText.small, color = Site.colours.muted)
            }
            if (choices.size > ENOUGH_TO_SEARCH) {
                SiteField(stringResource(R.string.ui_find_in_list), search)
            }
            LazyColumn(Modifier.fillMaxSize()) {
                items(shown, key = { it.value }) { row(it) }
                if (shown.isEmpty()) {
                    item { Text(stringResource(R.string.ui_nothing_by_that_name)) }
                }
            }
        }
    }
}

@Composable
fun FullPage(title: String, onClose: () -> Unit, done: String = stringResource(R.string.done), scrolls: Boolean = false, content: @Composable ColumnScope.() -> Unit) {
    val page = Modifier.fillMaxSize().background(Site.colours.paper).safeDrawingPadding().imePadding().padding(horizontal = 16.dp, vertical = 10.dp)

    Dialog(onClose, DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false)) {
        DialogBars()
        Column(
            verticalArrangement = Arrangement.spacedBy(10.dp),
            modifier = if (scrolls) page.verticalScroll(rememberScrollState()) else page,
        ) {
            FlowRow(
                horizontalArrangement = Arrangement.SpaceBetween,
                itemVerticalAlignment = Alignment.CenterVertically,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text(title, style = SiteText.title, modifier = Modifier.semantics { heading() })
                SiteButton(done, onClose)
            }
            content()
        }
    }
}

@Composable
fun PickLine(label: String, hint: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Column(
        modifier = modifier
            .fillMaxWidth()
            .dashedLine(Site.colours.rule)
            .clickable(role = Role.Button, onClick = onClick)
            .defaultMinSize(minHeight = 48.dp)
            .padding(vertical = 10.dp),
    ) {
        Text(label)
        if (hint.isNotEmpty()) {
            Text(hint, style = SiteText.small, color = Site.colours.muted)
        }
    }
}
