package moe.fanfiction.app.story

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import java.time.Instant
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.net.dto.CharacterDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.offline.DownloadedMark
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.ui.Polaroid
import moe.fanfiction.app.ui.RatingStamp
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.plainText
import moe.fanfiction.app.ui.ruledPaper
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val NO_WARNINGS = "none_apply"
private const val FEW_CHIPS = 3
private const val SHORT_SUMMARY = 3
private val pitch = 24.sp
private val chipShape = RoundedCornerShape(10.dp)
private val tilts = listOf(-0.6f, 0.5f, -0.3f, 0.7f, -0.5f, 0.3f)

val LocalShortCards = staticCompositionLocalOf { false }

@Composable
fun StoryCard(story: StoryDto, now: Instant, position: Int, onOpen: (Destination) -> Unit, modifier: Modifier = Modifier) {
    val short = LocalShortCards.current
    (val muted, val stamp) = Site.colours
    val line = SiteText.small.copy(lineHeight = pitch)
    val summary = remember(story.summary) { plainText(story.summary, BuildConfig.BASE_URL) }
    val warnings = story.warnings.filter { it != NO_WARNINGS }.map { warning -> warningNames[warning]?.let { stringResource(it) } ?: warning }.joinToString(", ")
    val between = stringResource(R.string.story_fandoms_between)

    Column(
        modifier = modifier
            .rotate(if (short) 0f else tilts[position % tilts.size])
            .fillMaxWidth()
            .ruledPaper(margin = 27.dp.takeIf { !short }, lines = pitch, linesFrom = 10.dp)
            .clickable { onOpen(Destination.Story(story.id)) }
            .padding(start = if (short) 14.dp else 38.dp, end = 12.dp, top = 10.dp, bottom = 10.dp),
    ) {
        if (story.id in LocalDownloaded.current) {
            Box(Modifier.height(with(LocalDensity.current) { pitch.toDp() }), contentAlignment = Alignment.CenterStart) {
                DownloadedMark()
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Column(Modifier.weight(1f)) {
                Text(
                    text = story.categories.joinToString(between) { it.name }.ifEmpty { stringResource(R.string.story_no_fandom) },
                    style = SiteText.hand.copy(lineHeight = pitch),
                    color = muted,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(story.title, style = SiteText.body.copy(lineHeight = pitch, fontWeight = FontWeight.Bold), maxLines = 2, overflow = TextOverflow.Ellipsis)
                Text(textOf(writtenBy(story)), style = line)
            }
            CoverAndRating(story, short)
        }
        if (story.status == "draft") {
            Stamp(stringResource(R.string.story_draft_stamp))
        }
        CastChips(story, onOpen)
        if (warnings.isNotEmpty()) {
            Text(warnings, style = line, color = stamp)
        }
        if (summary.isNotEmpty()) {
            Summary(summary)
        }
        if (story.genres.isNotEmpty()) {
            Text(story.genres.joinToString(", "), style = line, color = muted)
        }
        FlowRow(
            horizontalArrangement = Arrangement.SpaceBetween,
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth().padding(top = 2.dp),
        ) {
            Text(textOf(lengthLine(story.wordCount, story.chapterCount, story.status, story.isOneshot)), style = SiteText.hand, color = muted)
            Stamp(textOf(readingMark(story.viewerReading, story.chapterCount)).ifEmpty { textOf(timeAgo(story.updatedAt, now)) })
        }
    }
}

private fun writtenBy(story: StoryDto): Words {
    val name = words(R.string.story_by_writer, writerName(story.author))

    return if (story.anonymous && story.author != null) words(R.string.story_posted_anonymously, name) else name
}

@Composable
private fun CoverAndRating(story: StoryDto, short: Boolean) {
    val address = story.coverThumbnailUrl ?: story.coverImageUrl
    var cover by remember(address) { mutableStateOf(address) }
    val shown = cover.takeIf { !short }

    if (shown == null) {
        RatingStamp(story.rating)
        return
    }

    Box {
        Polaroid(shown, 62.dp, Modifier.padding(start = 18.dp, bottom = 8.dp), onFailed = { cover = null })
        RatingStamp(story.rating, Modifier.align(Alignment.BottomStart))
    }
}

@Composable
private fun CastChips(story: StoryDto, onOpen: (Destination) -> Unit) {
    var all by rememberSaveable(story.id) { mutableStateOf(false) }
    val pairs = remember(story) { pairsOf(story.characters, story.pairings).sortedBy { it.side } }
    val alone = remember(story) { unpaired(story.characters, pairs) }
    val count = pairs.size + alone.size

    if (count == 0) {
        return
    }

    val room = if (all) count else FEW_CHIPS

    FlowRow(
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = Modifier.padding(vertical = 6.dp),
    ) {
        for (pair in pairs.take(room)) {
            CastChip(textOf(if (pair.side) words(R.string.story_side_pairing, pair.names) else pair.names), main = !pair.side && pair.kind == "romantic") {
                onOpen(destinationOf("/characters/${pair.members.first().id}"))
            }
        }
        for (character in alone.take(maxOf(0, room - pairs.size))) {
            CastChip(textOf(markedName(character)), main = false) { onOpen(destinationOf("/characters/${character.id}")) }
        }
        if (count > FEW_CHIPS) {
            Text(
                text = if (all) stringResource(R.string.story_show_fewer) else stringResource(R.string.story_more_chips, count - FEW_CHIPS),
                style = SiteText.small,
                color = Site.colours.accent,
                textDecoration = TextDecoration.Underline,
                modifier = Modifier.clip(chipShape).clickable(role = Role.Button) { all = !all }.padding(horizontal = 8.dp, vertical = 7.dp),
            )
        }
    }
}

fun markedName(character: CharacterDto): Words = when {
    character.fanMade -> words(R.string.story_name_fan_made, character.name)
    character.isOriginal -> words(R.string.story_name_original, character.name)
    else -> Said(character.name)
}

@Composable
private fun CastChip(text: String, main: Boolean, onClick: () -> Unit) {
    (val paper, val accent, val rule, val radish, val ratingGeneral) = Site.colours

    Text(
        text = text,
        style = SiteText.small,
        color = if (main) accent else ratingGeneral,
        modifier = Modifier
            .inkBorder(chipShape, if (main) accent else rule, 1.dp)
            .clip(chipShape)
            .background(if (main) radish else paper)
            .clickable(onClick = onClick)
            .padding(horizontal = 10.dp, vertical = 6.dp),
    )
}

@Composable
private fun Summary(text: String) {
    var whole by rememberSaveable(text) { mutableStateOf(false) }
    var cut by remember(text) { mutableStateOf(false) }

    Text(
        text = text,
        style = SiteText.small.copy(lineHeight = pitch),
        maxLines = if (whole) Int.MAX_VALUE else SHORT_SUMMARY,
        overflow = TextOverflow.Ellipsis,
        onTextLayout = { cut = it.hasVisualOverflow },
    )
    if (cut || whole) {
        TextButton(stringResource(if (whole) R.string.story_show_less else R.string.story_full_summary), { whole = !whole })
    }
}
