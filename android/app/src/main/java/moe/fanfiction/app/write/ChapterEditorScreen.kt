package moe.fanfiction.app.write

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.editor.StoryEditor
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.story.ChapterPreview
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

@Composable
fun ChapterEditorScreen(
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onStory: (String) -> Unit,
    onChapter: (String, Int) -> Unit,
    model: ChapterEditorViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    val settings by model.look.collectAsStateWithLifecycle(SettingsDto())
    (val loaded, val problem, val denied, val story, val chapter, val changed, val offered, val notKept, val done) = state
    val writing = model.writing
    val page = rememberScrollState()
    var previewing by rememberSaveable { mutableStateOf(false) }
    var leaving by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(done, denied) {
        when {
            denied || done == ChapterDone.Deleted -> onStory(model.storyId)
            done is ChapterDone.Opened -> onChapter(model.storyId, done.number)
        }
    }
    BackHandler(enabled = changed) { leaving = true }

    Column(Modifier.fillMaxSize().imePadding()) {
        Box(Modifier.weight(1f)) {
            Column(Modifier.fillMaxSize().verticalScroll(page)) {
                PageHead(
                    title = story?.let { textOf(chapterHeading(it, chapter)) } ?: stringResource(R.string.write_chapter),
                    fill = Site.colours.butter,
                    onBack = {
                        if (changed) {
                            leaving = true
                        } else {
                            onBack()
                        }
                    },
                    crumb = story?.title.orEmpty(),
                    back = stringResource(R.string.cancel),
                )
                Column(verticalArrangement = Arrangement.spacedBy(20.dp), modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 24.dp)) {
                    when {
                        problem != null -> ProblemView(problem, model::load, onLogIn)
                        !loaded || writing == null -> Text(stringResource(R.string.loading), color = Site.colours.muted)
                        else -> {
                            Notices(state, model)
                            SiteField(stringResource(R.string.write_chapter_title), writing.title)
                            NotesEditor(stringResource(R.string.write_chapter_notes), stringResource(R.string.write_shown_above_chapter), writing)
                            StoryEditor(stringResource(R.string.write_chapter_text_required), writing.text, model::modeChosen) { previewing = true }
                            NotesEditor(stringResource(R.string.write_end_notes), stringResource(R.string.write_shown_below_chapter), writing, end = true)
                        }
                    }
                }
            }
            StatusBarCover(page, Site.colours.page)
        }
        if (loaded && problem == null) {
            SaveBar(state, model)
        }
    }

    if (previewing && writing != null && story != null) {
        ChapterPreview(
            number = chapter?.chapterNumber ?: (story.chapterCount + 1),
            title = writing.title.text.toString(),
            body = writing.text.html,
            notesBefore = writing.before.html,
            notesAfter = writing.after.html,
            settings = settings,
            onClose = { previewing = false },
        )
    }
    if (leaving) {
        ConfirmDialog(
            text = textOf(leaveWords(words(R.string.write_what_chapter), offered, notKept)),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.write_keep_writing),
            onYes = {
                leaving = false
                onBack()
            },
            onNo = { leaving = false },
        )
    }
}

@Composable
private fun Notices(state: ChapterEditorState, model: ChapterEditorViewModel) {
    (val kept, val offered, val notKept, val removed) = state

    KeptNotice(kept?.let { textOf(it) }, offered, model::carryOn, model::discard)
    if (removed != null) {
        Text(textOf(removed))
    }
    if (notKept) {
        Text(stringResource(R.string.write_chapter_not_kept), color = Site.colours.danger)
    }
}

@Composable
private fun NotesEditor(label: String, hint: String, writing: ChapterWriting, end: Boolean = false) {
    val editor = if (end) writing.after else writing.before
    val length = textLength(editor.draft.text)

    TextEditor(label, editor, hint = hint, below = {
        Text(
            text = stringResource(R.string.write_characters_of, counted(length), counted(NOTES_LENGTH)),
            color = if (length > NOTES_LENGTH) Site.colours.danger else Site.colours.muted,
        )
    })
}

@Composable
private fun SaveBar(state: ChapterEditorState, model: ChapterEditorViewModel) {
    (val story, val chapter, val bytes, val showAsUpdate, val busy, val saveProblem) = state
    var deleting by rememberSaveable { mutableStateOf(false) }

    Column(
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier
            .fillMaxWidth()
            .background(Site.colours.paper)
            .dashedLine(Site.colours.rule)
            .navigationBarsPadding()
            .padding(horizontal = 16.dp, vertical = 10.dp),
    ) {
        Text(textOf(sizeLine(bytes)), color = Site.colours.muted)
        if (bytes > CHAPTER_BYTES) {
            Text(stringResource(R.string.write_this_chapter_too_large), color = Site.colours.danger)
        }
        if (saveProblem != null) {
            Text(textOf(saveProblem), color = Site.colours.danger)
        }
        if (story != null && offersUpdate(story, chapter)) {
            SiteCheckbox(stringResource(R.string.write_show_as_update), showAsUpdate, model::showAsUpdate)
            Hint(stringResource(R.string.write_show_as_update_hint))
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(
                text = stringResource(
                    when {
                        busy -> R.string.saving
                        chapter == null -> R.string.write_post_chapter
                        else -> R.string.write_save_chapter
                    },
                ),
                onClick = model::save,
                enabled = canSave(state),
            )
            if (chapter != null) {
                SiteButton(stringResource(R.string.write_delete_chapter), { deleting = true }, primary = false, enabled = !busy)
            }
        }
    }

    if (deleting && chapter != null) {
        ConfirmDialog(
            text = stringResource(R.string.write_delete_chapter_question, chapter.chapterNumber),
            yes = stringResource(R.string.write_delete_chapter),
            no = stringResource(R.string.keep_it),
            onYes = {
                deleting = false
                model.delete()
            },
            onNo = { deleting = false },
        )
    }
}
