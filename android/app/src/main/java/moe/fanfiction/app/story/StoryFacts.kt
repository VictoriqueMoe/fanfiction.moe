package moe.fanfiction.app.story

import androidx.annotation.StringRes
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
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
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
import moe.fanfiction.app.R
import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Segment
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.segmentsOf
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val SHORT_FACT = 3

data class Word(val text: Words, val path: String? = null) {
    constructor(text: String, path: String? = null) : this(Said(text), path)
}

data class Fact(@StringRes val label: Int, val words: List<Word>)

private fun listed(groups: List<List<Word>>): List<Word> =
    groups.flatMapIndexed { index, group -> if (index == 0) group else listOf(Word(", ")) + group }

private fun saysNothing(text: Words): Boolean = text == Said("") || (text is Joined && text.parts.all(::saysNothing))

private fun castFacts(story: StoryDetailDto): List<Fact> {
    val pairs = pairsOf(story.characters, story.pairings)

    fun paired(@StringRes label: Int, keep: (Pairing) -> Boolean) = Fact(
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
        Fact(R.string.story_fact_characters, listed(unpaired(story.characters, pairs).map { listOf(Word(markedName(it), "/characters/${it.id}")) })),
        paired(R.string.story_fact_ships) { !it.side && it.kind == "romantic" },
        paired(R.string.story_fact_platonic) { !it.side && it.kind == "platonic" },
        paired(R.string.story_fact_other) { !it.side && it.kind != "romantic" && it.kind != "platonic" },
        paired(R.string.story_fact_side) { it.side },
    )
}

private fun seriesWords(story: StoryDetailDto): List<Word> = listed(
    story.series.map { (val id, val title, val position, val partCount) ->
        listOf(Word(words(R.string.story_series_part, position, partCount)), Word(title, "/series/$id"))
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

private fun countWords(story: StoryDetailDto): Words = Joined(
    listOfNotNull(
        pluralWords(R.plurals.story_read_times, story.viewCount),
        words(R.string.story_kudos_count, counted(story.kudosCount)).takeIf { story.allowKudos },
        pluralWords(R.plurals.story_bookmarks, story.bookmarkCount),
    ),
    ", ",
)

private fun dateWords(story: StoryDetailDto, zone: ZoneId): Words = Joined(
    listOfNotNull(
        words(R.string.story_posted_on, shortDay(story.publishedAt.orEmpty(), zone)).takeIf { !story.publishedAt.isNullOrEmpty() },
        words(R.string.story_updated_on, shortDay(story.updatedAt, zone)).takeIf { story.updatedAt.isNotEmpty() },
    ),
    ", ",
)

fun storyFacts(story: StoryDetailDto, language: String, zone: ZoneId = ZoneId.systemDefault()): List<Fact> {
    val size = lengthLine(story.wordCount, story.chapterCount, story.status, story.isOneshot)
    val rest = listOf(
        Fact(R.string.story_fact_warnings, listOf(Word(Joined(story.warnings.map { warning -> warningNames[warning]?.let { words(it) } ?: Said(warning) }, ", ")))),
        Fact(R.string.story_fact_genres, listed(story.genres.map { listOf(Word(it, Destination.Search(SearchRoute(genre = it)).path)) })),
        Fact(R.string.story_fact_tags, listed(story.tags.map { listOf(Word(it, Destination.Search(SearchRoute(tag = it)).path)) })),
        Fact(R.string.story_fact_size, listOf(Word(if (language.isEmpty()) size else words(R.string.story_size_in_language, size, language)))),
        Fact(R.string.story_fact_dates, listOf(Word(dateWords(story, zone)))),
        Fact(R.string.story_fact_readers, listOf(Word(countWords(story)))),
        Fact(R.string.story_fact_cover, captionWords(story.coverCaption)),
    )

    return (listOf(Fact(R.string.story_fact_series, seriesWords(story))) + castFacts(story) + rest).filter { fact -> fact.words.any { !saysNothing(it.text) } }
}

@Composable
fun linked(words: List<Word>): AnnotatedString {
    val accent = Site.colours.accent
    val resources = LocalResources.current

    return remember(words, accent, resources) {
        val styles = TextLinkStyles(SpanStyle(color = accent, textDecoration = TextDecoration.Underline))

        buildAnnotatedString {
            for ((val text, val path) in words) {
                if (path == null) {
                    append(resources.textOf(text))
                } else {
                    val address = if (path.startsWith("/")) "${BuildConfig.BASE_URL}$path" else path
                    withLink(LinkAnnotation.Url(address, styles)) { append(resources.textOf(text)) }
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
        Text(stringResource(label), style = SiteText.small, color = muted, modifier = Modifier.widthIn(min = 84.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = linked(words),
                style = SiteText.small,
                color = if (label == R.string.story_fact_warnings) stamp else ink,
                maxLines = if (all) Int.MAX_VALUE else SHORT_FACT,
                overflow = TextOverflow.Ellipsis,
                onTextLayout = { cut = it.hasVisualOverflow },
            )
            if (cut || all) {
                TextButton(stringResource(if (all) R.string.story_show_fewer else R.string.story_show_all), { all = !all })
            }
        }
    }
}
