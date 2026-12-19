package moe.fanfiction.app.offline

import android.content.ContentResolver
import android.database.Cursor
import android.net.Uri
import android.provider.DocumentsContract
import io.mockk.coEvery
import io.mockk.coJustRun
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import io.mockk.verify
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.time.Clock
import java.time.Instant
import java.time.ZoneOffset
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.account.LastMember
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.DownloadApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.net.siteJson
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.After
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import retrofit2.HttpException
import retrofit2.Response

private const val EDITED = "2026-12-01T10:20:30Z"
private const val NOW = 1_800_000_000_000

class DownloadRepositoryTest {
    @get:Rule
    val folder = TemporaryFolder()

    private val api = mockk<DownloadApi>()
    private val stories = mockk<StoryApi>()
    private val member = mockk<LastMember>()
    private val places = mockk<ReadingPlaces>()
    private val resolver = mockk<ContentResolver>()
    private val target = mockk<Uri>()
    private val size = mockk<Cursor>(relaxed = true)
    private val dao = FakeOfflineDao()
    private val story = StoryDetailDto(
        id = "a",
        title = "A",
        author = UserDto(id = "w", username = "writer"),
        editedAt = EDITED,
        visibility = "public",
        allowDownload = true,
        chapters = listOf(ChapterSummaryDto("c1", 1, "One", wordCount = 10), ChapterSummaryDto("c2", 2, "", wordCount = 20)),
        chapterCount = 2,
    )
    private lateinit var root: File
    private lateinit var exports: File
    private lateinit var downloads: DownloadRepository

    private fun holding(bytes: Long?) {
        every { size.moveToFirst() } returns true
        every { size.isNull(0) } returns (bytes == null)
        every { size.getLong(0) } returns (bytes ?: 0)
    }

    private fun epub(modified: String = EDITED, chapters: Int = 2): ByteArray {
        val pages = (1..chapters).associate { "OEBPS/chapter-$it.xhtml" to pageOf("<h2>${chapterHeading(listOf("One", ""), it - 1)}</h2><p>Text $it</p>") }
        val file = epubOf(folder.newFile(), mapOf("OEBPS/content.opf" to packageOf(modified), "OEBPS/pictures/p.webp" to "picture") + pages)

        return file.readBytes()
    }

    private suspend fun kept(changed: Boolean = false, visibility: String = "public", id: String = "a") {
        dao.save(DownloadRow(id, siteJson.encodeToString(story.copy(id = id, visibility = visibility)), EDITED, visibility, NOTICE, "1", 9, NOW, changed))
    }

    @Before
    fun setUp() {
        root = folder.newFolder("downloads")
        exports = folder.newFolder("exports")
        downloads = DownloadRepository(
            api, stories, SiteCalls(mockk(), CurrentAccount()), dao, DownloadFolder(root, exports), member, places, Clock.fixed(Instant.ofEpochMilli(NOW), ZoneOffset.UTC), resolver,
        )
        every { resolver.query(target, any(), null, null, null) } returns size
        every { member.id() } returns "m"
        coJustRun { places.learned(any(), any(), any()) }
        coEvery { places.kept(any()) } returns null
        coEvery { api.story("a", "epub") } answers { epub().toResponseBody() }
        coEvery { api.picture(any()) } throws IOException()
        coEvery { stories.story("a") } returns story
        mockkStatic(DocumentsContract::class)
        every { DocumentsContract.deleteDocument(any(), any()) } returns true
    }

    @After
    fun tearDown() {
        unmockkStatic(DocumentsContract::class)
    }

    @Test
    fun `a story is downloaded into its own folder and listed`() = runTest {
        assertTrue(downloads.download("a", story).isSuccess)

        val row = dao.rows.value.single()
        val home = File(root, "a/$NOW")

        assertEquals(EDITED, row.editedAt)
        assertEquals(NOTICE, row.notice)
        assertEquals("public", row.visibility)
        assertEquals(setOf("chapter-1.xhtml", "chapter-2.xhtml", "pictures"), home.list().orEmpty().toSet())
        assertEquals(listOf("$NOW"), File(root, "a").list().orEmpty().toList())
        assertEquals("A", downloads.all.first().single().story.title)
        coVerify(exactly = 0) { stories.story(any()) }
    }

    @Test
    fun `what only the downloader could see is left out of the copy`() = runTest {
        val mine = story.copy(anonymous = true, viewerKudos = true, viewerBookmark = BookmarkDto(notes = "<p>private</p>"), canEdit = true, readingProgress = 2)

        downloads.download("a", mine)

        val copy = storyOf(dao.rows.value.single())

        assertNull(copy.author)
        assertNull(copy.viewerBookmark)
        assertFalse(copy.viewerKudos)
        assertFalse(copy.canEdit)
        assertEquals(0, copy.readingProgress)
    }

