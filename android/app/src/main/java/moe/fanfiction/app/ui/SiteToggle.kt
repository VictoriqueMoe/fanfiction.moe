package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp

private val toggleShape = RoundedCornerShape(12.dp)

@Composable
fun SiteToggle(text: String, on: Boolean, onToggle: () -> Unit, modifier: Modifier = Modifier, enabled: Boolean = true) {
    (val paper, val ink, val butter) = Site.colours

    Box(
        contentAlignment = Alignment.Center,
        modifier = modifier
            .alpha(if (enabled) 1f else 0.55f)
            .inkBorder(toggleShape, ink)
            .clip(toggleShape)
            .background(if (on) butter else paper)
            .toggleable(value = on, enabled = enabled, role = Role.Button, onValueChange = { onToggle() })
            .defaultMinSize(minHeight = 48.dp)
            .padding(horizontal = 14.dp, vertical = 10.dp),
    ) {
        Text(text, textAlign = TextAlign.Center)
    }
}
