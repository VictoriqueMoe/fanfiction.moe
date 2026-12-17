package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.dp

private val buttonShape = RoundedCornerShape(12.dp)

@Composable
fun SiteButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    primary: Boolean = true,
    enabled: Boolean = true,
) {
    val colours = Site.colours
    val raised = if (primary && enabled) modifier.hardShadow(buttonShape, colours.hardShadow) else modifier

    Box(
        contentAlignment = Alignment.Center,
        modifier = raised
            .alpha(if (enabled) 1f else 0.55f)
            .inkBorder(buttonShape, colours.ink)
            .clip(buttonShape)
            .background(if (primary) colours.radish else colours.paper)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .defaultMinSize(minHeight = 48.dp)
            .padding(horizontal = 16.dp, vertical = 10.dp),
    ) {
        Text(text, color = colours.ink, textAlign = TextAlign.Center, style = SiteText.body)
    }
}

@Composable
fun TextButton(text: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Box(
        contentAlignment = Alignment.Center,
        modifier = modifier
            .clip(buttonShape)
            .clickable(role = Role.Button, onClick = onClick)
            .defaultMinSize(minHeight = 48.dp)
            .padding(horizontal = 4.dp, vertical = 10.dp),
    ) {
        Text(text, color = Site.colours.accent, textDecoration = TextDecoration.Underline, style = SiteText.body)
    }
}
