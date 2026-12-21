package moe.fanfiction.app.write

import kotlinx.serialization.KSerializer
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.R
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

data class KeptOffer<T>(val savedAt: String, val writing: T?)

fun keptWords(offer: KeptOffer<*>, changedSince: Boolean, what: Words): Words {
    val kept = words(R.string.write_kept_from, shortDay(offer.savedAt))

    return when {
        offer.writing == null -> words(R.string.write_kept_unreadable)
        changedSince -> words(R.string.write_kept_changed_since, kept, what)
        else -> kept
    }
}

fun leaveWords(what: Words, offered: Boolean, notKept: Boolean): Words = if (offered || notKept) {
    words(R.string.write_leave_not_kept, what)
} else {
    words(R.string.write_leave_kept, what)
}

class KeptWriting<T : Any>(private val unsaved: UnsavedStore, private val serializer: KSerializer<T>, private val key: () -> String) {
    private var waiting: T? = null

    suspend fun read(): KeptOffer<T>? {
        val kept = unsaved.read(key()) ?: return null

        waiting = try {
            siteJson.decodeFromString(serializer, kept.text)
        } catch (_: SerializationException) {
            null
        }

        if (waiting == null) {
            unsaved.clear(key())
        }

        return KeptOffer(kept.savedAt, waiting)
    }

    suspend fun keep(now: T, changed: Boolean): Boolean {
        if (waiting != null) {
            return false
        }

        if (changed) {
            return unsaved.keep(key(), siteJson.encodeToString(serializer, now)).isFailure
        }

        unsaved.clear(key())

        return false
    }

    fun carryOn(): T? {
        val writing = waiting

        waiting = null

        return writing
    }

    suspend fun clear() {
        waiting = null
        unsaved.clear(key())
    }
}