    @Test
    fun `the place a member had reached is kept with their download, without replacing one that waits`() = runTest {
        downloads.download("a", story.copy(readingProgress = 2, readThrough = 1))

        coVerify { places.learned("a", ReadingStateDto(2, 1), newPlace = false) }
    }

    @Test
    fun `a story shown from the phone has the reader's place on it`() = runTest {
        kept()
        coEvery { places.kept("a") } returns ReadingStateDto(2, 1)

        assertEquals(2 to 1, downloads.story("a")?.let { it.readingProgress to it.readThrough })
        assertNull(downloads.story("b"))
    }

    @Test
    fun `a members-only story that finishes downloading after logging out is not kept`() = runTest {
        every { member.id() } returns null

        assertTrue(downloads.download("a", story.copy(visibility = "registered")).isSuccess)

        assertTrue(dao.rows.value.isEmpty())
        assertFalse(File(root, "a").exists())
        assertEquals(listOf(Lost("a", "A", LostWhy.LoggedOut)), downloads.lost.value)
    }

    @Test
    fun `the cover is kept on the phone when it can be fetched`() = runTest {
        coEvery { api.picture("/uploads/cover.webp") } returns "cover".toResponseBody()

        downloads.download("a", story.copy(coverThumbnailUrl = "/uploads/cover.webp"))

        val cover = File(root, "a/$NOW/cover")

        assertEquals("cover", cover.readText())
        assertEquals("file://${cover.absolutePath}", downloads.story("a")?.coverThumbnailUrl)
    }

    @Test
    fun `a download that was cut short is refused and the old copy stays`() = runTest {
        downloads.download("a", story)
        val before = dao.rows.value
        coEvery { api.story("a", "epub") } answers { epub().copyOf(200).toResponseBody() }

        val problem = downloads.download("a", story).exceptionOrNull()

        assertTrue(problem is DownloadProblem)
        assertEquals(before, dao.rows.value)
        assertEquals(listOf("$NOW"), File(root, "a").list().orEmpty().toList())
    }

    @Test
    fun `a failed first download leaves nothing behind`() = runTest {
        coEvery { api.story("a", "epub") } throws HttpException(Response.error<Unit>(404, "{}".toResponseBody()))

        assertTrue(downloads.download("a", story).exceptionOrNull() is ApiError.NotFound)
        assertTrue(dao.rows.value.isEmpty())
        assertTrue(File(root, "a").list().orEmpty().isEmpty())
    }

    @Test
    fun `a story that changed since it was opened is asked for again before it is kept`() = runTest {
        val opened = story.copy(title = "Old", editedAt = "2026-11-01T00:00:00Z")

        assertTrue(downloads.download("a", opened).isSuccess)

        assertEquals("A", storyOf(dao.rows.value.single()).title)
        coVerify(exactly = 1) { stories.story("a") }
    }

    @Test
    fun `a story that changes while it downloads is refused`() = runTest {
        coEvery { api.story("a", "epub") } answers { epub(modified = "2026-12-02T00:00:00Z").toResponseBody() }

        assertTrue(downloads.download("a", null).exceptionOrNull() is DownloadProblem)
        assertTrue(dao.rows.value.isEmpty())
    }

    @Test
    fun `a download with fewer chapters than the story is refused`() = runTest {
        coEvery { api.story("a", "epub") } answers { epub(chapters = 1).toResponseBody() }

        assertTrue(downloads.download("a", story).exceptionOrNull() is DownloadProblem)
    }

    @Test
    fun `a downloaded chapter is read back with its title, notes and place in the story`() = runTest {
        downloads.download("a", story)

        val first = downloads.chapter("a", 1, EDITED)
        val last = downloads.chapter("a", 2, EDITED)

        assertEquals("c1", first?.id)
        assertEquals("One", first?.title)
        assertEquals("<p>Text 1</p>", first?.body)
        assertEquals(10, first?.wordCount)
        assertEquals(false to true, first?.hasPrev to first?.hasNext)
        assertEquals("<p>Text 2</p>", last?.body)
        assertEquals(true to false, last?.hasPrev to last?.hasNext)
    }

    @Test
    fun `a downloaded chapter is not used for another version of the story or a chapter it lacks`() = runTest {
        downloads.download("a", story)

        assertNull(downloads.chapter("a", 1, "2026-12-09T00:00:00Z"))
        assertNull(downloads.chapter("a", 3, EDITED))
        assertNull(downloads.chapter("b", 1, EDITED))
    }

