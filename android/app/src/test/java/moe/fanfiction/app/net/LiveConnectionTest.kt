package moe.fanfiction.app.net

import kotlin.random.Random
import kotlin.time.Duration.Companion.seconds
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class LiveConnectionTest {
    @Test
    fun `notifications and the unread count are read`() {
        val arrived = liveEvent("""{"type":"notification","data":{"id":9,"type":"mention","actor":{"username":"wren"}}}""") as LiveEvent.Notification

        assertEquals(9L, arrived.notification.id)
        assertEquals(LiveEvent.Unread(4), liveEvent("""{"type":"unread_count","data":{"count":4}}"""))
    }

    @Test
    fun `a character whose picture and description arrived is named`() {
        assertEquals(LiveEvent.CharacterDetails("abc"), liveEvent("""{"type":"character_details","data":{"character_id":"abc"}}"""))
    }

    @Test
    fun `messages the app does not use and broken ones are ignored`() {
        assertNull(liveEvent("""{"type":"pong","data":{}}"""))
        assertNull(liveEvent("""{"type":"chat_read"}"""))
        assertNull(liveEvent("""{"type":"notification","data":null}"""))
        assertNull(liveEvent("not json"))
    }

    @Test
    fun `waiting to reconnect never passes half a minute`() {
        for (attempt in 0..2_000) {
            assertTrue(reconnectDelay(attempt, Random(attempt)) <= 30.seconds)
        }
    }
}
