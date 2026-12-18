package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.relocation.BringIntoViewRequester
import androidx.compose.foundation.relocation.bringIntoViewRequester
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp

private val tabShape = RoundedCornerShape(topStart = 12.dp, topEnd = 12.dp)

@Composable
fun <T> FolderTabs(tabs: List<Choice<T>>, chosen: T, onChoose: (T) -> Unit, modifier: Modifier = Modifier) {
    val ink = Site.colours.ink

    Row(
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        modifier = modifier
            .fillMaxWidth()
            .drawBehind {
                val line = 2.dp.toPx()
                drawLine(ink, Offset(0f, size.height - line / 2), Offset(size.width, size.height - line / 2), line)
            }
            .horizontalScroll(rememberScrollState())
            .selectableGroup()
            .padding(start = 14.dp, end = 14.dp, top = 4.dp),
    ) {
        for ((val value, val label) in tabs) {
            FolderTab(label, value == chosen) { onChoose(value) }
        }
    }
}

@Composable
private fun FolderTab(text: String, chosen: Boolean, onClick: () -> Unit) {
    (val ink, val sunken, val radish) = Site.colours
    val place = remember { BringIntoViewRequester() }

    LaunchedEffect(chosen) {
        if (chosen) {
            place.bringIntoView()
        }
    }

    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier
            .bringIntoViewRequester(place)
            .inkBorder(tabShape, ink)
            .clip(tabShape)
            .background(if (chosen) radish else sunken)
            .selectable(selected = chosen, role = Role.Tab, onClick = onClick)
            .defaultMinSize(minHeight = 48.dp)
            .padding(horizontal = 14.dp, vertical = 10.dp),
    ) {
        Text(text, style = SiteText.small)
    }
}
