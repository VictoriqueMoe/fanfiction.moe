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
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.times
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.menu.MATCH_PHONE
import moe.fanfiction.app.menu.colourChoices
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.OPENS_SITE
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.richText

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
        ReaderSheet.Chapters -> SiteSheet("Chapters", close, scrolls = false) {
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
        ReaderSheet.Note -> SiteSheet("A note from the writer", close) {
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

    SiteSheet("Reading menu", close) {
        Column {
            MenuRow("Chapters", if (current == null) countOf(chapters.size, "chapter", "chapters") else "$current of ${chapters.size}") {
                onSheet(ReaderSheet.Chapters)
            }
            MenuRow("How it reads") { onSheet(ReaderSheet.Look) }
            if (notes.isNotEmpty()) {
                MenuRow("A note from the writer") { onSheet(ReaderSheet.Note) }
            }
            if (current != null) {
                MenuRow(if (layout == PAGES) "Scroll instead of turning pages" else "Turn pages instead of scrolling") {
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
                MenuRow("Edit story info", OPENS_SITE) { onOpen(Destination.OnSite("/stories/$id/edit")) }
            }
            if (canEdit && current != null) {
                MenuRow("Edit chapter", OPENS_SITE) { onOpen(Destination.OnSite("/stories/$id/chapters/$current/edit")) }
            }
            if (canAddChapter) {
                MenuRow("Add a chapter", OPENS_SITE) { onOpen(Destination.OnSite("/stories/$id/chapters/new")) }
            }
            if (onReport != null) {
                MenuRow("Report this chapter") {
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
        Text(chapterTitle(chapterNumber, title), modifier = Modifier.weight(1f))
        Text(
            text = when {
                here -> "Where you are"
                read -> "Read"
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

    SiteSheet("How it reads", onClose) {
        Setting("Typeface", typefaces, typeface) { onChoose(SettingsDto(readerTypeface = it)) }
        Setting("Text size", textSizes, size) { onChoose(SettingsDto(readerSize = it)) }
        if (across - paperStart - paperEnd > narrowest) {
            Setting("Line width", lineWidths, measure) { onChoose(SettingsDto(readerMeasure = it)) }
        }
        Setting("Line spacing", lineSpacings, leading) { onChoose(SettingsDto(readerLeading = it)) }
        Setting("Chapters", layouts, layout) { onChoose(SettingsDto(readerLayout = it)) }
        Setting("Colours", colourChoices, settings.colourScheme.ifEmpty { MATCH_PHONE }) { onChoose(SettingsDto(colourScheme = it)) }
        if (unsaved != null) {
            Text("Your account did not save that. ${problemOf(unsaved).text}", color = danger)
        }
        Text(
            text = if (member) "Kept with your account, so the site reads the same way." else "Kept on this phone.",
            style = SiteText.small,
            color = muted,
        )
    }
}
