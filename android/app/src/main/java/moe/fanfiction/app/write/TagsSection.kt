package moe.fanfiction.app.write

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.input.clearText
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.PickLine
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SitePickSeveral
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val SHOWN_OF_TAG = 40

fun tagProblems(tags: List<String>): List<Words> = listOfNotNull(
    pluralWords(R.plurals.write_story_too_many_tags, MOST_TAGS).takeIf { tags.size > MOST_TAGS },
    tags.firstOrNull { textLength(it) > TAG_LENGTH }?.let { words(R.string.write_tag_longer_than, it.take(SHOWN_OF_TAG), TAG_LENGTH) },
)

fun addTagWords(typed: String): Words {
    val tags = parseTags(typed)

    return if (tags.size == 1) {
        words(R.string.write_add_quoted, tags.single())
    } else {
        words(R.string.write_add_several_tags, pluralWords(R.plurals.write_tags, tags.size), tags.joinToString(", "))
    }
}

@Composable
fun TagsSection(state: StoryFormState, model: StoryFormViewModel, pickers: StoryPickersViewModel) {
    (val form, val story, val genres) = state
    var tagging by rememberSaveable { mutableStateOf(false) }
    var inspiring by rememberSaveable { mutableStateOf(false) }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.write_genres_and_tags))
        SitePickSeveral(
            label = stringResource(R.string.write_genres),
            choices = genres.map { Choice(it, it) },
            chosen = form.genres,
            most = genres.size,
            none = stringResource(R.string.write_none_chosen),
            onChoose = { chosen -> model.change { copy(genres = chosen) } },
        )
        Hint(stringResource(R.string.write_genres_hint))
        Text(stringResource(R.string.write_tags_title))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for (tag in form.tags) {
                SiteButton(stringResource(R.string.write_remove_tag, tag), { model.change { copy(tags = tags - tag) } }, primary = false, small = true)
            }
        }
        if (form.tags.size >= MOST_TAGS) {
            Text(textOf(pluralWords(R.plurals.write_most_tags, MOST_TAGS)))
        } else {
            SiteButton(stringResource(R.string.write_add_tags), { tagging = true }, primary = false)
        }
        Hint(stringResource(R.string.write_tags_hint, MOST_TAGS, TAG_LENGTH, form.tags.size))
        for (problem in tagProblems(form.tags)) {
            Text(textOf(problem), color = Site.colours.danger)
        }
        Text(stringResource(R.string.write_inspired_by_optional))
        for (inspiration in form.inspiredBy) {
            ChosenRow(
                name = inspiration.title,
                hint = stringResource(R.string.write_by_author, inspiration.author.ifEmpty { stringResource(R.string.write_anonymous) }),
                onRemove = { model.change { copy(inspiredBy = inspiredBy - inspiration) } },
            )
        }
        if (form.inspiredBy.size < MOST_INSPIRATIONS) {
            SiteButton(stringResource(R.string.write_name_inspiration), { inspiring = true }, primary = false)
        }
        Hint(stringResource(R.string.write_inspiration_hint, MOST_INSPIRATIONS))
    }

    if (tagging) {
        TagPicker(form, model, pickers) { tagging = false }
    }
    if (inspiring) {
        InspirationPicker(form, story?.id.orEmpty(), model, pickers) { inspiring = false }
    }
}

@Composable
private fun TagPicker(form: StoryForm, model: StoryFormViewModel, pickers: StoryPickersViewModel, onClose: () -> Unit) {
    val found by pickers.state.collectAsStateWithLifecycle()
    val text = rememberTextFieldState()
    val typed = text.text.trim().toString()

    fun add(raw: String) {
        model.change { copy(tags = withTags(tags, raw)) }
        text.clearText()
    }

    DisposableEffect(Unit) {
        onDispose(pickers::closed)
    }

    FullPage(stringResource(R.string.write_tags_title), onClose) {
        SearchBox(stringResource(R.string.write_tags_title), text, pickers::tags, onSubmit = { submitted ->
            if (submitted.isNotEmpty()) {
                add(submitted)
            }
        })
        Hint(stringResource(R.string.write_tag_picker_hint, form.tags.size))
        LazyColumn {
            if (parseTags(typed).isNotEmpty()) {
                item(key = "add what is typed") { PickLine(textOf(addTagWords(typed)), "", { add(typed) }) }
            }
            items(found.tags.filterNot { hit -> form.tags.any { it.equals(hit.tag, ignoreCase = true) } }, key = { it.tag }) { hit ->
                PickLine(hit.tag, textOf(shownAndHidden(pluralWords(R.plurals.stories, hit.storyCount), hit.hiddenCount)), { add(hit.tag) })
            }
        }
    }
}

@Composable
private fun InspirationPicker(form: StoryForm, storyId: String, model: StoryFormViewModel, pickers: StoryPickersViewModel, onClose: () -> Unit) {
    val found by pickers.state.collectAsStateWithLifecycle()
    val text = rememberTextFieldState()
    val without = form.inspiredBy.map { it.id } + storyId

    DisposableEffect(Unit) {
        onDispose(pickers::closed)
    }

    FullPage(stringResource(R.string.write_inspired_by), onClose, done = stringResource(R.string.close)) {
        SearchBox(stringResource(R.string.write_search_story_titles), text, { pickers.stories(it, without) })
        LazyColumn {
            items(found.stories, key = { it.id }) { story ->
                val author = textOf(writerName(story.author))

                PickLine(story.title, stringResource(R.string.write_by_author, author), {
                    model.change { copy(inspiredBy = inspiredBy + PickedInspiration(story.id, story.title, authorName(story.author))) }
                    onClose()
                })
            }
        }
    }
}
