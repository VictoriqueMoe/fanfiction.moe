package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectTransformGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import coil3.compose.AsyncImage
import moe.fanfiction.app.R

@Composable
fun PictureViewer(address: String, description: String, onClose: () -> Unit) {
    var zoom by remember(address) { mutableFloatStateOf(1f) }
    var moved by remember(address) { mutableStateOf(Offset.Zero) }
    var failed by remember(address) { mutableStateOf(false) }
    (val page, val danger) = Site.colours

    Dialog(onClose, DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false)) {
        Box(Modifier.fillMaxSize().background(page).safeDrawingPadding()) {
            if (failed) {
                Text(stringResource(R.string.ui_picture_not_loaded), color = danger, modifier = Modifier.align(Alignment.Center).padding(24.dp))
            } else {
                AsyncImage(
                    model = pictureAddress(address),
                    contentDescription = description,
                    contentScale = ContentScale.Fit,
                    onError = { failed = true },
                    modifier = Modifier
                        .fillMaxSize()
                        .pointerInput(address) {
                            detectTransformGestures { _, pan, change, _ ->
                                zoom = maxOf(1f, zoom * change)
                                moved = if (zoom == 1f) Offset.Zero else moved + pan
                            }
                        }
                        .graphicsLayer {
                            scaleX = zoom
                            scaleY = zoom
                            translationX = moved.x
                            translationY = moved.y
                        },
                )
            }
            SiteButton(stringResource(R.string.close), onClose, Modifier.align(Alignment.TopEnd).padding(12.dp), primary = false)
        }
    }
}
