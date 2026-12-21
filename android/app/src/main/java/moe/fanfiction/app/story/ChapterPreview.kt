package moe.fanfiction.app.story

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.rememberGraphicsLayer
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.times
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.textOf

private const val UNSAVED = "preview"

@Composable
fun ChapterPreview(number: Int, title: String, body: String, notesBefore: String, notesAfter: String, settings: SettingsDto, onClose: () -> Unit) {
    val look = lookOf(settings)
    val style = readingStyle(look, windowWidth() > WIDE_SCREEN.dp)
    val lineWidth = lineWidthOf(look)?.let { ems -> with(LocalDensity.current) { (ems * style.fontSize).toDp() } }
    val chapter = remember(title, body, notesBefore, notesAfter) { ChapterDto(UNSAVED, number, title, body, notesBefore, notesAfter) }
    val open by produceState<OpenChapter?>(null, chapter) { value = opened(chapter) }
    val named = textOf(chapterTitle(number, title))
    val parts = remember(open, named) { open?.let { partsOf(it, named) } }
    val pager = rememberPager(number, atEnd = false) { null }
    val snapshot = rememberGraphicsLayer()

    FullPage(stringResource(R.string.story_preview_as_pages), onClose, done = stringResource(R.string.close)) {
        PagedPaper(pager, parts, style, lineWidth, part = 0, snapshot = snapshot, onTurn = { by -> pager.turn(by) }, modifier = Modifier.weight(1f))
        FlowRow(
            horizontalArrangement = Arrangement.SpaceBetween,
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth(),
        ) {
            SiteButton(stringResource(R.string.story_previous_page), { pager.turn(-1) }, primary = false, small = true, enabled = pager.shown > 0)
            Text(stringResource(R.string.story_page_of, pager.shown + 1, pager.pages), style = SiteText.small)
            SiteButton(stringResource(R.string.story_next_page), { pager.turn(1) }, primary = false, small = true, enabled = pager.shown < pager.pages - 1)
        }
    }
}
