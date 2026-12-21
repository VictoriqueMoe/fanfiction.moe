package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.geometry.isSpecified
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.times
import kotlin.math.roundToInt
import coil3.compose.AsyncImage
import moe.fanfiction.app.R

@Composable
fun BlockView(block: Block, style: TextStyle, modifier: Modifier = Modifier) {
    when (block) {
        is Block.Paragraph -> Text(
            text = block.text,
            style = style.copy(textAlign = block.align ?: TextAlign.Unspecified),
            modifier = modifier.fillMaxWidth(),
        )
        is Block.Heading -> Text(
            text = block.text,
            style = SiteText.heading.copy(textAlign = block.align ?: TextAlign.Unspecified),
            modifier = modifier.fillMaxWidth().padding(top = 8.dp).semantics { heading() },
        )
        is Block.Quote -> QuoteView(block.blocks, style, modifier)
        is Block.BulletList -> ListView(block.items, style, modifier) { "•" }
        is Block.NumberedList -> ListView(block.items, style, modifier) { "${block.start + it}." }
        is Block.Code -> Text(
            text = block.text,
            style = style.copy(fontFamily = FontFamily.Monospace, fontSize = 0.85 * style.fontSize),
            softWrap = false,
            modifier = modifier
                .fillMaxWidth()
                .background(Site.colours.sunken)
                .horizontalScroll(rememberScrollState())
                .padding(12.dp),
        )
        is Block.Picture -> PictureView(block, modifier)
        Block.Rule -> ReadingWave(0f, modifier.padding(horizontal = 48.dp, vertical = 8.dp))
    }
}

@Composable
private fun QuoteView(blocks: List<Block>, style: TextStyle, modifier: Modifier) {
    val colour = Site.colours.rule

    Column(
        verticalArrangement = Arrangement.spacedBy(10.dp),
        modifier = modifier
            .fillMaxWidth()
            .drawBehind {
                val width = 3.dp.toPx()
                val x = if (layoutDirection == LayoutDirection.Ltr) 0f else size.width - width
                drawRect(colour, Offset(x, 0f), Size(width, size.height))
            }
            .padding(start = 16.dp),
    ) {
        for (block in blocks) {
            BlockView(block, style)
        }
    }
}

@Composable
private fun ListView(items: List<List<Block>>, style: TextStyle, modifier: Modifier, marker: (Int) -> String) {
    Column(modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        for ([index, blocks] in items.withIndex()) {
            Row {
                Text(marker(index), style = style, modifier = Modifier.widthIn(min = 26.dp).padding(end = 6.dp))
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    for (block in blocks) {
                        BlockView(block, style)
                    }
                }
            }
        }
    }
}

@Composable
private fun PictureView(picture: Block.Picture, modifier: Modifier) {
    (val url, val description, val width, val height, val widest, val tallest) = picture
    var natural by remember(url) { mutableStateOf<Size?>(null) }
    var failed by remember(url) { mutableStateOf(false) }
    val known = width != null && height != null && width > 0 && height > 0
    val across = listOfNotNull(width ?: natural?.width?.roundToInt(), widest).minOrNull()
    val shape = if (known) width.toFloat() / height else natural?.let { it.width / it.height }
    val sized = (if (across == null) Modifier else Modifier.widthIn(max = across.dp))
        .then(if (tallest == null) Modifier else Modifier.heightIn(max = tallest.dp))
        .fillMaxWidth()
        .then(if (shape == null) Modifier else Modifier.aspectRatio(shape))

    if (failed) {
        TextButton(stringResource(R.string.ui_picture_not_loaded_try_again), { failed = false }, modifier)
        return
    }

    Column(modifier.fillMaxWidth(), horizontalAlignment = if (widest == null) Alignment.CenterHorizontally else Alignment.Start) {
        AsyncImage(
            model = url,
            contentDescription = description.ifEmpty { stringResource(R.string.ui_picture_in_chapter) },
            contentScale = ContentScale.Fit,
            onSuccess = { loaded -> natural = loaded.painter.intrinsicSize.takeIf { it.isSpecified && it.width > 0 && it.height > 0 } },
            onError = { failed = true },
            modifier = sized,
        )
        Spacer(Modifier.height(4.dp))
    }
}
