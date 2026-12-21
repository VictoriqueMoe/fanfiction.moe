package moe.fanfiction.app.write

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.net.dto.ImportResultDto
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

@Composable
fun ImportScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, model: ImportViewModel = hiltViewModel(), pickers: StoryPickersViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val file, val form, val kinds, val universes, val busy, val sent, val problem, val result) = state
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { picked -> picked?.let(model::pick) }
    val page = rememberScrollState()

    Box(Modifier.fillMaxSize()) {
        Column(Modifier.fillMaxSize().verticalScroll(page)) {
            PageHead(stringResource(R.string.write_import_stories), Site.colours.butter, onBack, crumb = stringResource(R.string.write_post_a_story))
            Column(
                verticalArrangement = Arrangement.spacedBy(22.dp),
                modifier = Modifier.navigationBarsPadding().padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 28.dp),
            ) {
                Text(stringResource(R.string.write_import_intro))
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    SectionTitle(stringResource(R.string.write_the_file))
                    Text(file?.name ?: stringResource(R.string.write_no_file_chosen))
                    SiteButton(
                        text = stringResource(if (file == null) R.string.write_choose_a_file else R.string.write_choose_another_file),
                        onClick = { picker.launch(importTypes) },
                        primary = false,
                        enabled = !busy,
                    )
                }
                Hint(stringResource(R.string.write_import_belonging_hint))
                WhereItBelongs(
                    belonging = Belonging(
                        form = form,
                        kinds = kinds,
                        universes = universes,
                        title = R.string.write_where_they_belong,
                        question = R.string.write_what_are_you_importing,
                        choices = importKinds,
                        newUniverse = R.string.write_new_universe_for_them,
                        nameHint = R.string.write_universe_name_hint_import,
                    ),
                    change = model::change,
                    pickers = pickers,
                )
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    if (busy && file != null && file.size > 0) {
                        LinearProgressIndicator(
                            progress = { progress(sent, file.size) },
                            color = Site.colours.accent,
                            trackColor = Site.colours.rule,
                            modifier = Modifier.fillMaxWidth(),
                        )
                    } else if (busy) {
                        LinearProgressIndicator(color = Site.colours.accent, trackColor = Site.colours.rule, modifier = Modifier.fillMaxWidth())
                    }
                    if (problem != null) {
                        Text(textOf(problem), color = Site.colours.danger)
                    }
                    SiteButton(stringResource(if (busy) R.string.write_importing else R.string.write_import), model::send, enabled = canImport(state))
                }
                if (result != null) {
                    Imported(result, onOpen)
                }
                TapedNote {
                    Text(stringResource(R.string.write_what_it_reads), style = SiteText.heading)
                    for ([kind, what] in reads) {
                        Text(stringResource(kind))
                        Hint(stringResource(what))
                    }
                }
            }
        }
        StatusBarCover(page, Site.colours.page)
    }
}

@Composable
private fun Imported(result: ImportResultDto, onOpen: (Destination) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(textOf(importHeading(result)))
        for ((val id, val title, val chapters, val notes) in result.stories) {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                TextButton(title, { onOpen(Destination.Story(id)) })
                Hint(stringResource(R.string.write_saved_as_draft, textOf(pluralWords(R.plurals.chapters, chapters))))
                for (note in notes) {
                    Text(note, style = SiteText.small)
                }
                SiteButton(stringResource(R.string.write_check_and_post), { onOpen(Destination.EditStory(id)) }, primary = false, small = true)
            }
        }
        for ((val title, val reason) in result.failed) {
            Text("$title: $reason", color = Site.colours.danger)
        }
    }
}
