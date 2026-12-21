package moe.fanfiction.app.comment

import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.relocation.BringIntoViewRequester
import androidx.compose.foundation.relocation.bringIntoViewRequester
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.R
import moe.fanfiction.app.editor.EditorState
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.editor.mention
import moe.fanfiction.app.editor.mentioning
import moe.fanfiction.app.editor.rememberEditor
import moe.fanfiction.app.editor.withWord
import moe.fanfiction.app.gif.GifSheet
import moe.fanfiction.app.net.dto.CommentDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.BackPage
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Polaroid
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.plainText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.typingPause
import moe.fanfiction.app.ui.words

private val boxShape = RoundedCornerShape(12.dp)

private data class Wording(
    @StringRes val title: Int,
    val crumb: Words,
    @StringRes val label: Int,
    @StringRes val send: Int,
    @StringRes val sending: Int,
    @StringRes val failed: Int,
)

private fun wordingOf(writing: Writing, answered: CommentDto?, crumb: Words): Wording = when {
    writing.editing.isNotEmpty() -> Wording(
        title = R.string.comment_edit_comment,
        crumb = crumb,
        label = R.string.comment_your_comment,
        send = R.string.save,
        sending = R.string.saving,
        failed = R.string.comment_not_saved,
    )
    writing.answering.isNotEmpty() -> Wording(
        title = R.string.comment_reply,
        crumb = words(R.string.comment_reply_to, answeredName(answered?.author)),
        label = R.string.comment_your_reply,
        send = R.string.comment_post_reply,
        sending = R.string.comment_posting,
        failed = R.string.comment_reply_not_posted,
    )
    else -> Wording(
        title = R.string.comment_write_a_comment,
        crumb = crumb,
        label = R.string.comment_your_comment,
        send = R.string.comment_post_comment,
        sending = R.string.comment_posting,
        failed = R.string.comment_not_posted,
    )
}

