package moe.fanfiction.app.editor

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.rememberSliderState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.runtime.produceState
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.platform.LocalContext
import coil3.SingletonImageLoader
import coil3.request.ImageRequest
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import java.net.URI
import java.net.URISyntaxException
import kotlin.math.roundToInt
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pictureAddress
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private val web = setOf("http", "https")

fun hostOf(address: String): String? = try {
    URI(address).takeIf { it.scheme?.lowercase() in web }?.host
} catch (_: URISyntaxException) {
    null
}

fun sizedTo(width: Int, natural: Size): Pair<Int, Int> = width to (width * natural.height / natural.width).roundToInt()

fun shownAt(style: LineStyle): Words = if (style.width > 0) words(R.string.editor_width_by_height, style.width, style.height) else words(R.string.editor_its_own_size)

@Composable
fun WaitingPictures(chapter: ChapterText, onUpload: (Waiting) -> Unit) {
    val waiting = chapter.waiting
    val links = LocalUriHandler.current

    if (waiting.isEmpty()) {
        return
    }

    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.editor_pictures_to_upload, waiting.size), style = SiteText.heading)
        Text(stringResource(R.string.editor_pictures_waiting_help), style = SiteText.small)
        for (picture in waiting) {
            val style = picture.style
            val host = hostOf(style.address)

            Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(style.alt.ifEmpty { stringResource(R.string.editor_no_description) })
                if (host != null) {
                    TextButton(stringResource(R.string.editor_see_original, host), { links.openUri(style.address) })
                }
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    SiteButton(stringResource(R.string.editor_upload), { onUpload(picture) }, primary = false, small = true, enabled = !chapter.uploading)
                    SiteButton(stringResource(R.string.editor_leave_it_out), { chapter.leaveOut(picture) }, primary = false, small = true)
                }
            }
        }
    }
}

@Composable
fun Pictures(chapter: ChapterText) {
    val pictures = chapter.draft.pictures().filter { it.second.block == Block.Picture }
    var describing by remember { mutableStateOf<Int?>(null) }
    var sizing by remember { mutableStateOf<Int?>(null) }

    if (pictures.isEmpty()) {
        return
    }

    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.editor_pictures_in_chapter, pictures.size), style = SiteText.heading)
        for ([index, style] in pictures) {
            Row(Modifier.fillMaxWidth().dashedLine(Site.colours.rule), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                AsyncImage(
                    model = pictureAddress(style.address),
                    contentDescription = style.alt.ifEmpty { stringResource(R.string.editor_picture_in_chapter) },
                    contentScale = ContentScale.Fit,
                    modifier = Modifier.size(72.dp),
                )
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text(style.alt.ifEmpty { stringResource(R.string.editor_no_description_yet) })
                    Text(stringResource(R.string.editor_shown_at, textOf(shownAt(style))), style = SiteText.small, color = Site.colours.muted)
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        SiteButton(stringResource(R.string.editor_describe_it), { describing = index }, primary = false, small = true)
                        SiteButton(stringResource(R.string.editor_change_its_size), { sizing = index }, primary = false, small = true)
                        SiteButton(stringResource(R.string.editor_take_it_out), { chapter.write { withoutLine(index) } }, primary = false, small = true)
                    }
                }
            }
        }
    }

    pictures.firstOrNull { it.first == describing }?.let { [index, style] ->
        DescribeDialog(style, { describing = null }) { alt ->
            describing = null
            chapter.write { withPicture(index, style.copy(alt = alt)) }
        }
    }
    pictures.firstOrNull { it.first == sizing }?.let { [index, style] ->
        SizeDialog(style, { sizing = null }) { [width, height] ->
            sizing = null
            chapter.write { withPicture(index, style.copy(width = width, height = height)) }
        }
    }
}

@Composable
private fun DescribeDialog(style: LineStyle, onClose: () -> Unit, onSave: (String) -> Unit) {
    val typed = rememberTextFieldState(style.alt)

    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton(stringResource(R.string.save), { onSave(typed.text.trim().toString()) }) },
        dismissButton = { SiteButton(stringResource(R.string.cancel), onClose, primary = false) },
        title = { Text(stringResource(R.string.editor_describe_the_picture), style = SiteText.heading, color = Site.colours.ink) },
        text = {
            Column {
                SiteField(stringResource(R.string.editor_description), typed)
                Text(stringResource(R.string.editor_description_help), style = SiteText.small, color = Site.colours.muted)
            }
        },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}

@Composable
private fun SizeDialog(style: LineStyle, onClose: () -> Unit, onSave: (Pair<Int, Int>) -> Unit) {
    val context = LocalContext.current
    val address = pictureAddress(style.address)
    val own by produceState<Size?>(null, address) {
        val image = SingletonImageLoader.get(context).execute(ImageRequest.Builder(context).data(address).size(coil3.size.Size.ORIGINAL).build()).image

        value = image?.takeIf { it.width > 0 && it.height > 0 }?.let { Size(it.width.toFloat(), it.height.toFloat()) } ?: Size.Zero
    }

    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton(stringResource(R.string.editor_own_size_button), { onSave(0 to 0) }, primary = false) },
        dismissButton = { SiteButton(stringResource(R.string.cancel), onClose, primary = false) },
        title = { Text(stringResource(R.string.editor_picture_size), style = SiteText.heading, color = Site.colours.ink) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                AsyncImage(
                    model = address,
                    contentDescription = style.alt.ifEmpty { stringResource(R.string.editor_picture_in_chapter) },
                    contentScale = ContentScale.Fit,
                    modifier = Modifier.size(120.dp),
                )
                own.let { natural ->
                    when (natural) {
                        null -> Text(stringResource(R.string.editor_loading_picture), color = Site.colours.muted)
                        Size.Zero -> Text(stringResource(R.string.editor_picture_not_loaded), color = Site.colours.danger)
                        else -> WidthSlider(style, natural, onSave)
                    }
                }
            }
        },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}

@Composable
private fun WidthSlider(style: LineStyle, natural: Size, onSave: (Pair<Int, Int>) -> Unit) {
    val start = if (style.width > 0) style.width.toFloat() else natural.width
    val width = rememberSliderState(value = start.coerceIn(1f, natural.width), trackRange = 1f..natural.width)
    val [wide, tall] = sizedTo(width.value.roundToInt(), natural)
    val described = stringResource(R.string.editor_picture_width)

    Text(stringResource(R.string.editor_width_by_height, wide, tall))
    Slider(
        state = width,
        onValueChange = { width.value = it },
        colors = SliderDefaults.colors(thumbColor = Site.colours.accent, activeTrackColor = Site.colours.accent, inactiveTrackColor = Site.colours.rule),
        modifier = Modifier.semantics { contentDescription = described },
    )
    SiteButton(stringResource(R.string.editor_use_this_size), { onSave(wide to tall) })
}