    @Test
    fun `a download is marked when the site's story has changed, and unmarked when it matches again`() = runTest {
        kept()

        downloads.seen(story.copy(editedAt = "2026-12-09T00:00:00Z"))
        assertTrue(dao.rows.value.single().changed)

        downloads.seen(story)
        assertFalse(dao.rows.value.single().changed)
    }

    @Test
    fun `a download remembers that the story has since become members-only`() = runTest {
        kept()

        downloads.seen(story.copy(visibility = "registered"))

        assertEquals("registered", dao.rows.value.single().visibility)
    }

    @Test
    fun `a download is removed when the writer turns downloads off`() = runTest {
        downloads.download("a", story)

        downloads.seen(story.copy(allowDownload = false))

        assertTrue(dao.rows.value.isEmpty())
        assertFalse(File(root, "a").exists())
        assertEquals(listOf(Lost("a", "A", LostWhy.TurnedOff)), downloads.lost.value)

        downloads.lostSeen("a")
        assertTrue(downloads.lost.value.isEmpty())
    }

    @Test
    fun `a download is removed when the story is gone, and a story never downloaded is not mentioned`() = runTest {
        kept()

        downloads.gone("b")
        downloads.gone("a")

        assertTrue(dao.rows.value.isEmpty())
        assertEquals(listOf(Lost("a", "A", LostWhy.Gone)), downloads.lost.value)
    }

    @Test
    fun `removing a download keeps a place that is still waiting to be sent`() = runTest {
        kept()
        dao.save(PlaceRow("a", "m", "c2", 2, 1, unsentPlace = true, unsentRead = ""))
        dao.save(PlaceRow("a", "n", "c1", 1, 0, unsentPlace = false, unsentRead = ""))

        downloads.remove("a")

        assertEquals(listOf("m"), dao.kept.value.map { it.memberId })
    }

    @Test
    fun `only members-only downloads go when someone logs out`() = runTest {
        kept(id = "a")
        kept(id = "b", visibility = "registered")

        downloads.removeMembersOnly()

        assertEquals(listOf("a"), dao.rows.value.map { it.storyId })
        assertEquals(listOf(Lost("b", "A", LostWhy.LoggedOut)), downloads.lost.value)
    }

    @Test
    fun `tidying removes folders no download points at`() = runTest {
        kept()
        File(root, "a/1").mkdirs()
        File(root, "a/0").mkdirs()
        File(root, "gone/5").mkdirs()

        downloads.tidy()

        assertEquals(listOf("a"), root.list().orEmpty().toList())
        assertEquals(listOf("1"), File(root, "a").list().orEmpty().toList())
    }

    @Test
    fun `a copy that stops arriving counts as no connection`() {
        val broken = object : InputStream() {
            override fun read(): Int = throw IOException()
        }

        assertTrue(copy(broken, folder.newFile()::outputStream).exceptionOrNull() is ApiError.Offline)
    }

    @Test
    fun `a copy that cannot be written says so`() {
        assertTrue(copy("text".byteInputStream(), folder.newFolder()::outputStream).exceptionOrNull() is DownloadProblem)
    }

