package moe.fanfiction.app.account

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Panel
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Slant

@Composable
fun AccountPage(title: String, lede: String, problem: String?, onBack: () -> Unit, content: @Composable ColumnScope.() -> Unit) {
    (val page, val radish, val taro) = Site.colours

    Box(Modifier.fillMaxSize().background(page)) {
        Column(
            verticalArrangement = Arrangement.spacedBy(18.dp),
            modifier = Modifier
                .safeDrawingPadding()
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
        ) {
            SiteButton(stringResource(R.string.back), onBack, primary = false)
            Panel(taro,Modifier.fillMaxWidth(), Slant(bottomRight = 26.dp), dotted = true) {
                Text(
                    text = title,
                    style = SiteText.title,
                    modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 26.dp, bottom = 40.dp).semantics { heading() },
                )
            }
            if (lede.isNotEmpty()) {
                Text(lede)
            }
            if (problem != null) {
                Panel(radish,Modifier.fillMaxWidth()) {
                    Text(problem, Modifier.padding(14.dp).semantics { liveRegion = LiveRegionMode.Polite })
                }
            }
            content()
        }
    }
}
