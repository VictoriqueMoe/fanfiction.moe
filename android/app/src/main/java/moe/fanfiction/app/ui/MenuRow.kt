package moe.fanfiction.app.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

const val OPENS_SITE = "opens the site"

@Composable
fun MenuRow(text: String, detail: String = "", onClick: () -> Unit) {
    (val muted, val rule) = Site.colours

    FlowRow(
        horizontalArrangement = Arrangement.SpaceBetween,
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .dashedLine(rule)
            .clickable(onClick = onClick)
            .heightIn(min = 52.dp)
            .padding(vertical = 12.dp),
    ) {
        Text(text)
        Text(detail, style = SiteText.hand, color = muted)
    }
}
