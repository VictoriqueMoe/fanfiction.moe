package moe.fanfiction.app.letters

import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.PickedPicture
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.editor.rememberEditor
import moe.fanfiction.app.editor.withWord
import moe.fanfiction.app.gif.GifSheet
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.plainText
import moe.fanfiction.app.ui.textOf

private val quoteShape = RoundedCornerShape(8.dp)

@Composable
fun LetterWritePage(name: String, first: Boolean, writing: LetterWriting, mostPictures: Int, model: ConversationViewModel, onLeave: () -> Unit) {
    (val replyTo, val editing, val pictures, val refusals, val busy, val problem) = writing
    (val paper, val muted, val butter, val danger) = Site.colours
    val editor = rememberEditor(editing?.body.orEmpty())
    var leaving by rememberSaveable { mutableStateOf(false) }
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.PickMultipleVisualMedia()) { picked -> model.attach(picked.map { "$it" }) }
    val empty = editor.draft.text.isBlank()
    val title = when {
        editing != null -> stringResource(R.string.letters_edit_the_letter)
        first -> stringResource(R.string.letters_a_letter_to, name)
        else -> stringResource(R.string.letters_write_to, name)
    }

    fun leave() {
        if (busy) {
            return
        }

        if (editor.isChanged || pictures.isNotEmpty()) {
            leaving = true
        } else {
            onLeave()
        }
    }

    BackHandler(onBack = ::leave)
    GifSheet(model.gifPicking) { address -> editor.change { withWord(address) } }
    if (leaving) {
        ConfirmDialog(
            text = stringResource(R.string.letters_leave_question),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.letters_keep_writing),
            onYes = {
                leaving = false
                onLeave()
            },
            onNo = { leaving = false },
        )
    }

    Column(Modifier.fillMaxSize().imePadding()) {
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState())) {
            PageHead(title, Site.colours.mint, ::leave, crumb = stringResource(R.string.letters_letters), back = stringResource(R.string.cancel))
            Column(
                verticalArrangement = Arrangement.spacedBy(12.dp),
                modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 16.dp),
            ) {
                if (first) {
                    Text(stringResource(R.string.letters_first_letter))
                }
                if (replyTo != null) {
                    Text(
                        text = stringResource(
                            R.string.letters_replying_to,
                            replyTo.sender.displayName.ifEmpty { replyTo.sender.username },
                            remember(replyTo.body) { plainText(replyTo.body, BuildConfig.BASE_URL) },
                        ),
                        style = SiteText.small,
                        maxLines = 3,
                        modifier = Modifier.fillMaxWidth().background(butter, quoteShape).padding(horizontal = 12.dp, vertical = 8.dp),
                    )
                }
                TextEditor(
                    label = stringResource(R.string.letters_your_letter),
                    editor = editor,
                    tools = {
                        if (editing == null && !busy) {
                            TextButton(stringResource(R.string.letters_add_gif), model.gifPicking::open)
                            if (pictures.size < mostPictures) {
                                TextButton(stringResource(R.string.letters_add_pictures),{ picker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) })
                            }
                        }
                        if (editing == null && mostPictures > 0) {
                            Text(stringResource(R.string.letters_pictures_of, pictures.size, mostPictures), style = SiteText.hand, color = muted)
                        }
                    },
                )
                if (editing == null) {
                    for (refusal in refusals) {
                        Text(textOf(refusal), color = danger)
                    }
                    for (picture in pictures) {
                        PickedPicture(picture, busy) { model.detach(picture) }
                    }
                } else if (editing.media.isNotEmpty()) {
                    Text(stringResource(R.string.letters_pictures_stay), style = SiteText.small, color = muted)
                }
            }
        }
        Column(
            verticalArrangement = Arrangement.spacedBy(8.dp),
            modifier = Modifier.fillMaxWidth().background(paper).navigationBarsPadding().padding(start = 16.dp, end = 19.dp, top = 12.dp, bottom = 12.dp),
        ) {
            if (problem != null) {
                Text(textOf(problem), color = danger, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            SiteButton(
                text = stringResource(
                    when {
                        busy && editing != null -> R.string.saving
                        busy -> R.string.sending
                        editing != null -> R.string.save
                        else -> R.string.letters_send
                    },
                ),
                onClick = { model.send(editor.html, empty) },
                modifier = Modifier.fillMaxWidth(),
                enabled = !busy && (!empty || (editing == null && pictures.isNotEmpty())),
            )
        }
    }
}
