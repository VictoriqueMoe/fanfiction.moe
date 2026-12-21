package moe.fanfiction.app.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R

@Composable
fun PageHead(
    title: String,
    fill: Color,
    onBack: (() -> Unit)?,
    modifier: Modifier = Modifier,
    crumb: String = "",
    back: String = stringResource(R.string.back),
    actions: @Composable () -> Unit = {},
) {
    Panel(Site.colours.heading(fill), modifier.fillMaxWidth(), Slant(bottomRight = 20.dp), dotted = true, dotsFrom = 0.42f) {
        Column(
            verticalArrangement = Arrangement.spacedBy(8.dp),
            modifier = Modifier.statusBarsPadding().padding(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 32.dp),
        ) {
            FlowRow(
                horizontalArrangement = Arrangement.SpaceBetween,
                itemVerticalAlignment = Alignment.CenterVertically,
                modifier = Modifier.fillMaxWidth(),
            ) {
                if (onBack == null) {
                    Text(stringResource(R.string.app_name), style = SiteText.hand)
                } else {
                    SiteButton(back, onBack, primary = false)
                }
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    actions()
                }
            }
            Column {
                if (crumb.isNotEmpty()) {
                    Text(crumb, style = SiteText.hand)
                }
                Text(title, style = SiteText.title, modifier = Modifier.semantics { heading() })
            }
        }
    }
}

@Composable
fun BackPage(onBack: () -> Unit, content: @Composable () -> Unit) {
    Column(Modifier.statusBarsPadding().padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        SiteButton(stringResource(R.string.back), onBack, primary = false)
        content()
    }
}
