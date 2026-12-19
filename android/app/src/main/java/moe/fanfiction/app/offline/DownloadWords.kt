package moe.fanfiction.app.offline

import java.time.Instant
import java.time.ZoneId
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.story.readingMark
import moe.fanfiction.app.story.shortDay

fun downloadedOn(at: Long, zone: ZoneId = ZoneId.systemDefault()): String = shortDay(Instant.ofEpochMilli(at).toString(), zone)

fun downloadLine(story: StoryDetailDto, place: ReadingStateDto?): String {
    val size = if (story.isOneshot) "one-shot" else countOf(story.chapterCount, "chapter", "chapters")
    val mark = readingMark(place, story.chapterCount).replaceFirstChar { it.lowercase() }

    return listOf(size, mark).filter { it.isNotEmpty() }.joinToString(", ")
}

fun downloadButton(download: Download?, busy: Boolean, exporting: Boolean, canDownload: Boolean): String = when {
    busy -> "Downloading…"
    exporting -> "Exporting…"
    download == null -> "Download"
    download.changed && canDownload -> "Update"
    else -> "Downloaded"
}

fun lostWords(lost: Lost): String = when (lost.why) {
    LostWhy.TurnedOff -> "The writer of “${lost.title}” has turned downloads off, so it was removed from this phone."
    LostWhy.Gone -> "“${lost.title}” is no longer available, so your download was removed from this phone."
    LostWhy.LoggedOut -> "“${lost.title}” is for members only, so it was removed from this phone when you were logged out."
    LostWhy.WritersOwn -> "Only the writer of “${lost.title}” can download it, so it was removed from this phone when you were logged out."
}
