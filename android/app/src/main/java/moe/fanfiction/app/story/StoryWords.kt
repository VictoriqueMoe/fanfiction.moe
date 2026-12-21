package moe.fanfiction.app.story

import java.time.Duration
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import java.util.Locale
import kotlin.math.ceil
import kotlin.math.roundToInt
import kotlin.math.roundToLong
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.CharacterDto
import moe.fanfiction.app.net.dto.PairingDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Counted
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

private const val WORDS_PER_MINUTE = 250
private val british = Locale.UK
private val shortDate = DateTimeFormatter.ofPattern("d MMM yyyy", british)

val warningNames = mapOf(
    "none_apply" to R.string.story_warning_none_apply,
    "choose_not_to_use" to R.string.story_warning_choose_not_to_use,
    "graphic_violence" to R.string.story_warning_graphic_violence,
    "major_character_death" to R.string.story_warning_major_character_death,
    "non_con" to R.string.story_warning_non_con,
    "underage" to R.string.story_warning_underage,
)

fun writerName(author: UserDto?): Words {
    val name = author?.displayName.orEmpty().ifEmpty { author?.username.orEmpty() }

    return if (name.isEmpty()) words(R.string.story_anonymous) else Said(name)
}

fun chapterTitle(number: Int, title: String): Words = if (title.isEmpty()) words(R.string.story_chapter_number, number) else Said(title)

fun chapterLabel(number: Int, title: String): Words = if (title.isEmpty()) words(R.string.story_chapter_number, number) else Said("$number. $title")

fun pageLabel(page: Int, pages: Int): Words = words(R.string.story_page_in_chapter, page, pages)

fun storyProgress(chapter: Int, chapters: Int, fractionRead: Float): Float =
    ((chapter - 1 + fractionRead) / maxOf(chapters, chapter) * 100).roundToInt() / 100f

fun lengthLine(words: Int, chapters: Int, status: String, oneshot: Boolean): Words {
    val counted = pluralWords(R.plurals.story_words, words)

    return when {
        oneshot -> words(R.string.story_length_oneshot, counted)
        status == "complete" -> words(R.string.story_length_finished, counted, chapters)
        else -> words(R.string.story_length_so_far, counted, Counted(R.plurals.story_chapters_so_far, chapters, "$chapters"))
    }
}

fun shortDay(iso: String, zone: ZoneId = ZoneId.systemDefault()): String = try {
    shortDate.format(Instant.parse(iso).atZone(zone))
} catch (_: DateTimeParseException) {
    ""
}

fun timeAgo(iso: String, now: Instant, zone: ZoneId = ZoneId.systemDefault()): Words {
    val then = try {
        Instant.parse(iso)
    } catch (_: DateTimeParseException) {
        return Said("")
    }
    val elapsed = Duration.between(then, now)
    val minutes = maxOf(1, (elapsed.toMillis() / 60_000.0).roundToLong())
    val hours = (elapsed.toMillis() / 3_600_000.0).roundToLong()
    val days = (elapsed.toMillis() / 86_400_000.0).roundToLong()

    return when {
        elapsed < Duration.ofHours(1) -> pluralWords(R.plurals.story_minutes_ago, minutes.toInt())
        elapsed < Duration.ofDays(1) -> pluralWords(R.plurals.story_hours_ago, hours.toInt())
        days == 1L -> words(R.string.story_yesterday)
        days < 7 -> pluralWords(R.plurals.story_days_ago, days.toInt())
        else -> Said(shortDate.format(then.atZone(zone)))
    }
}

fun chapterToRead(chapterNumber: Int, readThrough: Int, chapterCount: Int): Int {
    val next = if (chapterNumber > readThrough) chapterNumber else readThrough + 1

    return maxOf(1, minOf(next, chapterCount))
}

fun minutesLeft(words: Int, fractionRead: Float): Words {
    val minutes = ceil(words * (1 - fractionRead) / WORDS_PER_MINUTE).toInt()

    return if (minutes <= 0) words(R.string.story_end_of_chapter) else Counted(R.plurals.story_minutes_left, minutes, "$minutes")
}

fun joinerOf(kind: String): Words = when (kind) {
    "romantic" -> words(R.string.story_joiner_romantic)
    "platonic" -> words(R.string.story_joiner_platonic)
    else -> words(R.string.story_joiner_other)
}

data class Pairing(val members: List<CharacterDto>, val kind: String, val side: Boolean) {
    val names: Words = Joined(members.flatMapIndexed { index, member -> if (index == 0) listOf(Said(member.name)) else listOf(joinerOf(kind), Said(member.name)) }, "")
}

fun pairsOf(characters: List<CharacterDto>, pairings: List<PairingDto>): List<Pairing> {
    val byId = characters.associateBy { it.id }

    return pairings
        .map { (val kind, val side, val characterIds) -> Pairing(characterIds.mapNotNull { byId[it] }, kind, side) }
        .filter { it.members.size > 1 }
}

fun unpaired(characters: List<CharacterDto>, pairs: List<Pairing>): List<CharacterDto> {
    val paired = pairs.flatMap { it.members }.map { it.id }.toSet()

    return characters.filter { it.id !in paired }
}

fun readingMark(reading: ReadingStateDto?, chapterCount: Int): Words = when {
    reading == null || reading.chapterNumber == 0 -> Said("")
    chapterCount > 0 && reading.readThrough >= chapterCount -> words(R.string.story_mark_read)
    chapterCount < 2 -> words(R.string.story_mark_started)
    else -> words(R.string.story_mark_up_to, chapterToRead(reading.chapterNumber, reading.readThrough, chapterCount))
}