@Composable
fun WritePage(
    showing: CommentsState.Showing,
    writing: Writing,
    shown: List<Shown>,
    loading: Boolean,
    model: CommentsViewModel,
    onLogIn: () -> Unit,
) {
    (val answering, val editing, val pictures, val refusals, val busy, val problem) = writing
    (val pageCrumb = crumb, val mostPictures) = showing
    val answered = shown.firstOrNull { it.reply.comment.id == answering }?.reply?.comment
    val edited = shown.firstOrNull { it.reply.comment.id == editing }?.reply?.comment

    if (editing.isNotEmpty() && edited == null) {
        BackHandler(onBack = model::stopWriting)
        BackPage(model::stopWriting) {
            Text(stringResource(if (loading) R.string.comment_loading_your_comment else R.string.comment_no_longer_here), color = Site.colours.muted)
        }
        return
    }

    val editor = rememberEditor(edited?.body.orEmpty())
    val people by model.people.collectAsStateWithLifecycle()
    var leaving by rememberSaveable { mutableStateOf(false) }
    (val title, val crumb, val label, val send, val sending, val failed) = wordingOf(writing, answered, pageCrumb)
    (val paper, val muted, val butter, val danger) = Site.colours
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.PickMultipleVisualMedia()) { picked ->
        model.attach(picked.map { "$it" })
    }

    fun leave() {
        if (busy) {
            return
        }

        if (editor.isChanged || pictures.isNotEmpty()) {
            leaving = true
        } else {
            model.stopWriting()
        }
    }

    BackHandler(onBack = ::leave)
    LaunchedEffect(editor) {
        snapshotFlow { editor.draft.mentioning() }.distinctUntilChanged().collectLatest { typed ->
            if (typed != null) {
                delay(typingPause)
            }
            model.mentioning(typed)
        }
    }
    GifSheet(model.gifPicking) { address -> editor.change { withWord(address) } }
    if (leaving) {
        ConfirmDialog(
            text = stringResource(R.string.comment_leave_question),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.comment_keep_writing),
            onYes = {
                leaving = false
                model.stopWriting()
            },
            onNo = { leaving = false },
        )
    }

    Column(Modifier.fillMaxSize().imePadding()) {
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState())) {
            PageHead(stringResource(title), Site.colours.ice, ::leave, crumb = textOf(crumb), back = stringResource(R.string.cancel))
            Column(
                verticalArrangement = Arrangement.spacedBy(12.dp),
                modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 16.dp),
            ) {
                if (answered != null) {
                    Text(
                        text = remember(answered.body) { plainText(answered.body, BuildConfig.BASE_URL) },
                        style = SiteText.small,
                        modifier = Modifier.fillMaxWidth().background(butter, boxShape).padding(horizontal = 12.dp, vertical = 8.dp),
                    )
                }
                TextEditor(
                    label = stringResource(label),
                    editor = editor,
                    hint = stringResource(R.string.comment_mention_hint),
                    tools = {
                        if (editing.isEmpty() && !busy) {
                            TextButton(stringResource(R.string.comment_add_gif), model.gifPicking::open)
                            if (pictures.size < mostPictures) {
                                TextButton(stringResource(R.string.comment_add_pictures), { picker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) })
                            }
                        }
                        if (editing.isEmpty() && mostPictures > 0) {
                            Text(stringResource(R.string.comment_pictures_of, pictures.size, mostPictures), style = SiteText.hand, color = muted)
                        }
                    },
                ) {
                    People(people, editor) { model.mentioning(null) }
                }
                if (editing.isEmpty()) {
                    for (refusal in refusals) {
                        Text(textOf(refusal), color = danger)
                    }
                    for (picture in pictures) {
                        PickedPicture(picture, busy) { model.detach(picture) }
                    }
                } else if (edited != null && edited.media.isNotEmpty()) {
                    Text(stringResource(R.string.comment_pictures_stay), style = SiteText.small, color = muted)
                }
            }
        }
        Column(
            verticalArrangement = Arrangement.spacedBy(8.dp),
            modifier = Modifier.fillMaxWidth().background(paper).navigationBarsPadding().padding(start = 16.dp, end = 19.dp, top = 12.dp, bottom = 12.dp),
        ) {
            if (problem != null) {
                Text("${stringResource(failed)} ${textOf(problemOf(problem).text)}", color = danger, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            if (problem is ApiError.SignedOut) {
                SiteButton(stringResource(R.string.log_in), onLogIn, Modifier.fillMaxWidth())
            } else {
                SiteButton(
                    text = stringResource(if (busy) sending else send),
                    onClick = { model.send(editor.html) },
                    modifier = Modifier.fillMaxWidth(),
                    enabled = !busy && editor.draft.text.isNotBlank(),
                )
            }
        }
    }
}

@Composable
private fun People(people: List<SearchResultDto>, editor: EditorState, onPicked: () -> Unit) {
    (val paper, val ink, val muted, val rule) = Site.colours
    val place = remember { BringIntoViewRequester() }
    val typed = editor.draft.mentioning()

    if (people.isEmpty() || typed == null) {
        return
    }

    LaunchedEffect(people) {
        place.bringIntoView()
    }

    Column(Modifier.fillMaxWidth().bringIntoViewRequester(place).inkBorder(boxShape, ink).clip(boxShape).background(paper)) {
        for ((val title, val author) in people) {
            (val username) = author

            FlowRow(
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                itemVerticalAlignment = Alignment.CenterVertically,
                modifier = Modifier
                    .fillMaxWidth()
                    .dashedLine(rule)
                    .clickable(role = Role.Button) {
                        editor.change { mention(typed, username) }
                        onPicked()
                    }
                    .heightIn(min = 48.dp)
                    .padding(horizontal = 14.dp, vertical = 10.dp),
            ) {
                Text(title.ifEmpty { username })
                Text("@$username", style = SiteText.hand, color = muted)
            }
        }
    }
}

@Composable
fun PickedPicture(picture: Picture, busy: Boolean, onRemove: () -> Unit) {
    (val address, val name) = picture

    Row(horizontalArrangement = Arrangement.spacedBy(14.dp), verticalAlignment = Alignment.CenterVertically) {
        Polaroid(address, 70.dp, tilt = -2f)
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(name, style = SiteText.small, maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
            SiteButton(stringResource(R.string.comment_remove_picture), onRemove, primary = false, enabled = !busy)
        }
    }
}
