package moe.fanfiction.app.offline

import java.time.Instant
import java.time.ZoneId
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.story.readingMark
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

fun downloadedOn(at: Long, zone: ZoneId = ZoneId.systemDefault()): String = shortDay(Instant.ofEpochMilli(at).toString(), zone)

fun downloadLine(story: StoryDetailDto, place: ReadingStateDto?): Words {
    val size = if (story.isOneshot) words(R.string.offline_oneshot) else pluralWords(R.plurals.chapters, story.chapterCount)
    val mark = when (val read = readingMark(place, story.chapterCount)) {
        words(R.string.story_mark_read) -> words(R.string.offline_mark_read)
        words(R.string.story_mark_started) -> words(R.string.offline_mark_started)
        else -> read
    }

    return Joined(listOf(size, mark).filter { it != Said("") }, ", ")
}

fun downloadButton(download: Download?, busy: Boolean, exporting: Boolean, canDownload: Boolean): Words = when {
    busy -> words(R.string.offline_downloading)
    exporting -> words(R.string.offline_exporting)
    download == null -> words(R.string.offline_download)
    download.changed && canDownload -> words(R.string.offline_update)
    else -> words(R.string.offline_downloaded)
}

fun lostWords(lost: Lost): Words = when (lost.why) {
    LostWhy.TurnedOff -> words(R.string.offline_lost_turned_off, lost.title)
    LostWhy.Gone -> words(R.string.offline_lost_gone, lost.title)
    LostWhy.LoggedOut -> words(R.string.offline_lost_logged_out, lost.title)
    LostWhy.WritersOwn -> words(R.string.offline_lost_writers_own, lost.title)
}
