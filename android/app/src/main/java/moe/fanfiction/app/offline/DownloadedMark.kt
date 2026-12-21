package moe.fanfiction.app.offline

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.inkBorder

private val markShape = RoundedCornerShape(8.dp)

val LocalDownloaded = compositionLocalOf<Set<String>> { emptySet() }

@Composable
fun DownloadedSign(modifier: Modifier = Modifier) {
    val ink = Site.colours.ink
    val side = with(LocalDensity.current) { 15.sp.toDp() }

    Canvas(modifier.size(side)) {
        val stroke = size.width / 7
        val middle = size.width / 2
        val tip = size.height * 0.6f
        val wing = size.width * 0.28f
        val tray = size.height - stroke / 2

        drawLine(ink, Offset(middle, stroke / 2), Offset(middle, tip), stroke, StrokeCap.Round)
        drawLine(ink, Offset(middle - wing, tip - wing), Offset(middle, tip), stroke, StrokeCap.Round)
        drawLine(ink, Offset(middle + wing, tip - wing), Offset(middle, tip), stroke, StrokeCap.Round)
        drawLine(ink, Offset(stroke / 2, tray), Offset(size.width - stroke / 2, tray), stroke, StrokeCap.Round)
    }
}

@Composable
fun DownloadedMark(modifier: Modifier = Modifier) {
    (val ink, val mint) = Site.colours
    val description = stringResource(R.string.offline_downloaded_description)

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(5.dp),
        modifier = modifier
            .inkBorder(markShape, ink, 1.5.dp)
            .clip(markShape)
            .background(mint)
            .padding(horizontal = 8.dp, vertical = 1.dp)
            .clearAndSetSemantics { contentDescription = description },
    ) {
        DownloadedSign()
        Text(stringResource(R.string.offline_downloaded), style = SiteText.small, color = ink)
    }
}
