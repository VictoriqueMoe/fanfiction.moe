package moe.fanfiction.app.update

import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.res.stringResource
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.StateScreen
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton

@Composable
fun UpdateRequired(downloadUrl: String) {
    val browser = LocalUriHandler.current

    StateScreen(stringResource(R.string.update_title), stringResource(R.string.update_required)) {
        if (downloadUrl.isNotEmpty()) {
            SiteButton(stringResource(R.string.update_download), { browser.openUri(downloadUrl) })
        }
    }
}

@Composable
fun UpdateNote(downloadUrl: String, modifier: Modifier = Modifier) {
    val browser = LocalUriHandler.current

    TapedNote(modifier) {
        Text(stringResource(R.string.update_available))
        TextButton(stringResource(R.string.update_download), { browser.openUri(downloadUrl) })
    }
}
