package moe.fanfiction.app.update

import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.StateScreen
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton

@Composable
fun UpdateRequired(downloadUrl: String) {
    val browser = LocalUriHandler.current

    StateScreen("Update the app", "This version no longer works with the site. Download the new one and install it over this one. You stay logged in.") {
        if (downloadUrl.isNotEmpty()) {
            SiteButton("Download", { browser.openUri(downloadUrl) })
        }
    }
}

@Composable
fun UpdateNote(downloadUrl: String, modifier: Modifier = Modifier) {
    val browser = LocalUriHandler.current

    TapedNote(modifier) {
        Text("A new version of the app is out.")
        TextButton("Download", { browser.openUri(downloadUrl) })
    }
}
