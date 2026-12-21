package moe.fanfiction.app.editor

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import androidx.core.net.toUri
import dagger.hilt.android.qualifiers.ApplicationContext
import java.io.IOException
import java.util.Locale
import javax.inject.Inject
import kotlinx.serialization.Serializable
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.ui.words
import okhttp3.MediaType
import okhttp3.MediaType.Companion.toMediaTypeOrNull
import okhttp3.RequestBody
import okio.BufferedSink
import okio.source

private const val KILOBYTE = 1024L
private const val UNKNOWN_SIZE = -1L
private val pictureTypes = setOf("image/png", "image/jpeg", "image/gif", "image/webp")

@Serializable
data class Picture(val address: String, val name: String, val size: Long, val type: String)

data class Fitting(val pictures: List<Picture>, val refusals: List<Words>)

fun sizeWords(bytes: Long): Words = when {
    bytes < KILOBYTE -> words(R.string.editor_size_bytes, "$bytes")
    bytes < KILOBYTE * KILOBYTE -> words(R.string.editor_size_kilobytes, String.format(Locale.UK, "%.1f", bytes / KILOBYTE.toDouble()))
    else -> words(R.string.editor_size_megabytes, String.format(Locale.UK, "%.1f", bytes / (KILOBYTE * KILOBYTE).toDouble()))
}

private fun refusal(picture: Picture, largest: Long): Words? {
    (val name, val size, val type) = picture

    return when {
        type !in pictureTypes -> words(R.string.editor_not_a_picture, name)
        size > largest -> words(R.string.editor_too_large, name, sizeWords(size), sizeWords(largest))
        else -> null
    }
}

fun fitting(held: List<Picture>, picked: List<Picture>, most: Int, largest: Long): Fitting {
    val fresh = picked.filter { new -> held.none { it.address == new.address } }.distinctBy { it.address }
    val allowed = fresh.filter { refusal(it, largest) == null }
    val room = maxOf(0, most - held.size)
    val over = if (allowed.size <= room) emptyList() else listOf(plainPluralWords(R.plurals.editor_only_pictures, most))

    return Fitting(held + allowed.take(room), fresh.mapNotNull { refusal(it, largest) } + over)
}

class PictureFiles @Inject constructor(@ApplicationContext context: Context) {
    private val resolver = context.contentResolver
    private val resources = context.resources

    fun describe(address: Uri): Picture {
        var name = resources.getString(R.string.editor_this_picture)
        var size = UNKNOWN_SIZE

        resolver.query(address, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use { row ->
            if (row.moveToFirst()) {
                name = row.getString(0) ?: name
                size = if (row.isNull(1)) UNKNOWN_SIZE else row.getLong(1)
            }
        }

        return Picture("$address", name, size, resolver.getType(address).orEmpty())
    }

    fun canRead(picture: Picture): Boolean = try {
        resolver.openInputStream(picture.address.toUri())?.use { true } ?: false
    } catch (_: IOException) {
        false
    } catch (_: SecurityException) {
        false
    }

    fun body(picture: Picture): RequestBody = object : RequestBody() {
        override fun contentType(): MediaType? = picture.type.toMediaTypeOrNull()

        override fun contentLength(): Long = picture.size

        override fun writeTo(sink: BufferedSink) {
            val stream = try {
                resolver.openInputStream(picture.address.toUri())
            } catch (_: SecurityException) {
                null
            }

            (stream ?: throw IOException("${picture.name} could not be opened")).source().use { sink.writeAll(it) }
        }
    }
}
