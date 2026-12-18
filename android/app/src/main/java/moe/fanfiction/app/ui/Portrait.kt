package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.unit.Dp
import moe.fanfiction.app.BuildConfig

fun pictureAddress(address: String): String = if (address.startsWith("/")) "${BuildConfig.BASE_URL}$address" else address

@Composable
fun Portrait(address: String?, name: String, width: Dp, modifier: Modifier = Modifier, caption: String = "", tilt: Float = -2f) {
    var failed by remember(address) { mutableStateOf(false) }

    if (address.isNullOrEmpty() || failed) {
        LetterCircle(name, width * 0.8f, modifier)
    } else {
        Polaroid(address, width, modifier, caption, tilt, onFailed = { failed = true })
    }
}

@Composable
fun LetterCircle(name: String, size: Dp, modifier: Modifier = Modifier) {
    (val ink, val taro) = Site.colours

    Box(
        contentAlignment = Alignment.Center,
        modifier = modifier.size(size).inkBorder(CircleShape, ink).clip(CircleShape).background(taro).clearAndSetSemantics {},
    ) {
        Text(name.trim().take(1).uppercase(), style = SiteText.title)
    }
}
