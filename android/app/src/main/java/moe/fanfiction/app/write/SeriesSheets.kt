package moe.fanfiction.app.write

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.maxLengthReject
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.editor.rememberEditor
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.SeriesSaveDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.story.lengthLine
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

fun storyRowHint(story: StoryDto): Words {
    (val status, val wordCount, val chapterCount, val isOneshot) = story
    val length = lengthLine(wordCount, chapterCount, status, isOneshot)

    return if (status == DRAFT) words(R.string.write_draft_with_length, length) else length
}

@Composable
fun SeriesFormSheet(series: SeriesDto?, model: SeriesToolsViewModel, onClose: () -> Unit, onSaved: (Saved) -> Unit, onDeleted: () -> Unit) {
    val state by model.state.collectAsStateWithLifecycle()
    (val busy, val problem, val saved, val deleted, val cover, val largestPicture) = state
    val title = rememberTextFieldState(series?.title.orEmpty())
    val caption = rememberTextFieldState(series?.coverCaption.orEmpty())
    val summary = rememberEditor(series?.summary.orEmpty())
    var complete by rememberSaveable { mutableStateOf(series?.isComplete ?: false) }
    var deleting by rememberSaveable { mutableStateOf(false) }
    val current = series?.coverImageUrl.orEmpty()
    val summaryLength = textLength(summary.html)

    LaunchedEffect(saved) {
        if (saved != null) {
            model.begin()
            onSaved(saved)
        }
    }
    LaunchedEffect(deleted) {
        if (deleted) {
            model.begin()
            onDeleted()
        }
    }

    FullPage(
        title = stringResource(if (series == null) R.string.write_start_a_series else R.string.write_edit_the_series),
        onClose = {
            model.begin()
            onClose()
        },
        done = stringResource(R.string.cancel),
    ) {
        LazyColumn(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            item(key = "form") {
                Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    SiteField(stringResource(R.string.write_title), title, limit = InputTransformation.maxLengthReject(SERIES_TITLE_LENGTH))
                    TextEditor(stringResource(if (series == null) R.string.write_summary_optional else R.string.write_summary), summary, below = {
                        Text(
                            stringResource(R.string.write_characters_of, counted(summaryLength), counted(SERIES_SUMMARY_LENGTH)),
                            color = if (summaryLength > SERIES_SUMMARY_LENGTH) Site.colours.danger else Site.colours.muted,
                        )
                    })
                    if (series != null) {
                        SiteCheckbox(stringResource(R.string.write_series_complete), complete, { complete = it })
                    }
                    CoverPicker(
                        current = current,
                        caption = caption.text.toString(),
                        pick = cover,
                        largest = largestPicture,
                        onSave = stringResource(if (series == null) R.string.write_when_series_started else R.string.write_when_series_saved),
                        onPick = model::pickCover,
                        onRemove = { model.setCover(CoverChoice.Remove) },
                        onKeep = { model.setCover(CoverChoice.Keep) },
                    )
                    if (showsCover(cover.cover, current)) {
                        SiteField(stringResource(R.string.write_caption), caption)
                    }
                    if (problem != null) {
                        Text(textOf(problem), color = Site.colours.danger)
                    }
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        SiteButton(
                            text = stringResource(if (series == null) R.string.write_start_the_series else R.string.save),
                            onClick = { model.save(series?.id, SeriesSaveDto(title.text.trim().toString(), summary.html, caption.text.trim().toString(), complete)) },
                            enabled = !busy && title.text.isNotBlank() && summaryLength <= SERIES_SUMMARY_LENGTH,
                        )
                        if (series != null) {
                            SiteButton(stringResource(R.string.write_delete_the_series), { deleting = true }, primary = false, enabled = !busy)
                        }
                    }
                    if (series != null) {
                        Hint(stringResource(R.string.write_delete_series_hint))
                    }
                }
            }
        }
    }

    if (deleting && series != null) {
        ConfirmDialog(
            text = stringResource(R.string.write_delete_series_question, series.title),
            yes = stringResource(R.string.write_delete_the_series),
            no = stringResource(R.string.keep_it),
            onYes = {
                deleting = false
                model.delete(series.id)
            },
            onNo = { deleting = false },
        )
    }
}

