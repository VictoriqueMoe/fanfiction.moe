package moe.fanfiction.app.write

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.Serializable
import moe.fanfiction.app.R
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

@Serializable
private data class Note(val words: String = "")

class KeptWritingTest {
    private val unsaved = mockk<UnsavedStore>(relaxUnitFun = true)
    private val kept = KeptWriting(unsaved, Note.serializer()) { "note-1" }

    @Test
    fun `nothing kept means no offer`() = runTest {
        coEvery { unsaved.read("note-1") } returns null

        assertNull(kept.read())
    }

    @Test
    fun `kept writing is offered, is not written over while the offer stands, and is handed back once`() = runTest {
        coEvery { unsaved.read("note-1") } returns Unsaved("2026-12-20T09:00:00Z", siteJson.encodeToString(Note("old")))

        assertEquals(KeptOffer("2026-12-20T09:00:00Z", Note("old")), kept.read())
        assertFalse(kept.keep(Note("typed over"), changed = true))
        coVerify(exactly = 0) { unsaved.keep(any(), any()) }

        assertEquals(Note("old"), kept.carryOn())
        assertNull(kept.carryOn())
    }

    @Test
    fun `writing that cannot be read is removed and offered as nothing`() = runTest {
        coEvery { unsaved.read("note-1") } returns Unsaved("2026-12-20T09:00:00Z", "{broken")

        assertEquals(KeptOffer<Note>("2026-12-20T09:00:00Z", null), kept.read())
        coVerify { unsaved.clear("note-1") }
    }

    @Test
    fun `changed writing is kept, a failure to keep it is said, and writing put back as it was is removed`() = runTest {
        coEvery { unsaved.keep("note-1", any()) } returns Result.success(Unit)
        assertFalse(kept.keep(Note("new"), changed = true))
        coVerify { unsaved.keep("note-1", siteJson.encodeToString(Note("new"))) }

        coEvery { unsaved.keep("note-1", any()) } returns Result.failure(java.io.IOException("full"))
        assertTrue(kept.keep(Note("newer"), changed = true))

        assertFalse(kept.keep(Note("as loaded"), changed = false))
        coVerify { unsaved.clear("note-1") }
    }

    @Test
    fun `the notice says when the page changed since, and Back says whether the writing is kept`() {
        val offer = KeptOffer("2026-12-20T09:00:00Z", Note("old"))

        val unsavedFrom = words(R.string.write_kept_from, shortDay("2026-12-20T09:00:00Z"))

        val page = words(R.string.write_what_page)
        val chapter = words(R.string.write_what_chapter)

        assertEquals(words(R.string.write_kept_changed_since, unsavedFrom, page), keptWords(offer, changedSince = true, what = page))
        assertEquals(unsavedFrom, keptWords(offer, changedSince = false, what = page))
        assertEquals(words(R.string.write_kept_unreadable), keptWords(KeptOffer<Note>("2026-12-20T09:00:00Z", null), changedSince = false, what = page))
        assertEquals(words(R.string.write_leave_kept, chapter), leaveWords(chapter, offered = false, notKept = false))
        assertEquals(words(R.string.write_leave_not_kept, chapter), leaveWords(chapter, offered = true, notKept = false))
        assertEquals(words(R.string.write_leave_not_kept, chapter), leaveWords(chapter, offered = false, notKept = true))
    }
}
