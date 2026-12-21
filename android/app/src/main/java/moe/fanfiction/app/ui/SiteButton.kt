package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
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
    small: Boolean = false,
    fill: Color? = null,
    sign: (@Composable () -> Unit)? = null,
) {
    (val paper, val ink, val hardShadow, val radish) = Site.colours
    val raised = if (primary && enabled) modifier.hardShadow(buttonShape, hardShadow) else modifier

    Row(
        horizontalArrangement = Arrangement.spacedBy(6.dp, Alignment.CenterHorizontally),
        verticalAlignment = Alignment.CenterVertically,
        modifier = raised
            .alpha(if (enabled) 1f else 0.55f)
            .inkBorder(buttonShape, ink)
            .clip(buttonShape)
            .background(fill ?: if (primary) radish else paper)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .defaultMinSize(minHeight = if (small) 36.dp else 48.dp)
            .padding(horizontal = if (small) 12.dp else 16.dp, vertical = if (small) 4.dp else 10.dp),
    ) {
        sign?.invoke()
        Text(text, color = ink, textAlign = TextAlign.Center, style = if (small) SiteText.small else SiteText.body)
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
