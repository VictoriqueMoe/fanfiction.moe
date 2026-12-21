package moe.fanfiction.app.offline

import android.content.ContentResolver
import android.database.Cursor
import android.net.Uri
import android.provider.DocumentsContract
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import io.mockk.verify
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException
import java.io.InputStream
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.net.ApiError
import okhttp3.ResponseBody
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class FileSaverTest {
    @get:Rule
    val folder = TemporaryFolder()

    private val resolver = mockk<ContentResolver>()
    private val target = mockk<Uri>()
    private val size = mockk<Cursor>(relaxed = true)
    private val refused = Result.failure<ResponseBody>(ApiError.NotFound())
    private lateinit var exports: File
    private lateinit var saver: FileSaver

    private fun holding(bytes: Long?) {
        every { size.moveToFirst() } returns true
        every { size.isNull(0) } returns (bytes == null)
        every { size.getLong(0) } returns (bytes ?: 0)
    }

    @Before
    fun setUp() {
        exports = folder.newFolder("exports")
        saver = FileSaver(DownloadFolder(folder.newFolder("downloads"), exports), resolver)
        every { resolver.query(target, any(), null, null, null) } returns size
        mockkStatic(DocumentsContract::class)
        every { DocumentsContract.deleteDocument(any(), any()) } returns true
    }

    @After
    fun tearDown() {
        unmockkStatic(DocumentsContract::class)
    }

    @Test
    fun `a saved file replaces what the chosen file held with what the site sent`() = runTest {
        val file = ByteArrayOutputStream()
        every { resolver.openOutputStream(target, "wt") } returns file

        assertTrue(saver.write("a", target) { Result.success("<html>story</html>".toResponseBody()) }.isSuccess)

        assertEquals("<html>story</html>", file.toString())
        assertTrue(exports.list().orEmpty().isEmpty())
        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `a file the site refuses removes the empty file it was given and says why`() = runTest {
        holding(0)

        assertTrue(saver.write("a", target) { refused }.exceptionOrNull() is ApiError.NotFound)

        verify { DocumentsContract.deleteDocument(resolver, target) }
    }

    @Test
    fun `a file the site refuses leaves alone a file the person already had`() = runTest {
        holding(9)

        assertTrue(saver.write("a", target) { refused }.isFailure)

        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `a file that stops arriving leaves alone a file the person already had`() = runTest {
        val broken = object : InputStream() {
            override fun read(): Int = throw IOException()
        }
        val body = mockk<ResponseBody> { every { byteStream() } returns broken }
        holding(9)

        assertTrue(saver.write("a", target) { Result.success(body) }.exceptionOrNull() is ApiError.Offline)

        assertTrue(exports.list().orEmpty().isEmpty())
        verify(exactly = 0) { resolver.openOutputStream(any(), any()) }
        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `a file that cannot be written is removed and says so`() = runTest {
        holding(9)
        every { resolver.openOutputStream(target, "wt") } returns null

        assertTrue(saver.write("a", target) { Result.success("text".toResponseBody()) }.exceptionOrNull() is DownloadProblem)

        verify { DocumentsContract.deleteDocument(resolver, target) }
    }

    @Test
    fun `a file whose size is not known is never removed as empty`() = runTest {
        holding(null)

        saver.write("a", target) { refused }

        verify(exactly = 0) { DocumentsContract.deleteDocument(any(), any()) }
    }

    @Test
    fun `tidying removes what a saved file left behind`() {
        File(exports, "a").writeText("left over")

        saver.tidy()

        assertTrue(exports.list().orEmpty().isEmpty())
    }
}
