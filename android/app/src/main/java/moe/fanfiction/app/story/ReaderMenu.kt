package moe.fanfiction.app.story

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.times
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.menu.MATCH_PHONE
import moe.fanfiction.app.menu.colourChoices
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf

private const val NARROWEST = 34

enum class ReaderSheet { None, Menu, Chapters, Look, Note }

data class ReaderComments(val row: String, val count: Int, val open: () -> Unit)

@Composable
fun ReaderSheets(
    sheet: ReaderSheet,
    onSheet: (ReaderSheet) -> Unit,
    story: StoryDetailDto,
    current: Int?,
    settings: SettingsDto,
    member: Boolean,
    unsaved: Throwable?,
    comments: ReaderComments,
    onChapter: (Int) -> Unit,
    onChoose: (SettingsDto) -> Unit,
    onReport: (() -> Unit)?,
    onOpen: (Destination) -> Unit,
) {
    val close = { onSheet(ReaderSheet.None) }

    when (sheet) {
        ReaderSheet.None -> Unit
        ReaderSheet.Menu -> ReadingMenu(story, current, lookOf(settings).layout, comments, onSheet, onChoose, onReport, onOpen)
        ReaderSheet.Chapters -> SiteSheet(stringResource(R.string.story_chapters), close, scrolls = false) {
            LazyColumn(state = rememberLazyListState(initialFirstVisibleItemIndex = maxOf(0, (current ?: 1) - 1))) {
                items(story.chapters, key = { it.id }) { chapter ->
                    ChapterLine(chapter, chapter.chapterNumber == current, chapter.chapterNumber <= story.readThrough) {
                        close()
                        onChapter(chapter.chapterNumber)
                    }
                }
            }
        }
        ReaderSheet.Look -> HowItReads(settings, member, unsaved, close, onChoose)
        ReaderSheet.Note -> SiteSheet(stringResource(R.string.story_writer_note), close) {
            val notes = remember(story.notes) { richText(story.notes, BuildConfig.BASE_URL, findLinks = true) }

            for (block in notes) {
                BlockView(block, SiteText.body)
            }
        }
    }
}

@Composable
private fun ReadingMenu(
    story: StoryDetailDto,
    current: Int?,
    layout: String,
    comments: ReaderComments,
    onSheet: (ReaderSheet) -> Unit,
    onChoose: (SettingsDto) -> Unit,
    onReport: (() -> Unit)?,
    onOpen: (Destination) -> Unit,
) {
    (val id, val notes, val status, val chapters, val canEdit, val canAddChapter) = story
    (val row, val count, val open) = comments
    val close = { onSheet(ReaderSheet.None) }

    SiteSheet(stringResource(R.string.story_reading_menu), close) {
        Column {
            MenuRow(
                stringResource(R.string.story_chapters),
                if (current == null) textOf(pluralWords(R.plurals.chapters, chapters.size)) else stringResource(R.string.story_chapter_of, current, chapters.size),
            ) {
                onSheet(ReaderSheet.Chapters)
            }
            MenuRow(stringResource(R.string.story_how_it_reads)) { onSheet(ReaderSheet.Look) }
            if (notes.isNotEmpty()) {
                MenuRow(stringResource(R.string.story_writer_note)) { onSheet(ReaderSheet.Note) }
            }
            if (current != null) {
                MenuRow(stringResource(if (layout == PAGES) R.string.story_scroll_instead else R.string.story_turn_pages_instead)) {
                    close()
                    onChoose(SettingsDto(readerLayout = if (layout == PAGES) SCROLL else PAGES))
                }
            }
            if (status != DRAFT) {
                MenuRow(row, "$count") {
                    close()
                    open()
                }
            }
            if (canEdit) {
                MenuRow(stringResource(R.string.story_edit_story_info)) { onOpen(Destination.EditStory(id)) }
            }
            if (canEdit && current != null) {
                MenuRow(stringResource(R.string.story_edit_chapter)) { onOpen(Destination.EditChapter(id, current)) }
            }
            if (canAddChapter) {
                MenuRow(stringResource(R.string.story_add_chapter)) { onOpen(Destination.AddChapter(id)) }
            }
            if (onReport != null) {
                MenuRow(stringResource(R.string.story_report_chapter)) {
                    close()
                    onReport()
                }
            }
        }
    }
}

@Composable
private fun ChapterLine(chapter: ChapterSummaryDto, here: Boolean, read: Boolean, onClick: () -> Unit) {
    (val muted, val rule, val butter) = Site.colours
    (val chapterNumber, val title) = chapter

    Row(
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .dashedLine(rule)
            .background(if (here) butter else Site.colours.paper)
            .clickable(onClick = onClick)
            .semantics { selected = here }
            .heightIn(min = 52.dp)
            .padding(vertical = 12.dp),
    ) {
        Text("$chapterNumber", modifier = Modifier.widthIn(min = 24.dp))
        Text(textOf(chapterTitle(chapterNumber, title)), modifier = Modifier.weight(1f))
        Text(
            text = when {
                here -> stringResource(R.string.story_where_you_are)
                read -> stringResource(R.string.story_mark_read)
                else -> ""
            },
            style = SiteText.hand,
            color = muted,
        )
    }
}

@Composable
private fun <T> Setting(label: String, choices: List<Choice<T>>, chosen: T, onChoose: (T) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text(label, style = SiteText.small, color = Site.colours.muted)
        SiteChoices(choices, chosen, onChoose)
    }
}

@Composable
private fun HowItReads(settings: SettingsDto, member: Boolean, unsaved: Throwable?, onClose: () -> Unit, onChoose: (SettingsDto) -> Unit) {
    (val muted, val danger) = Site.colours
    val look = lookOf(settings)
    (val typeface, val size, val measure, val leading, val layout) = look
    val across = windowWidth()
    val narrowest = with(LocalDensity.current) { (NARROWEST * readingStyle(look, across > WIDE_SCREEN.dp).fontSize).toDp() }

    SiteSheet(stringResource(R.string.story_how_it_reads), onClose) {
        Setting(stringResource(R.string.story_typeface), typefaces.map { [value, label] -> Choice(value, stringResource(label)) }, typeface) { onChoose(SettingsDto(readerTypeface = it)) }
        Setting(stringResource(R.string.story_text_size), textSizes.map { [value, label] -> Choice(value, stringResource(label)) }, size) { onChoose(SettingsDto(readerSize = it)) }
        if (across - paperStart - paperEnd > narrowest) {
            Setting(stringResource(R.string.story_line_width), lineWidths.map { [value, label] -> Choice(value, stringResource(label)) }, measure) { onChoose(SettingsDto(readerMeasure = it)) }
        }
        Setting(stringResource(R.string.story_line_spacing), lineSpacings.map { [value, label] -> Choice(value, stringResource(label)) }, leading) { onChoose(SettingsDto(readerLeading = it)) }
        Setting(stringResource(R.string.story_chapters), layouts.map { [value, label] -> Choice(value, stringResource(label)) }, layout) { onChoose(SettingsDto(readerLayout = it)) }
        Setting(stringResource(R.string.story_colours), colourChoices.map { [value, label] -> Choice(value, stringResource(label)) }, settings.colourScheme.ifEmpty { MATCH_PHONE }) { onChoose(SettingsDto(colourScheme = it)) }
        if (unsaved != null) {
            Text(stringResource(R.string.story_account_did_not_save, textOf(problemOf(unsaved).text)), color = danger)
        }
        Text(
            text = stringResource(if (member) R.string.story_kept_with_account else R.string.story_kept_on_phone),
            style = SiteText.small,
            color = muted,
        )
    }
}
