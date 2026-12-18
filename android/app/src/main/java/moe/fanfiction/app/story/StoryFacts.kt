package moe.fanfiction.app.story

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withLink
import androidx.compose.ui.unit.dp
import java.time.ZoneId
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.ui.Segment
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.segmentsOf

private const val SHORT_FACT = 3
private const val WARNINGS = "Warnings"

data class Word(val text: String, val path: String? = null)

data class Fact(val label: String, val words: List<Word>)

private fun listed(groups: List<List<Word>>): List<Word> =
    groups.flatMapIndexed { index, group -> if (index == 0) group else listOf(Word(", ")) + group }

private fun castFacts(story: StoryDetailDto): List<Fact> {
    val pairs = pairsOf(story.characters, story.pairings)

    fun paired(label: String, keep: (Pairing) -> Boolean) = Fact(
        label,
        listed(
            pairs.filter(keep).map { (val members, val kind) ->
                members.flatMapIndexed { index, member ->
                    val name = Word(markedName(member), "/characters/${member.id}")
                    if (index == 0) listOf(name) else listOf(Word(joinerOf(kind)), name)
                }
            },
        ),
    )

    return listOf(
        Fact("Characters", listed(unpaired(story.characters, pairs).map { listOf(Word(markedName(it), "/characters/${it.id}")) })),
        paired("Ships") { !it.side && it.kind == "romantic" },
        paired("Platonic") { !it.side && it.kind == "platonic" },
        paired("Other") { !it.side && it.kind != "romantic" && it.kind != "platonic" },
        paired("Side") { it.side },
    )
}

private fun seriesWords(story: StoryDetailDto): List<Word> = listed(
    story.series.map { (val id, val title, val position, val partCount) ->
        listOf(Word("Part $position of $partCount in "), Word(title, "/series/$id"))
    },
)

private fun captionWords(caption: String): List<Word> = segmentsOf(caption).map { segment ->
    when (segment) {
        is Segment.Words -> Word(segment.text)
        is Segment.Mention -> Word("@${segment.username}")
        is Segment.Link -> Word(segment.url, segment.url)
        is Segment.Gif -> Word(segment.url, segment.url)
    }
}

private fun countWords(story: StoryDetailDto): String = listOfNotNull(
    "read ${if (story.viewCount == 1) "once" else "${counted(story.viewCount)} times"}",
    "${counted(story.kudosCount)} kudos".takeIf { story.allowKudos },
    countOf(story.bookmarkCount, "bookmark", "bookmarks"),
).joinToString(", ")

private fun dateWords(story: StoryDetailDto, zone: ZoneId): String = listOf(
    "posted ${shortDay(story.publishedAt.orEmpty(), zone)}".takeIf { !story.publishedAt.isNullOrEmpty() },
    "updated ${shortDay(story.updatedAt, zone)}".takeIf { story.updatedAt.isNotEmpty() },
).filterNotNull().joinToString(", ")

fun storyFacts(story: StoryDetailDto, language: String, zone: ZoneId = ZoneId.systemDefault()): List<Fact> {
    val size = lengthLine(story.wordCount, story.chapterCount, story.status, story.isOneshot)
    val rest = listOf(
        Fact(WARNINGS, listOf(Word(story.warnings.joinToString(", ") { warningNames[it] ?: it }))),
        Fact("Genres", listed(story.genres.map { listOf(Word(it, Destination.Search(SearchRoute(genre = it)).path)) })),
        Fact("Tags", listed(story.tags.map { listOf(Word(it, Destination.Search(SearchRoute(tag = it)).path)) })),
        Fact("Size", listOf(Word(if (language.isEmpty()) size else "$size, in $language"))),
        Fact("Dates", listOf(Word(dateWords(story, zone)))),
        Fact("Readers", listOf(Word(countWords(story)))),
        Fact("Cover", captionWords(story.coverCaption)),
    )

    return (listOf(Fact("Series", seriesWords(story))) + castFacts(story) + rest).filter { fact -> fact.words.any { it.text.isNotEmpty() } }
}

@Composable
fun linked(words: List<Word>): AnnotatedString {
    val accent = Site.colours.accent

    return remember(words, accent) {
        val styles = TextLinkStyles(SpanStyle(color = accent, textDecoration = TextDecoration.Underline))

        buildAnnotatedString {
            for ((val text, val path) in words) {
                if (path == null) {
                    append(text)
                } else {
                    val address = if (path.startsWith("/")) "${BuildConfig.BASE_URL}$path" else path
                    withLink(LinkAnnotation.Url(address, styles)) { append(text) }
                }
            }
        }
    }
}

@Composable
fun StoryFacts(facts: List<Fact>) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        for (fact in facts) {
            FactRow(fact)
        }
    }
}

@Composable
private fun FactRow(fact: Fact) {
    (val label, val words) = fact
    (val ink, val muted, val stamp) = Site.colours
    var all by rememberSaveable(label) { mutableStateOf(false) }
    var cut by remember(words) { mutableStateOf(false) }

    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(label, style = SiteText.small, color = muted, modifier = Modifier.widthIn(min = 84.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = linked(words),
                style = SiteText.small,
                color = if (label == WARNINGS) stamp else ink,
                maxLines = if (all) Int.MAX_VALUE else SHORT_FACT,
                overflow = TextOverflow.Ellipsis,
                onTextLayout = { cut = it.hasVisualOverflow },
            )
            if (cut || all) {
                TextButton(if (all) "Show fewer" else "Show all", { all = !all })
            }
        }
    }
}
