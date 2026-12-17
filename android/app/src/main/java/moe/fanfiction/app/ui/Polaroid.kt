package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import moe.fanfiction.app.BuildConfig

@Composable
fun Polaroid(address: String, width: Dp, modifier: Modifier = Modifier, caption: String = "", tilt: Float = 4f, onFailed: () -> Unit = {}) {
    (val softShadow, val polaroid, val onPolaroid) = Site.colours

    Column(
        modifier = modifier
            .rotate(tilt)
            .drawBehind { drawRect(softShadow, Offset(0f, 2.dp.toPx())) }
            .background(polaroid)
            .width(width)
            .padding(start = 5.dp, end = 5.dp, top = 5.dp),
    ) {
        AsyncImage(
            model = "${BuildConfig.BASE_URL}$address",
            contentDescription = null,
            contentScale = ContentScale.Crop,
            onError = { onFailed() },
            modifier = Modifier.fillMaxWidth().aspectRatio(0.75f),
        )
        if (caption.isEmpty()) {
            Spacer(Modifier.height(12.dp))
        } else {
            Text(
                text = caption,
                style = SiteText.hand,
                color = onPolaroid,
                textAlign = TextAlign.Center,
                modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
            )
        }
    }
}
