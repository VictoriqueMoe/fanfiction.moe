package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp

private val choiceShape = RoundedCornerShape(12.dp)

data class Choice<T>(val value: T, val label: String)

@Composable
fun <T> SiteChoices(choices: List<Choice<T>>, chosen: T, onChoose: (T) -> Unit, modifier: Modifier = Modifier) {
    FlowRow(
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = modifier.selectableGroup(),
    ) {
        for ((val value, val label) in choices) {
            ChoiceButton(label, value == chosen) { onChoose(value) }
        }
    }
}

@Composable
private fun ChoiceButton(text: String, chosen: Boolean, onClick: () -> Unit) {
    (val paper, val ink, val butter) = Site.colours

    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier
            .inkBorder(choiceShape, ink)
            .clip(choiceShape)
            .background(if (chosen) butter else paper)
            .selectable(selected = chosen, role = Role.RadioButton, onClick = onClick)
            .defaultMinSize(minHeight = 48.dp)
            .padding(horizontal = 16.dp, vertical = 10.dp),
    ) {
        Text(text, style = SiteText.small)
    }
}