@Composable
fun AddStoriesSheet(series: SeriesDto, model: SeriesToolsViewModel, onClose: () -> Unit, onLogIn: () -> Unit) {
    val state by model.state.collectAsStateWithLifecycle()
    val stories by model.ownStories.collectAsStateWithLifecycle()
    val search = rememberTextFieldState()
    val inside = remember(series) { series.stories.map { it.id }.toSet() }
    val empty = stringResource(R.string.write_no_stories_written)
    var taking by remember { mutableStateOf<StoryDto?>(null) }

    LaunchedEffect(Unit) {
        model.searchStories("")
    }

    taking?.let { story ->
        ConfirmDialog(
            text = stringResource(R.string.write_take_out_question, story.title),
            yes = stringResource(R.string.write_take_it_out),
            no = stringResource(R.string.write_leave_it_in),
            onYes = {
                taking = null
                model.takeOut(series.id, story.id)
            },
            onNo = { taking = null },
        )
    }

    FullPage(
        title = stringResource(R.string.write_add_your_stories),
        onClose = {
            model.begin()
            onClose()
        },
    ) {
        Hint(stringResource(R.string.write_add_stories_hint))
        SearchBox(stringResource(R.string.write_search_your_stories), search, model::searchStories)
        state.problem?.let { Text(textOf(it), color = Site.colours.danger) }
        LazyColumn {
            pagedItems(
                state = stories,
                key = { it.id },
                empty = empty,
                onMore = model.stories::loadMore,
                onRetry = model.stories::retry,
                onLogIn = onLogIn,
            ) { story ->
                if (story.id in inside) {
                    ChosenRow(
                        name = story.title,
                        hint = stringResource(R.string.write_in_this_series, textOf(storyRowHint(story))),
                        onRemove = { taking = story },
                        remove = stringResource(R.string.write_take_out),
                    )
                } else {
                    ChosenRow(story.title, textOf(storyRowHint(story)), { model.add(series.id, story.id) }, remove = stringResource(R.string.write_add))
                }
            }
        }
    }
}

@Composable
fun SeriesPicker(storyId: String, model: SeriesToolsViewModel, onClose: () -> Unit) {
    val state by model.state.collectAsStateWithLifecycle()
    (val busy, val problem, val added, val own) = state
    var chosen by rememberSaveable { mutableStateOf(NEW_SERIES) }
    val title = rememberTextFieldState()
    val newSeries = stringResource(R.string.write_a_new_series)
    val choices = remember(own, newSeries) { listOf(Choice(NEW_SERIES, newSeries)) + own.orEmpty().map { Choice(it.id, it.title) } }


    LaunchedEffect(Unit) {
        model.loadOwn()
    }
    LaunchedEffect(added) {
        if (added) {
            model.begin()
            onClose()
        }
    }

    FullPage(
        title = stringResource(R.string.write_add_to_a_series),
        onClose = {
            model.begin()
            onClose()
        },
        done = stringResource(R.string.cancel),
    ) {
        Hint(stringResource(R.string.write_add_to_series_hint))
        SitePickOne(stringResource(R.string.write_series), choices, chosen, { chosen = it })
        if (chosen == NEW_SERIES) {
            SiteField(stringResource(R.string.write_new_series_title), title, limit = InputTransformation.maxLengthReject(SERIES_TITLE_LENGTH))
        }
        if (problem != null) {
            Text(textOf(problem), color = Site.colours.danger)
        }
        SiteButton(
            text = stringResource(R.string.write_add_it),
            onClick = {
                if (chosen == NEW_SERIES) {
                    model.addToNew(title.text.toString(), storyId)
                } else {
                    model.add(chosen, storyId)
                }
            },
            enabled = !busy && (chosen != NEW_SERIES || title.text.isNotBlank()),
        )
    }
}

@Composable
fun PartTools(series: SeriesDto, story: StoryDto, index: Int, model: SeriesToolsViewModel) {
    val state by model.state.collectAsStateWithLifecycle()
    var taking by rememberSaveable { mutableStateOf(false) }

    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(stringResource(R.string.write_earlier), { model.move(series, story.id, -1) }, primary = false, small = true, enabled = !state.busy && index > 0)
        SiteButton(
            text = stringResource(R.string.write_later),
            onClick = { model.move(series, story.id, 1) },
            primary = false,
            small = true,
            enabled = !state.busy && index < series.stories.lastIndex,
        )
        SiteButton(stringResource(R.string.write_take_out), { taking = true }, primary = false, small = true, enabled = !state.busy)
    }

    if (taking) {
        ConfirmDialog(
            text = stringResource(R.string.write_take_out_question, story.title),
            yes = stringResource(R.string.write_take_it_out),
            no = stringResource(R.string.write_leave_it_in),
            onYes = {
                taking = false
                model.takeOut(series.id, story.id)
            },
            onNo = { taking = false },
        )
    }
}
