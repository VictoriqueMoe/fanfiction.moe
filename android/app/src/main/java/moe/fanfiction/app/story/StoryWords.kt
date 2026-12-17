package moe.fanfiction.app.story

import java.text.NumberFormat
import java.time.Duration
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import java.util.Locale
import kotlin.math.ceil
import kotlin.math.roundToLong
import moe.fanfiction.app.net.dto.CharacterDto
import moe.fanfiction.app.net.dto.PairingDto
import moe.fanfiction.app.net.dto.UserDto

private const val WORDS_PER_MINUTE = 250
private val british = Locale.UK
private val shortDate = DateTimeFormatter.ofPattern("d MMM yyyy", british)

val warningNames = mapOf(
    "none_apply" to "No archive warnings apply",
    "choose_not_to_use" to "Creator chose not to use archive warnings",
    "graphic_violence" to "Graphic depictions of violence",
    "major_character_death" to "Major character death",
    "non_con" to "Rape or non-con",
    "underage" to "Underage sex",
)

data class CastLine(val label: String, val names: String)

fun writerName(author: UserDto?): String = when {
    author == null -> "Anonymous"
    author.displayName.isEmpty() -> author.username
    else -> author.displayName
}

fun chapterTitle(number: Int, title: String): String = title.ifEmpty { "Chapter $number" }

fun lengthLine(words: Int, chapters: Int, status: String, oneshot: Boolean): String {
    val counted = "${NumberFormat.getIntegerInstance(british).format(words)} words"

    return when {
        oneshot -> "$counted, one-shot"
        status == "complete" -> "$counted, finished in $chapters"
        chapters == 1 -> "$counted, 1 chapter so far"
        else -> "$counted, $chapters chapters so far"
    }
}

fun timeAgo(iso: String, now: Instant, zone: ZoneId = ZoneId.systemDefault()): String {
    val then = try {
        Instant.parse(iso)
    } catch (_: DateTimeParseException) {
        return ""
    }
    val elapsed = Duration.between(then, now)
    val minutes = maxOf(1, (elapsed.toMillis() / 60_000.0).roundToLong())
    val hours = (elapsed.toMillis() / 3_600_000.0).roundToLong()
    val days = (elapsed.toMillis() / 86_400_000.0).roundToLong()

    return when {
        elapsed < Duration.ofHours(1) -> if (minutes == 1L) "a minute ago" else "$minutes minutes ago"
        elapsed < Duration.ofDays(1) -> if (hours == 1L) "an hour ago" else "$hours hours ago"
        days == 1L -> "yesterday"
        days < 7 -> "$days days ago"
        else -> shortDate.format(then.atZone(zone))
    }
}

fun chapterToRead(chapterNumber: Int, readThrough: Int, chapterCount: Int): Int {
    val next = if (chapterNumber > readThrough) chapterNumber else readThrough + 1

    return maxOf(1, minOf(next, chapterCount))
}

fun minutesLeft(words: Int, fractionRead: Float): String {
    val minutes = ceil(words * (1 - fractionRead) / WORDS_PER_MINUTE).toInt()

    return when {
        minutes <= 0 -> "the end of this chapter"
        minutes == 1 -> "about a minute left in this chapter"
        else -> "about $minutes minutes left in this chapter"
    }
}

fun castLines(characters: List<CharacterDto>, pairings: List<PairingDto>): List<CastLine> {
    val byId = characters.associateBy { it.id }
    val paired = mutableSetOf<String>()
    val groups = pairings.mapNotNull { pairing ->
        val members = pairing.characterIds.mapNotNull { byId[it] }

        if (members.size < 2) {
            return@mapNotNull null
        }

        paired += members.map { it.id }

        val joiner = when (pairing.kind) {
            "romantic" -> " × "
            "platonic" -> " & "
            else -> " + "
        }

        pairing to members.joinToString(joiner) { it.name }
    }
    val alone = characters.filter { it.id !in paired }.map { it.name }

    fun named(keep: (PairingDto) -> Boolean) = groups.filter { keep(it.first) }.map { it.second }

    return listOf(
        "Characters" to alone,
        "Ships" to named { !it.side && it.kind == "romantic" },
        "Platonic" to named { !it.side && it.kind == "platonic" },
        "Other" to named { !it.side && it.kind != "romantic" && it.kind != "platonic" },
        "Side" to named { it.side },
    ).filter { it.second.isNotEmpty() }.map { CastLine(it.first, it.second.joinToString(", ")) }
}
