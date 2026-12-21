package moe.fanfiction.app.write

import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.fitting
import moe.fanfiction.app.editor.sizeWords
import moe.fanfiction.app.ui.Polaroid
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf

data class CoverPick(val cover: CoverChoice = CoverChoice.Keep, val problem: Words? = null)

fun coverPick(before: CoverPick, picked: Picture, largest: Long): CoverPick {
    (val pictures, val refusals) = fitting(emptyList(), listOf(picked), most = 1, largest = largest.takeIf { it > 0 } ?: Long.MAX_VALUE)

    return CoverPick(pictures.firstOrNull()?.let(CoverChoice::Replace) ?: before.cover, refusals.firstOrNull())
}

fun showsCover(cover: CoverChoice, current: String): Boolean = cover is CoverChoice.Replace || (cover == CoverChoice.Keep && current.isNotEmpty())

@Composable
fun CoverPicker(
    current: String,
    caption: String,
    pick: CoverPick,
    largest: Long,
    onSave: String,
    onPick: (Uri) -> Unit,
    onRemove: () -> Unit,
    onKeep: () -> Unit,
) {
    (val cover, val problem) = pick
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { picked -> picked?.let(onPick) }
    val images = PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)
    val shows = showsCover(cover, current)

    Hint(if (largest > 0) stringResource(R.string.write_cover_hint_up_to, textOf(sizeWords(largest))) else stringResource(R.string.write_cover_hint))
    when (cover) {
        is CoverChoice.Replace -> Text(stringResource(R.string.write_cover_becomes, cover.picture.name, onSave))
        CoverChoice.Remove -> Text(stringResource(R.string.write_cover_taken_off, onSave))
        CoverChoice.Keep -> if (current.isEmpty()) {
            Text(stringResource(R.string.write_no_cover_yet))
        } else {
            Polaroid(current, 140.dp, caption = caption)
        }
    }
    if (problem != null) {
        Text(textOf(problem), color = Site.colours.danger)
    }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(stringResource(if (shows) R.string.write_change_the_cover else R.string.write_add_a_cover), { picker.launch(images) }, primary = false)
        if (cover == CoverChoice.Keep && current.isNotEmpty()) {
            SiteButton(stringResource(R.string.write_remove_the_cover), onRemove, primary = false)
        }
        if (cover != CoverChoice.Keep) {
            SiteButton(stringResource(if (current.isEmpty()) R.string.write_no_cover_after_all else R.string.write_keep_old_cover), onKeep, primary = false)
        }
    }
}

@Composable
fun CoverSection(state: StoryFormState, model: StoryFormViewModel) {
    (val story, val form, val cover, val coverProblem, val largestPicture, val restored) = state
    val current = story?.coverImageUrl.orEmpty()

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.write_cover))
        CoverPicker(
            current = current,
            caption = form.coverCaption,
            pick = CoverPick(cover, coverProblem),
            largest = largestPicture,
            onSave = stringResource(R.string.write_when_story_saved),
            onPick = model::chooseCover,
            onRemove = model::removeCover,
            onKeep = model::keepCover,
        )
        if (showsCover(cover, current)) {
            FormField(stringResource(R.string.write_caption), form.coverCaption, { caption -> model.change { copy(coverCaption = caption) } }, restored = restored)
            Hint(stringResource(R.string.write_cover_caption_hint))
        }
    }
}
