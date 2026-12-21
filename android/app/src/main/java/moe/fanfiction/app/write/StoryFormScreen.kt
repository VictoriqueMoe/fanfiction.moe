package moe.fanfiction.app.write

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
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.maxLengthReject
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.editor.StoryEditor
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.story.ChapterPreview
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.Unstopped
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

fun coverFailed(problem: Throwable): Words =
    words(R.string.write_story_cover_failed, Unstopped(formProblem(problem, words(R.string.write_picture_not_uploaded))))

fun leavesSeries(state: StoryFormState): List<String> =
    state.story?.takeIf { state.form.anonymous && !it.anonymous }?.series.orEmpty().map { it.title }

@Composable
fun StoryFormScreen(
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onStory: (String) -> Unit,
    model: StoryFormViewModel = hiltViewModel(),
    pickers: StoryPickersViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    (val loaded, val problem, val story, val saved, val denied) = state

    LaunchedEffect(saved) {
        if (saved != null && saved.coverProblem == null) {
            onStory(saved.storyId)
        }
    }
    LaunchedEffect(denied) {
        if (denied) {
            onStory(model.storyId)
        }
    }

    val page = rememberScrollState()

    Column(Modifier.fillMaxSize().imePadding()) {
        Box(Modifier.weight(1f)) {
            Column(Modifier.fillMaxSize().verticalScroll(page)) {
                PageHead(
                    title = stringResource(if (story == null) R.string.write_post_a_story else R.string.write_edit_the_story),
                    fill = Site.colours.butter,
                    onBack = onBack,
                    crumb = story?.title.orEmpty(),
                    back = stringResource(R.string.cancel),
                ) {
                    if (story == null) {
                        SiteButton(stringResource(R.string.write_import_from_file), { onOpen(Destination.Import) }, primary = false, small = true)
                    }
                }
                Column(verticalArrangement = Arrangement.spacedBy(26.dp), modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 24.dp)) {
                    when {
                        problem != null -> ProblemView(problem, model::load, onLogIn)
                        !loaded -> Text(stringResource(if (story == null) R.string.loading else R.string.write_loading_story), color = Site.colours.muted)
                        else -> {
                            Notices(state, model, onStory)
                            WhereItBelongs(Belonging(state.form, state.kinds, state.universes, state.moved, state.restored), model::change, pickers) {
                                onOpen(Destination.StartUniverse)
                            }
                            CharacterSection(state, model, pickers)
                            Preface(state, model)
                            StoryText(state, model)
                            RatingAndWarnings(state, model)
                            TagsSection(state, model, pickers)
                            WhoCanRead(state, model)
                            CoverSection(state, model)
                        }
                    }
                }
            }
            StatusBarCover(page, Site.colours.page)
        }
        if (loaded && problem == null) {
            PostBar(state, model)
        }
    }
}

@Composable
private fun Notices(state: StoryFormState, model: StoryFormViewModel, onStory: (String) -> Unit) {
    (val saved, val kept, val notKept, val offered) = state

    Text(stringResource(R.string.write_required_note))
    if (saved?.coverProblem != null) {
        Text(textOf(coverFailed(saved.coverProblem)), color = Site.colours.danger)
        SiteButton(stringResource(R.string.write_open_the_story), { onStory(saved.storyId) }, primary = false)
    }
    KeptNotice(kept?.let { textOf(it) }, offered, model::carryOn, model::discard)
    if (notKept) {
        Text(stringResource(R.string.write_story_not_kept), color = Site.colours.danger)
    }
}

@Composable
private fun Preface(state: StoryFormState, model: StoryFormViewModel) {
    (val form, val languages, val restored) = state

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.write_preface))
        FormField(
            label = stringResource(R.string.write_title_required),
            value = form.title,
            onChange = { title -> model.change { copy(title = title) } },
            restored = restored,
            limit = InputTransformation.maxLengthReject(TITLE_LENGTH),
        )
        FormEditor(stringResource(R.string.write_summary), form.summary, { summary -> model.change { copy(summary = summary) } }, restored, most = SUMMARY_LENGTH)
        FormEditor(
            label = stringResource(R.string.write_notes),
            html = form.notes,
            onChange = { notes -> model.change { copy(notes = notes) } },
            restored = restored,
            hint = stringResource(R.string.write_notes_hint),
            most = NOTES_LENGTH,
        )
        SitePickOne(
            label = stringResource(R.string.write_language),
            choices = languages.map { (val code, val name) -> Choice(code, name) },
            chosen = form.language,
            onChoose = { language -> model.change { copy(language = language) } },
        )
        SitePickOne(
            label = stringResource(R.string.write_status),
            choices = statusChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = form.status,
            onChoose = { status -> model.change { copy(status = status) } },
        )
        SiteCheckbox(
            label = stringResource(R.string.write_one_shot),
            checked = form.isOneshot,
            onChange = { on -> model.change { copy(isOneshot = on) } },
            hint = stringResource(R.string.write_one_shot_hint),
        )
    }
}

