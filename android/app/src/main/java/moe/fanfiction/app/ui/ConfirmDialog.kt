package moe.fanfiction.app.ui

import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R

@Composable
fun ConfirmDialog(text: String, yes: String, no: String, onYes: () -> Unit, onNo: () -> Unit) {
    AlertDialog(
        onDismissRequest = onNo,
        confirmButton = { SiteButton(yes, onYes) },
        dismissButton = { SiteButton(no, onNo, primary = false) },
        text = { Text(text, color = Site.colours.ink, style = SiteText.body) },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}

@Composable
fun NoticeDialog(text: String, onClose: () -> Unit) {
    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton(stringResource(R.string.close), onClose, primary = false) },
        text = { Text(text, color = Site.colours.ink, style = SiteText.body) },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}
