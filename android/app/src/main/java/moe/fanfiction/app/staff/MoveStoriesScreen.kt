package moe.fanfiction.app.staff

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.text.input.rememberTextFieldState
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
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.PickLine
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

@Composable
fun MoveStoriesScreen(onBack: () -> Unit, onLogIn: () -> Unit, model: MoveStoriesViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val stories by model.stories.collectAsStateWithLifecycle()
    (val fandom, val problem, val author, val search, val chosen, val everything, val busy, val moved) = state
    val name = fandom?.name ?: stringResource(R.string.wrangling_this_fandom)
    val typed = rememberTextFieldState(search)
    val empty = stringResource(R.string.wrangling_no_stories_match)
    var placing by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(moved) {
        if (moved != null) {
            placing = false
        }
    }

    if (placing) {
        FullPage(stringResource(R.string.wrangling_where_they_go), { placing = false }, done = stringResource(R.string.wrangling_back_to_the_stories), scrolls = true) {
            Text(textOf(chosenWords(state, stories.total)), style = SiteText.hand)
            Destination(state, model)
            Characters(state, model, name)
            Finish(state, model, name)
        }
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(
            title = stringResource(R.string.wrangling_move_stories_out_of, name),
            fill = Site.colours.ice,
            onBack = onBack,
            crumb = stringResource(R.string.wrangling_title),
            back = stringResource(R.string.wrangling_back_to_wrangling),
        )
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.weight(1f).fillMaxWidth()) {
            if (problem != null && fandom == null) {
                item(key = "problem") { ProblemView(problem, model::load, onLogIn) }
                return@LazyColumn
            }

            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(stringResource(R.string.wrangling_move_stories_intro))
                    if (moved != null) {
                        Text(textOf(moved))
                    }
                    if (author.isNotEmpty()) {
                        Text(stringResource(R.string.wrangling_only_stories_by, author))
                        TextButton(stringResource(R.string.wrangling_show_every_writer), { model.only("") })
                    }
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        SiteButton(
                            text = textOf(plainPluralWords(if (search.isEmpty()) R.plurals.wrangling_choose_all else R.plurals.wrangling_choose_all_matching, stories.total)),
                            onClick = model::chooseAll,
                            primary = false,
                            small = true,
                            enabled = stories.total > 0 && !busy,
                        )
                        SiteButton(stringResource(R.string.wrangling_clear), model::clear, primary = false, small = true, enabled = (everything || chosen.isNotEmpty()) && !busy)
                    }
                    SearchBox(stringResource(R.string.wrangling_search_these_stories), typed, model::look)
                }
            }
            pagedItems(stories, { it.id }, empty, model.list::loadMore, model.list::retry, onLogIn) { story ->
                Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 6.dp)) {
                    if (everything) {
                        Text(stringResource(R.string.wrangling_story_chosen, story.title))
                        Hint(textOf(storyHint(story)))
                    } else {
                        SiteCheckbox(story.title, story.id in chosen, { on -> model.tick(story.id, on) }, hint = textOf(storyHint(story)), enabled = !busy)
                    }
                    if (author.isEmpty()) {
                        TextButton(stringResource(R.string.wrangling_only_writer, story.authorUsername), { model.only(story.authorUsername) })
                    }
                }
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
            Text(textOf(chosenWords(state, stories.total)), style = SiteText.hand)
            SiteButton(stringResource(R.string.wrangling_choose_where_they_go), { placing = true }, enabled = selectionOf(state) != null && !busy)
        }
    }
}

@Composable
private fun Destination(state: MoveState, model: MoveStoriesViewModel) {
    (val found, val findProblem, val target, val targetBusy, val targetProblem, val busy) = state
    val text = rememberTextFieldState()

    SectionTitle(stringResource(R.string.wrangling_where_they_belong))
    when {
        target != null -> {
            (val name, val kind) = target

            Text(stringResource(R.string.wrangling_target, name, textOf(kind)))
            SiteButton(stringResource(R.string.wrangling_pick_another), model::pickAnother, primary = false, small = true, enabled = !busy)
        }
        targetBusy -> Text(stringResource(R.string.wrangling_making_fandom), color = Site.colours.muted)
        else -> {
            SearchBox(stringResource(R.string.wrangling_move_them_to), text, model::find)
            Hint(stringResource(R.string.wrangling_move_them_to_hint))
            if (findProblem) {
                Text(stringResource(R.string.wrangling_search_failed), color = Site.colours.danger)
            }
            for (hit in found) {
                (val title) = hit

                PickLine(title, textOf(destinationHint(hit)), { model.pick(hit) })
            }
        }
    }
    if (targetProblem != null) {
        Text(textOf(targetProblem), color = Site.colours.danger)
    }
}

@Composable
private fun Characters(state: MoveState, model: MoveStoriesViewModel, fandom: String) {
    (val target, val asked, val charactersProblem, val cast, val picked) = state

    SectionTitle(stringResource(R.string.wrangling_their_characters))
    when {
        target == null -> Text(stringResource(R.string.wrangling_pick_where_first))
        charactersProblem -> {
            Text(stringResource(R.string.wrangling_their_characters_not_loaded), color = Site.colours.danger)
            SiteButton(stringResource(R.string.try_again), model::ask, primary = false, small = true)
        }
        asked == null -> Text(stringResource(R.string.loading), color = Site.colours.muted)
        asked.characters.isEmpty() -> Text(stringResource(R.string.wrangling_no_characters_from, fandom))
        else -> for (character in asked.characters) {
            (val id, val name) = character

            Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(name)
                Hint(textOf(usedWords(character)))
                SitePickOne(
                    label = stringResource(R.string.wrangling_match_for, name),
                    choices = matchChoices(character, cast).map { [value, label] -> Choice(value, textOf(label)) },
                    chosen = matchFor(character, picked),
                    onChoose = { into -> model.match(id, into) },
                )
            }
        }
    }
}

@Composable
private fun Finish(state: MoveState, model: MoveStoriesViewModel, name: String) {
    (val target, val asked, val confirming, val busy, val moveProblem) = state

    if (moveProblem != null) {
        Text(textOf(moveProblem), color = Site.colours.danger)
    }

    if (target == null || asked == null) {
        return
    }

    val moving = textOf(pluralWords(R.plurals.stories, asked.stories))

    if (confirming) {
        Text(stringResource(R.string.wrangling_move_from_to_question, moving, name, target.name))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(stringResource(R.string.wrangling_move), model::move, enabled = !busy)
            SiteButton(stringResource(R.string.cancel), { model.confirm(false) }, primary = false)
        }
    } else {
        SiteButton(
            text = if (busy) stringResource(R.string.wrangling_moving) else stringResource(R.string.wrangling_move_count_to, moving, target.name),
            onClick = { model.confirm(true) },
            enabled = !busy && asked.stories > 0,
        )
    }
}