    @Test
    fun `an export replaces what the chosen file held with the site's file`() = runTest {
        val file = ByteArrayOutputStream()
        coEvery { api.story("a", "html") } returns "<html>story</html>".toResponseBody()
        every { resolver.openOutputStream(target, "wt") } returns file

        assertTrue(downloads.exportTo("a", ExportFormat.Html, target).isSuccess)

        assertEquals("<html>story</html>", file.toString())
        assertTrue(exports.list().orEmpty().isEmpty())
        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `an export the site refuses removes the empty file it was given and says why`() = runTest {
        holding(0)
        coEvery { api.story("a", "epub") } throws HttpException(Response.error<Unit>(404, "{}".toResponseBody()))

        assertTrue(downloads.exportTo("a", ExportFormat.Epub, target).exceptionOrNull() is ApiError.NotFound)

        verify { DocumentsContract.deleteDocument(resolver, target) }
    }

    @Test
    fun `an export the site refuses leaves alone a file the reader already had`() = runTest {
        holding(9)
        coEvery { api.story("a", "epub") } throws HttpException(Response.error<Unit>(404, "{}".toResponseBody()))

        assertTrue(downloads.exportTo("a", ExportFormat.Epub, target).isFailure)

        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `an export that stops arriving leaves alone a file the reader already had`() = runTest {
        val broken = object : InputStream() {
            override fun read(): Int = throw IOException()
        }
        holding(9)
        coEvery { api.story("a", "epub") } returns mockk { every { byteStream() } returns broken }

        assertTrue(downloads.exportTo("a", ExportFormat.Epub, target).exceptionOrNull() is ApiError.Offline)

        assertTrue(exports.list().orEmpty().isEmpty())
        verify(exactly = 0) { resolver.openOutputStream(any(), any()) }
        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `an export that cannot be written removes the file and says so`() = runTest {
        holding(9)
        every { resolver.openOutputStream(target, "wt") } returns null

        assertTrue(downloads.exportTo("a", ExportFormat.Epub, target).exceptionOrNull() is DownloadProblem)

        verify { DocumentsContract.deleteDocument(resolver, target) }
    }

    @Test
    fun `a file whose size is not known is never removed as empty`() = runTest {
        holding(null)
        coEvery { api.story("a", "epub") } throws HttpException(Response.error<Unit>(404, "{}".toResponseBody()))

        downloads.exportTo("a", ExportFormat.Epub, target)

        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `tidying removes what an export left behind`() = runTest {
        File(exports, "a").writeText("left over")

        downloads.tidy()

        assertTrue(exports.list().orEmpty().isEmpty())
    }

    @Test
    fun `a writer's own download goes at logout once they have turned its downloads off`() = runTest {
        every { member.id() } returns "w"
        kept()

        downloads.seen(story.copy(allowDownload = false))
        downloads.removeWritersOwn()

        assertTrue(dao.rows.value.isEmpty())
        assertEquals(listOf(Lost("a", "A", LostWhy.WritersOwn)), downloads.lost.value)
    }

    @Test
    fun `a writer's download of their draft stays at logout once they have posted it for everyone`() = runTest {
        every { member.id() } returns "w"
        dao.save(DownloadRow("a", siteJson.encodeToString(story.copy(status = "draft")), EDITED, "public", NOTICE, "1", 9, NOW, false))

        downloads.seen(story)
        downloads.removeWritersOwn()

        assertEquals(listOf("a"), dao.rows.value.map { it.storyId })
        assertEquals(story.chapters, storyOf(dao.rows.value.single()).chapters)
    }

    @Test
    fun `a writer may download their own story with downloads off or still a draft, and nobody else may`() {
        val closed = story.copy(allowDownload = false)
        val draft = story.copy(status = "draft")

        assertTrue(mayDownload(story, null))
        assertTrue(mayDownload(closed, "w"))
        assertTrue(mayDownload(draft, "w"))
        assertFalse(mayDownload(closed, "m"))
        assertFalse(mayDownload(draft, "m"))
        assertFalse(mayDownload(closed, null))
        assertFalse(mayDownload(closed.copy(author = null), null))
    }

    @Test
    fun `the writer keeps the download of their own story when its downloads are off`() = runTest {
        every { member.id() } returns "w"
        kept()

        downloads.seen(story.copy(allowDownload = false))

        assertEquals(listOf("a"), dao.rows.value.map { it.storyId })
        assertTrue(downloads.lost.value.isEmpty())
    }

    @Test
    fun `downloads only their writer may have go when someone logs out`() = runTest {
        kept(id = "a")
        dao.save(DownloadRow("b", siteJson.encodeToString(story.copy(id = "b", allowDownload = false)), EDITED, "public", NOTICE, "1", 9, NOW, false))
        dao.save(DownloadRow("c", siteJson.encodeToString(story.copy(id = "c", status = "draft")), EDITED, "public", NOTICE, "1", 9, NOW, false))

        downloads.removeWritersOwn()

        assertEquals(listOf("a"), dao.rows.value.map { it.storyId })
        assertEquals(listOf(Lost("b", "A", LostWhy.WritersOwn), Lost("c", "A", LostWhy.WritersOwn)), downloads.lost.value)
    }

    @Test
    fun `a story only its writer may download is removed again when they logged out while it downloaded`() = runTest {
        val closed = story.copy(allowDownload = false)
        every { member.id() } returns null

        assertTrue(downloads.download("a", closed).isSuccess)

        assertTrue(dao.rows.value.isEmpty())
        assertEquals(listOf(Lost("a", "A", LostWhy.WritersOwn)), downloads.lost.value)
    }

    @Test
    fun `a copy counts what it wrote`() {
        val file = folder.newFile()

        assertEquals(4L, copy("text".byteInputStream(), file::outputStream).getOrNull())
        assertEquals("text", file.readText())
    }
}
