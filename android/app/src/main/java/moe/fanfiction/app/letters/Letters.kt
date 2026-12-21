package moe.fanfiction.app.letters

import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import java.util.Locale
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.LetterDto
import moe.fanfiction.app.net.dto.RoomDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val LETTERS_PAGE = 40
private val clock = DateTimeFormatter.ofPattern("HH:mm", Locale.UK)

data class Thread(
    val letters: List<LetterDto> = emptyList(),
    val hasEarlier: Boolean = false,
    val loading: Boolean = false,
    val problem: Throwable? = null,
    val stale: Boolean = false,
)

fun otherMember(room: RoomDto, viewerId: String): UserDto? = room.members.firstOrNull { it.id != viewerId }

fun roomName(room: RoomDto, viewerId: String): Words = otherMember(room, viewerId)?.let(::writerName) ?: words(R.string.letters_member_who_left)

fun roomDate(room: RoomDto, zone: ZoneId = ZoneId.systemDefault()): Words =
    if (room.lastMessageAt.isEmpty()) words(R.string.letters_no_letters_yet) else Said(shortDay(room.lastMessageAt, zone))

fun instantOf(iso: String): Instant? = try {
    Instant.parse(iso)
} catch (_: DateTimeParseException) {
    null
}

fun seenByOther(room: RoomDto, letter: LetterDto): Boolean {
    val read = instantOf(room.otherReadAt) ?: return false
    val sent = instantOf(letter.createdAt) ?: return false

    return !read.isBefore(sent)
}

fun earlierThan(oldest: LetterDto): String = "${oldest.createdAt}|${oldest.id}"

fun withLetter(letters: List<LetterDto>, arrived: LetterDto): List<LetterDto> {
    val same = letters.indexOfFirst { it.id == arrived.id || (arrived.clientNonce.isNotEmpty() && it.clientNonce == arrived.clientNonce) }

    return if (same < 0) letters + arrived else letters.toMutableList().also { it[same] = arrived }
}

fun withEarlier(letters: List<LetterDto>, earlier: List<LetterDto>): List<LetterDto> = earlier.filter { old -> letters.none { it.id == old.id } } + letters

fun letterTime(letter: LetterDto, zone: ZoneId = ZoneId.systemDefault()): String = instantOf(letter.createdAt)?.let { clock.format(it.atZone(zone)) }.orEmpty()

fun letterDay(letter: LetterDto, zone: ZoneId = ZoneId.systemDefault()): LocalDate? = instantOf(letter.createdAt)?.atZone(zone)?.toLocalDate()

fun startsDay(letters: List<LetterDto>, index: Int, zone: ZoneId = ZoneId.systemDefault()): Boolean =
    index == 0 || letterDay(letters[index], zone) != letterDay(letters[index - 1], zone)

fun letterFoot(room: RoomDto, letters: List<LetterDto>, letter: LetterDto, viewerId: String, zone: ZoneId = ZoneId.systemDefault()): Words {
    val newestMine = letters.lastOrNull { it.sender.id == viewerId }
    val seen = letter.id == newestMine?.id && seenByOther(room, letter)
    val time = letterTime(letter, zone)

    return Joined(
        listOfNotNull(
            Said(time).takeIf { time.isNotEmpty() },
            words(R.string.letters_edited).takeIf { letter.editedAt.isNotEmpty() },
            words(R.string.letters_seen).takeIf { seen },
        ),
        ", ",
    )
}