@Composable
private fun StoryText(state: StoryFormState, model: StoryFormViewModel) {
    (val form, val restored, val creating, val removed) = state
    val text = model.text
    val settings by model.look.collectAsStateWithLifecycle(SettingsDto())
    var previewing by rememberSaveable { mutableStateOf(false) }

    if (!creating || text == null) {
        return
    }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.write_story_text))
        Hint(stringResource(R.string.write_first_chapter_hint))
        if (removed != null) {
            Text(textOf(removed))
        }
        FormField(stringResource(R.string.write_chapter_title), form.chapterTitle, { title -> model.change { copy(chapterTitle = title) } }, restored = restored)
        FormEditor(
            label = stringResource(R.string.write_chapter_notes),
            html = form.chapterNotesBefore,
            onChange = { notes -> model.change { copy(chapterNotesBefore = notes) } },
            restored = restored,
            hint = stringResource(R.string.write_shown_above_chapter),
            most = NOTES_LENGTH,
        )
        StoryEditor(stringResource(R.string.write_chapter_text_required), text, model::modeChosen) { previewing = true }
        Text(textOf(sizeLine(form.body.toByteArray().size)).removeSuffix(".") + stringResource(R.string.write_for_this_chapter), color = Site.colours.muted)
        FormEditor(
            label = stringResource(R.string.write_end_notes),
            html = form.chapterNotesAfter,
            onChange = { notes -> model.change { copy(chapterNotesAfter = notes) } },
            restored = restored,
            hint = stringResource(R.string.write_shown_below_chapter),
            most = NOTES_LENGTH,
        )
    }

    if (previewing) {
        ChapterPreview(1, form.chapterTitle, text.html, form.chapterNotesBefore, form.chapterNotesAfter, settings) { previewing = false }
    }
}

@Composable
private fun RatingAndWarnings(state: StoryFormState, model: StoryFormViewModel) {
    (val rating, val warnings) = state.form

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.write_rating_and_warnings))
        SitePickOne(
            label = stringResource(R.string.write_rating_required),
            choices = ratingChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = rating,
            onChoose = { chosen -> model.change { copy(rating = chosen) } },
        )
        Column {
            Text(stringResource(R.string.write_warnings_required))
            Hint(stringResource(R.string.write_warnings_hint))
            for ([value, label] in warningChoices) {
                SiteCheckbox(stringResource(label), value in warnings, { on -> model.change { copy(warnings = withWarning(this.warnings, value, on)) } })
            }
        }
    }
}

@Composable
private fun WhoCanRead(state: StoryFormState, model: StoryFormViewModel) {
    (val form, val mine) = state

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.write_who_can_read))
        Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for ((val value, val label, val hint) in visibilityChoices) {
                SiteRadio(stringResource(label), form.visibility == value, { model.change { copy(visibility = value) } }, hint = stringResource(hint))
            }
        }
        if (mine) {
            SiteCheckbox(
                label = stringResource(R.string.write_post_anonymously),
                checked = form.anonymous,
                onChange = { on -> model.change { copy(anonymous = on) } },
                hint = stringResource(R.string.write_post_anonymously_hint),
            )
            SiteCheckbox(
                label = stringResource(R.string.write_allow_download),
                checked = form.allowDownload,
                onChange = { on -> model.change { copy(allowDownload = on) } },
                hint = stringResource(R.string.write_allow_download_hint),
            )
        }
    }
}

@Composable
private fun PostBar(state: StoryFormState, model: StoryFormViewModel) {
    (val form, val saving, val saveProblem) = state
    val problems = storyProblems(form, state.creating, form.body.toByteArray().size)
    val series = leavesSeries(state)
    var listing by rememberSaveable { mutableStateOf(false) }
    var asking by rememberSaveable { mutableStateOf<String?>(null) }

    fun send(status: String) {
        if (series.isEmpty()) {
            model.submit(status)
        } else {
            asking = status
        }
    }

    Column(
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier
            .fillMaxWidth()
            .background(Site.colours.paper)
            .dashedLine(Site.colours.rule)
            .navigationBarsPadding()
            .padding(horizontal = 16.dp, vertical = 10.dp),
    ) {
        if (saveProblem != null) {
            Text(textOf(saveProblem), color = Site.colours.danger)
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            if (problems.isNotEmpty()) {
                SiteButton(pluralStringResource(R.plurals.write_before_you_post_count, problems.size, problems.size), { listing = true }, primary = false)
            }
            SiteButton(
                text = stringResource(
                    when {
                        saving -> R.string.saving
                        state.draft -> R.string.write_post_story
                        else -> R.string.write_save_changes
                    },
                ),
                onClick = { send(form.status) },
                enabled = problems.isEmpty() && !saving,
            )
            if (state.draft) {
                SiteButton(stringResource(R.string.write_save_as_draft), { send(DRAFT) }, primary = false, enabled = form.title.isNotBlank() && !saving)
            }
        }
    }

    if (listing) {
        SiteSheet(stringResource(R.string.write_before_you_post), { listing = false }) {
            for (problem in problems) {
                Text(textOf(problem))
            }
        }
    }
    asking?.let { status ->
        ConfirmDialog(
            text = stringResource(R.string.write_make_anonymous_question, series.joinToString(", ")),
            yes = stringResource(R.string.write_make_it_anonymous),
            no = stringResource(R.string.write_go_back),
            onYes = {
                asking = null
                model.submit(status)
            },
            onNo = { asking = null },
        )
    }
}
