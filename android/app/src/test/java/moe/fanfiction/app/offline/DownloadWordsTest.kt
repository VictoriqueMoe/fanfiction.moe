package moe.fanfiction.app.offline

import java.time.LocalDate
import java.time.ZoneOffset
import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Test

class DownloadWordsTest {
    private val story = StoryDetailDto(id = "a", title = "A", chapterCount = 12)

    private fun download(changed: Boolean) = Download(story, notice = "", bytes = 0, downloadedAt = 0, changed = changed)

    @Test
    fun `a download is dated by the day it was made`() {
        assertEquals("19 Dec 2026", downloadedOn(1_797_638_400_000, ZoneOffset.UTC))
    }

    @Test
    fun `a downloaded story says how long it is and how far the reader is`() {
        val twelve = pluralWords(R.plurals.chapters, 12)

        assertEquals(Joined(listOf(twelve), ", "), downloadLine(story, null))
        assertEquals(Joined(listOf(twelve, words(R.string.story_mark_up_to, 5)), ", "), downloadLine(story, ReadingStateDto(5, 4)))
        assertEquals(Joined(listOf(twelve, words(R.string.offline_mark_read)), ", "), downloadLine(story, ReadingStateDto(12, 12)))
        assertEquals(
            Joined(listOf(words(R.string.offline_oneshot), words(R.string.offline_mark_started)), ", "),
            downloadLine(story.copy(isOneshot = true, chapterCount = 1), ReadingStateDto(1, 0)),
        )
        assertEquals(Joined(listOf(pluralWords(R.plurals.chapters, 1)), ", "), downloadLine(story.copy(chapterCount = 1), null))
        assertEquals("12 chapters", english(downloadLine(story, null)))
        assertEquals("12 chapters, up to ch. 5", english(downloadLine(story, ReadingStateDto(5, 4))))
        assertEquals("12 chapters, read", english(downloadLine(story, ReadingStateDto(12, 12))))
        assertEquals("one-shot, started", english(downloadLine(story.copy(isOneshot = true, chapterCount = 1), ReadingStateDto(1, 0))))
        assertEquals("1 chapter", english(downloadLine(story.copy(chapterCount = 1), null)))
    }

    @Test
    fun `the download button says what pressing it does or what is happening`() {
        assertEquals(words(R.string.offline_download), downloadButton(null, busy = false, exporting = false, canDownload = true))
        assertEquals(words(R.string.offline_downloading), downloadButton(null, busy = true, exporting = false, canDownload = true))
        assertEquals(words(R.string.offline_exporting), downloadButton(null, busy = false, exporting = true, canDownload = true))
        assertEquals(words(R.string.offline_downloaded), downloadButton(download(changed = false), busy = false, exporting = false, canDownload = true))
        assertEquals(words(R.string.offline_update), downloadButton(download(changed = true), busy = false, exporting = false, canDownload = true))
        assertEquals(words(R.string.offline_downloaded), downloadButton(download(changed = true), busy = false, exporting = false, canDownload = false))
        assertEquals(words(R.string.offline_downloading), downloadButton(download(changed = true), busy = true, exporting = false, canDownload = true))
        assertEquals(words(R.string.offline_exporting), downloadButton(download(changed = true), busy = false, exporting = true, canDownload = true))
        assertEquals("Download", english(downloadButton(null, busy = false, exporting = false, canDownload = true)))
        assertEquals("Downloading…", english(downloadButton(null, busy = true, exporting = false, canDownload = true)))
        assertEquals("Exporting…", english(downloadButton(null, busy = false, exporting = true, canDownload = true)))
        assertEquals("Downloaded", english(downloadButton(download(changed = false), busy = false, exporting = false, canDownload = true)))
        assertEquals("Update", english(downloadButton(download(changed = true), busy = false, exporting = false, canDownload = true)))
    }

    @Test
    fun `an exported file is named after the site, the story and the day, like the site's own downloads`() {
        val day = LocalDate.of(2026, 12, 20)

        assertEquals("fanfiction.moe - The Wish - 2026-12-20.epub", exportName("fanfiction.moe", "The Wish", day, ExportFormat.Epub))
        assertEquals("fanfiction.moe - The Wish - 2026-12-20.html", exportName("fanfiction.moe", "The Wish", day, ExportFormat.Html))
        assertEquals("Site - What- A-B - 2026-12-20.epub", exportName("Site", "What?   A/B\n", day, ExportFormat.Epub))
        assertEquals("The Wish - 2026-12-20.epub", exportName("", "The Wish", day, ExportFormat.Epub))
        assertEquals("fanfiction.moe - backup - 2026-12-20.zip", backupName("fanfiction.moe", day))
    }

    @Test
    fun `a removed download says why it went`() {
        assertEquals(words(R.string.offline_lost_turned_off, "A"), lostWords(Lost("a", "A", LostWhy.TurnedOff)))
        assertEquals(words(R.string.offline_lost_gone, "A"), lostWords(Lost("a", "A", LostWhy.Gone)))
        assertEquals(words(R.string.offline_lost_logged_out, "A"), lostWords(Lost("a", "A", LostWhy.LoggedOut)))
        assertEquals(words(R.string.offline_lost_writers_own, "A"), lostWords(Lost("a", "A", LostWhy.WritersOwn)))
        assertEquals("“A” is no longer available, so your download was removed from this phone.", english(lostWords(Lost("a", "A", LostWhy.Gone))))
    }
}
