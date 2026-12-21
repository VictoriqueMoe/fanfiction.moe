package moe.fanfiction.app.story

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

private val boxCorner = 12.dp

data class Place(val started: Boolean, val finished: Boolean, val next: Int, val readThrough: Int)

fun placeIn(story: StoryDetailDto): Place {
    (val readingProgress, val readThrough, val chapterCount) = story
    val started = readingProgress > 0 || readThrough > 0
    val finished = chapterCount > 0 && readThrough >= chapterCount

    return Place(started, finished, if (finished) 1 else chapterToRead(readingProgress, readThrough, chapterCount), readThrough)
}

private fun Modifier.boxed(first: Boolean, last: Boolean, colour: Color): Modifier = clipToBounds().drawWithContent {
    val line = 2.dp.toPx()
    val corner = boxCorner.toPx()
    val top = if (first) line / 2 else -corner * 2
    val bottom = if (last) size.height - line / 2 else size.height + corner * 2

    drawContent()
    drawRoundRect(colour, Offset(line / 2, top), Size(size.width - line, bottom - top), CornerRadius(corner), Stroke(line))
}

fun LazyListScope.chapterRows(
    story: StoryDetailDto,
    place: Place,
    marking: Boolean,
    busy: Boolean,
    onRead: (Int) -> Unit,
    onMarkRead: (Int) -> Unit,
    onMarkUnread: (Int) -> Unit,
    onEdit: (Int) -> Unit,
) {
    val chapters = story.chapters

    itemsIndexed(chapters, key = { _, chapter -> chapter.id }) { index, chapter ->
        val number = chapter.chapterNumber
        val isRead = number <= place.readThrough

        ChapterRow(
            chapter = chapter,
            first = index == 0,
            last = index == chapters.lastIndex,
            isNext = place.started && !place.finished && number == place.next,
            isRead = isRead,
            onClick = { onRead(number) },
        ) {
            if (marking) {
                TextButton(
                    text = stringResource(if (isRead) R.string.story_mark_unread_from_here else R.string.story_read_up_to_here),
                    onClick = { if (!busy) (if (isRead) onMarkUnread(number) else onMarkRead(number)) },
                )
            }
            if (story.canEdit) {
                if (chapter.waitingPictures > 0) {
                    Text(textOf(pluralWords(R.plurals.story_pictures_to_upload, chapter.waitingPictures)), style = SiteText.small, color = Site.colours.muted)
                }
                TextButton(stringResource(R.string.story_edit_chapter_number, chapter.chapterNumber), { onEdit(number) })
            }
        }
    }
}

@Composable
private fun ChapterRow(
    chapter: ChapterSummaryDto,
    first: Boolean,
    last: Boolean,
    isNext: Boolean,
    isRead: Boolean,
    onClick: () -> Unit,
    action: @Composable () -> Unit,
) {
    (val paper, val ink, val muted, val rule, val butter) = Site.colours
    (val chapterNumber, val title, val wordCount) = chapter
    val shape = RoundedCornerShape(
        topStart = if (first) boxCorner else 0.dp,
        topEnd = if (first) boxCorner else 0.dp,
        bottomStart = if (last) boxCorner else 0.dp,
        bottomEnd = if (last) boxCorner else 0.dp,
    )
    val row = Modifier
        .padding(horizontal = 16.dp)
        .fillMaxWidth()
        .boxed(first, last, ink)
        .clip(shape)
        .background(if (isNext) butter else paper)

    FlowRow(
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = (if (first) row else row.dashedLine(rule))
            .clickable(onClick = onClick)
            .heightIn(min = 50.dp)
            .padding(horizontal = 14.dp, vertical = 10.dp),
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
            Text("$chapterNumber", modifier = Modifier.widthIn(min = 24.dp))
            Text(textOf(chapterTitle(chapterNumber, title)), modifier = Modifier.weight(1f))
            Text(
                text = when {
                    isNext -> stringResource(R.string.story_next)
                    isRead -> stringResource(R.string.story_mark_read)
                    else -> textOf(pluralWords(R.plurals.story_words, wordCount))
                },
                style = SiteText.hand,
                color = if (isNext) ink else muted,
            )
        }
        action()
    }
}
