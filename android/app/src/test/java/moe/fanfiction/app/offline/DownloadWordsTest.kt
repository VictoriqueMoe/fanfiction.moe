package moe.fanfiction.app.offline

import java.time.LocalDate
import java.time.ZoneOffset
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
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
        assertEquals("12 chapters", downloadLine(story, null))
        assertEquals("12 chapters, up to ch. 5", downloadLine(story, ReadingStateDto(5, 4)))
        assertEquals("12 chapters, read", downloadLine(story, ReadingStateDto(12, 12)))
        assertEquals("one-shot, started", downloadLine(story.copy(isOneshot = true, chapterCount = 1), ReadingStateDto(1, 0)))
        assertEquals("1 chapter", downloadLine(story.copy(chapterCount = 1), null))
    }

    @Test
    fun `the download button says what pressing it does or what is happening`() {
        assertEquals("Download", downloadButton(null, busy = false, exporting = false, canDownload = true))
        assertEquals("Downloading…", downloadButton(null, busy = true, exporting = false, canDownload = true))
        assertEquals("Exporting…", downloadButton(null, busy = false, exporting = true, canDownload = true))
        assertEquals("Downloaded", downloadButton(download(changed = false), busy = false, exporting = false, canDownload = true))
        assertEquals("Update", downloadButton(download(changed = true), busy = false, exporting = false, canDownload = true))
        assertEquals("Downloaded", downloadButton(download(changed = true), busy = false, exporting = false, canDownload = false))
        assertEquals("Downloading…", downloadButton(download(changed = true), busy = true, exporting = false, canDownload = true))
        assertEquals("Exporting…", downloadButton(download(changed = true), busy = false, exporting = true, canDownload = true))
    }

    @Test
    fun `an exported file is named after the site, the story and the day, like the site's own downloads`() {
        val day = LocalDate.of(2026, 12, 20)

        assertEquals("fanfiction.moe - The Wish - 2026-12-20.epub", exportName("fanfiction.moe", "The Wish", day, ExportFormat.Epub))
        assertEquals("fanfiction.moe - The Wish - 2026-12-20.html", exportName("fanfiction.moe", "The Wish", day, ExportFormat.Html))
        assertEquals("Site - What- A-B - 2026-12-20.epub", exportName("Site", "What?   A/B\n", day, ExportFormat.Epub))
        assertEquals("The Wish - 2026-12-20.epub", exportName("", "The Wish", day, ExportFormat.Epub))
    }

    @Test
    fun `a removed download says why it went`() {
        assertEquals(
            "The writer of “A” has turned downloads off, so it was removed from this phone.",
            lostWords(Lost("a", "A", LostWhy.TurnedOff)),
        )
        assertEquals("“A” is no longer available, so your download was removed from this phone.", lostWords(Lost("a", "A", LostWhy.Gone)))
        assertEquals(
            "“A” is for members only, so it was removed from this phone when you were logged out.",
            lostWords(Lost("a", "A", LostWhy.LoggedOut)),
        )
        assertEquals(
            "Only the writer of “A” can download it, so it was removed from this phone when you were logged out.",
            lostWords(Lost("a", "A", LostWhy.WritersOwn)),
        )
    }
}
