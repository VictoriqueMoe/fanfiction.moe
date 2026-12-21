package moe.fanfiction.app.world

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.plainText
import moe.fanfiction.app.ui.textOf

@Composable
private fun PictureRow(picture: String?, name: String, modifier: Modifier, onClick: () -> Unit, content: @Composable () -> Unit) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        modifier = modifier
            .fillMaxWidth()
            .dashedLine(Site.colours.rule)
            .clickable(onClick = onClick)
            .defaultMinSize(minHeight = 52.dp)
            .padding(top = 12.dp, bottom = 4.dp),
    ) {
        Portrait(picture, name, 56.dp, tilt = -3f)
        Column(Modifier.weight(1f)) {
            content()
        }
    }
}

@Composable
fun SeriesRow(series: SeriesDto, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val about = remember(series.summary) { plainText(series.summary, BuildConfig.BASE_URL) }

    PictureRow(series.coverImageUrl, series.title, modifier, onClick) {
        Text(series.title)
        if (about.isNotEmpty()) {
            Text(about, style = SiteText.small, maxLines = 3, overflow = TextOverflow.Ellipsis)
        }
        Text(textOf(partsLine(series)), style = SiteText.hand, color = Site.colours.muted)
    }
}

@Composable
fun UniverseRow(universe: UniverseRowDto, withOwner: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier) {
    PictureRow(universe.coverImageUrl, universe.name, modifier, onClick) {
        Text(universe.name)
        if (universe.tagline.isNotEmpty()) {
            Text(universe.tagline, style = SiteText.small.copy(fontStyle = FontStyle.Italic))
        }
        Text(textOf(universeLine(universe, withOwner)), style = SiteText.hand, color = Site.colours.muted)
    }
}

@Composable
fun CharacterRow(name: String, picture: String, description: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val about = remember(description) { plainText(description, BuildConfig.BASE_URL) }

    PictureRow(picture, name, modifier, onClick) {
        Text(name)
        if (about.isNotEmpty()) {
            Text(about, style = SiteText.small, maxLines = 3, overflow = TextOverflow.Ellipsis)
        }
    }
}
