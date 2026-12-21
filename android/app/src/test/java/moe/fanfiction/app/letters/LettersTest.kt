package moe.fanfiction.app.letters

import java.time.ZoneOffset
import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.LiveEvent
import moe.fanfiction.app.net.dto.LetterDto
import moe.fanfiction.app.net.dto.LetterGoneDto
import moe.fanfiction.app.net.dto.ReadReceiptDto
import moe.fanfiction.app.net.dto.RoomCountDto
import moe.fanfiction.app.net.dto.RoomDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.net.liveEvent
import moe.fanfiction.app.net.roomFrame
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class LettersTest {
    private val me = UserDto(id = "me", username = "wren", displayName = "Wren")
    private val them = UserDto(id = "them", username = "ash")
    private val room = RoomDto(id = "r", members = listOf(me, them), lastMessageAt = "2026-12-19T10:00:00Z")

    private fun letter(id: String, at: String, from: UserDto = them, nonce: String = "", edited: String = "") =
        LetterDto(id = id, roomId = "r", sender = from, body = "<p>$id</p>", createdAt = at, clientNonce = nonce, editedAt = edited)

    private val first = letter("a", "2026-12-19T09:00:00Z")
    private val second = letter("b", "2026-12-19T23:30:00Z", from = me)
    private val third = letter("c", "2026-12-20T08:15:00Z", from = me)
    private val state = LettersState(rooms = listOf(room), threads = mapOf("r" to Thread(listOf(first, second))))

    @Test
    fun `a conversation is named after the other member, or says they left`() {
        assertEquals(writerName(them), roomName(room, "me"))
        assertEquals(writerName(me), roomName(room, "them"))
        assertEquals(words(R.string.letters_member_who_left), roomName(room.copy(members = listOf(me)), "me"))
        assertEquals(Said("19 Dec 2026"), roomDate(room, ZoneOffset.UTC))
        assertEquals(words(R.string.letters_no_letters_yet), roomDate(room.copy(lastMessageAt = ""), ZoneOffset.UTC))
        assertEquals("ash", english(roomName(room, "me")))
        assertEquals("Wren", english(roomName(room, "them")))
        assertEquals("A member who left", english(roomName(room.copy(members = listOf(me)), "me")))
        assertEquals("19 Dec 2026", english(roomDate(room, ZoneOffset.UTC)))
        assertEquals("no letters yet", english(roomDate(room.copy(lastMessageAt = ""), ZoneOffset.UTC)))
    }

    @Test
    fun `a letter that arrives twice, by id or by the phone's own mark, is shown once`() {
        val sent = letter("temp", "2026-12-20T08:15:00Z", from = me, nonce = "n-1")
        val echoed = letter("c", "2026-12-20T08:15:00Z", from = me, nonce = "n-1")

        assertEquals(listOf("a", "c"), withLetter(listOf(first, sent), echoed).map { it.id })
        assertEquals(listOf("a", "b"), withLetter(listOf(first, second), second.copy(body = "changed")).map { it.id })
        assertEquals(listOf("a", "b", "c"), withLetter(listOf(first, second), third).map { it.id })
    }

    @Test
    fun `earlier letters go on top and repeat nothing, and are asked for from the oldest one held`() {
        assertEquals(listOf("a", "b", "c"), withEarlier(listOf(second, third), listOf(first, second)).map { it.id })
        assertEquals("2026-12-19T09:00:00Z|a", earlierThan(first))
    }

    @Test
    fun `seen is said only on my newest letter once the other person has read that far`() {
        val letters = listOf(first, second, third)
        val read = room.copy(otherReadAt = "2026-12-20T08:15:00Z")

        assertEquals(Joined(listOf(Said("08:15"), words(R.string.letters_seen)), ", "), letterFoot(read, letters, third, "me", ZoneOffset.UTC))
        assertEquals(Joined(listOf(Said("23:30")), ", "), letterFoot(read, letters, second, "me", ZoneOffset.UTC))
        assertEquals("08:15, seen", english(letterFoot(read, letters, third, "me", ZoneOffset.UTC)))
        assertEquals("09:00, edited", english(letterFoot(read, letters, first.copy(editedAt = "2026-12-19T09:05:00Z"), "me", ZoneOffset.UTC)))
        assertEquals(Joined(listOf(Said("08:15")), ", "), letterFoot(room.copy(otherReadAt = "2026-12-20T08:14:59Z"), letters, third, "me", ZoneOffset.UTC))
        assertEquals(
            Joined(listOf(Said("09:00"), words(R.string.letters_edited)), ", "),
            letterFoot(read, letters, first.copy(editedAt = "2026-12-19T09:05:00Z"), "me", ZoneOffset.UTC),
        )
        assertFalse(seenByOther(room, third))
    }

    @Test
    fun `a new day is marked above its first letter`() {
        val letters = listOf(first, second, third)

        assertTrue(startsDay(letters, 0, ZoneOffset.UTC))
        assertFalse(startsDay(letters, 1, ZoneOffset.UTC))
        assertTrue(startsDay(letters, 2, ZoneOffset.UTC))
    }

    @Test
    fun `a letter from the other person joins the open thread and marks the conversation unread, on screen or not, so it gets marked read`() {
        val arrived = letter("c", "2026-12-20T08:15:00Z")

        val away = state.after(LiveEvent.Letter(arrived), "me")
        val watching = state.copy(viewing = "r").after(LiveEvent.Letter(arrived), "me")
        val mine = state.after(LiveEvent.Letter(third), "me")

        assertEquals(listOf("a", "b", "c"), away.threads.getValue("r").letters.map { it.id })
        assertTrue(away.rooms.orEmpty().single().unread)
        assertEquals("2026-12-20T08:15:00Z", away.rooms.orEmpty().single().lastMessageAt)
        assertTrue(watching.rooms.orEmpty().single().unread)
        assertFalse(mine.rooms.orEmpty().single().unread)
    }

    @Test
    fun `a conversation that gets a letter moves to the top of the list`() {
        val quiet = RoomDto(id = "s", lastMessageAt = "2026-12-20T07:00:00Z")
        val listed = state.copy(rooms = listOf(quiet, room))

        val after = listed.after(LiveEvent.Letter(letter("c", "2026-12-20T08:15:00Z")), "me")

        assertEquals(listOf("r", "s"), after.rooms.orEmpty().map { it.id })
    }

    @Test
    fun `reading a conversation again shows the site's newest page, so deleted letters go, and keeps a letter that arrived meanwhile`() {
        val arrived = letter("d", "2026-12-20T09:00:00Z")
        val held = Thread(listOf(first, second, arrived), hasEarlier = false, loading = true, stale = true)

        val after = reloaded(held, listOf(third, second), limit = 2)

        assertEquals(listOf("b", "c", "d"), after.letters.map { it.id })
        assertTrue(after.hasEarlier)
        assertFalse(after.loading)
        assertFalse(after.stale)
        assertFalse(reloaded(Thread(), listOf(first), limit = 40).hasEarlier)
    }

    @Test
    fun `after a reconnect every held conversation but the one on screen is read again when it is next shown, and a removed one is remembered`() {
        val two = state.copy(threads = mapOf("r" to Thread(listOf(first)), "s" to Thread()), viewing = "r")

        val after = two.after(LiveEvent.Opened, "me")

        assertFalse(after.threads.getValue("r").stale)
        assertTrue(after.threads.getValue("s").stale)
        assertEquals(setOf("r"), state.after(LiveEvent.RoomGone("r"), "me").gone)
    }

    @Test
    fun `what is being written survives the app being put away, with its reply, pictures and send mark`() {
        val writing = LetterWriting(replyTo = first, pictures = listOf(Picture("content://1", "a.gif", 10, "image/gif")))

        val back = restored(keptOf(writing), listOf(first, second))

        assertEquals(first, back.replyTo)
        assertNull(back.editing)
        assertEquals(writing.pictures, back.pictures)
        assertEquals(writing.nonce, back.nonce)
        assertNull(restored(keptOf(LetterWriting(editing = second)), emptyList()).editing)
    }

    @Test
    fun `a letter for a thread that is not loaded only touches the list`() {
        val elsewhere = LettersState(rooms = listOf(room))

        val after = elsewhere.after(LiveEvent.Letter(letter("c", "2026-12-20T08:15:00Z")), "me")

        assertTrue(after.threads.isEmpty())
        assertTrue(after.rooms.orEmpty().single().unread)
    }

    @Test
    fun `edits, deletions, read marks and removals from the site change what is held`() {
        val edited = state.after(LiveEvent.LetterEdited(first.copy(body = "<p>new</p>")), "me")
        val gone = state.after(LiveEvent.LetterGone(LetterGoneDto("r", "a")), "me")
        val read = state.copy(rooms = listOf(room.copy(unread = true)), unread = 2).after(LiveEvent.RoomRead(RoomCountDto("r", 1)), "me")
        val bumped = state.after(LiveEvent.RoomUnread(RoomCountDto("r", 3)), "me")
        val seen = state.after(LiveEvent.LettersSeen(ReadReceiptDto("r", "them", "2026-12-20T09:00:00Z")), "me")
        val removed = state.after(LiveEvent.RoomGone("r"), "me")

        assertEquals("<p>new</p>", edited.threads.getValue("r").letters.first().body)
        assertEquals(listOf("b"), gone.threads.getValue("r").letters.map { it.id })
        assertEquals(1, read.unread)
        assertFalse(read.rooms.orEmpty().single().unread)
        assertEquals(3, bumped.unread)
        assertTrue(bumped.rooms.orEmpty().single().unread)
        assertEquals("2026-12-20T09:00:00Z", seen.rooms.orEmpty().single().otherReadAt)
        assertTrue(removed.rooms.orEmpty().isEmpty())
        assertNull(removed.threads["r"])
    }

    @Test
    fun `a conversation learnt of later is put first, and one already listed is replaced in place`() {
        val other = RoomDto(id = "s")

        assertEquals(listOf("s", "r"), state.withRoom(other).rooms.orEmpty().map { it.id })
        assertTrue(state.withRoom(room.copy(unread = true)).rooms.orEmpty().single().unread)
    }

    @Test
    fun `the site's letter events are read, and anything else is left alone`() {
        val arrived = liveEvent("""{"type":"chat_message","data":{"id":"c","room_id":"r","sender":{"id":"them"},"body":"<p>hi</p>","client_nonce":"n"}}""")
        val count = liveEvent("""{"type":"chat_unread_bumped","data":{"room_id":"r","total":4}}""")

        assertEquals("c", (arrived as LiveEvent.Letter).letter.id)
        assertEquals("n", arrived.letter.clientNonce)
        assertEquals(LiveEvent.RoomUnread(RoomCountDto("r", 4)), count)
        assertEquals(LiveEvent.RoomGone("r"), liveEvent("""{"type":"chat_room_deleted","data":{"room_id":"r"}}"""))
        assertEquals(LiveEvent.LetterGone(LetterGoneDto("r", "a")), liveEvent("""{"type":"chat_message_deleted","data":{"room_id":"r","message_id":"a"}}"""))
        assertNull(liveEvent("""{"type":"typing","data":{}}"""))
    }

    @Test
    fun `joining and leaving a conversation are told to the site in its own words`() {
        assertEquals("""{"type":"join_room","data":{"room_id":"r"}}""", roomFrame("join_room", "r"))
        assertEquals("""{"type":"leave_room","data":{"room_id":"r"}}""", roomFrame("leave_room", "r"))
    }

    @Test
    fun `a letter that may not be started says why, and one that is gone says so`() {
        assertEquals(Opening.Missing, refusalOf(ApiError.NotFound()))
        assertEquals(Opening.Refused(Said("This member is not taking messages from you.")), refusalOf(ApiError.Other(403, null, "this member is not taking messages from you")))
        assertEquals(Opening.Refused(words(R.string.letters_cannot_write)), refusalOf(ApiError.Other(400, null, "")))
        assertTrue(refusalOf(ApiError.Offline()) is Opening.Failed)
    }
}
