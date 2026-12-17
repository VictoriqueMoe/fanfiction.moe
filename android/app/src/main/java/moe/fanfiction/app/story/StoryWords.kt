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
import moe.fanfiction.app.net.dto.ReadingStateDto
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

fun writerName(author: UserDto?): String =
    author?.displayName.orEmpty().ifEmpty { author?.username.orEmpty() }.ifEmpty { "Anonymous" }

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

fun joinerOf(kind: String): String = when (kind) {
    "romantic" -> " × "
    "platonic" -> " & "
    else -> " + "
}

data class Pairing(val members: List<CharacterDto>, val kind: String, val side: Boolean) {
    val names: String = members.joinToString(joinerOf(kind)) { it.name }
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

fun castLines(characters: List<CharacterDto>, pairings: List<PairingDto>): List<CastLine> {
    val pairs = pairsOf(characters, pairings)

    fun named(label: String, keep: (Pairing) -> Boolean) = CastLine(label, pairs.filter(keep).joinToString(", ") { it.names })

    return listOf(
        CastLine("Characters", unpaired(characters, pairs).joinToString(", ") { it.name }),
        named("Ships") { !it.side && it.kind == "romantic" },
        named("Platonic") { !it.side && it.kind == "platonic" },
        named("Other") { !it.side && it.kind != "romantic" && it.kind != "platonic" },
        named("Side") { it.side },
    ).filter { it.names.isNotEmpty() }
}

fun readingMark(reading: ReadingStateDto?, chapterCount: Int): String = when {
    reading == null || reading.chapterNumber == 0 -> ""
    chapterCount > 0 && reading.readThrough >= chapterCount -> "Read"
    chapterCount < 2 -> "Started"
    else -> "up to ch. ${chapterToRead(reading.chapterNumber, reading.readThrough, chapterCount)}"
}
