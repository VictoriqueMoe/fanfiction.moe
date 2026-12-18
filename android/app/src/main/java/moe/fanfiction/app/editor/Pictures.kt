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

data class Fitting(val pictures: List<Picture>, val refusals: List<String>)

fun sizeWords(bytes: Long): String = when {
    bytes < KILOBYTE -> "$bytes B"
    bytes < KILOBYTE * KILOBYTE -> String.format(Locale.UK, "%.1f KB", bytes / KILOBYTE.toDouble())
    else -> String.format(Locale.UK, "%.1f MB", bytes / (KILOBYTE * KILOBYTE).toDouble())
}

private fun refusal(picture: Picture, largest: Long): String? {
    (val name, val size, val type) = picture

    return when {
        type !in pictureTypes -> "$name is not a PNG, JPG, GIF or WebP picture."
        size > largest -> "$name is too large (${sizeWords(size)}). Pictures can be up to ${sizeWords(largest)}."
        else -> null
    }
}

fun fitting(held: List<Picture>, picked: List<Picture>, most: Int, largest: Long): Fitting {
    val fresh = picked.filter { new -> held.none { it.address == new.address } }.distinctBy { it.address }
    val allowed = fresh.filter { refusal(it, largest) == null }
    val room = maxOf(0, most - held.size)
    val over = when {
        allowed.size <= room -> emptyList()
        most == 1 -> listOf("Only 1 picture can be attached.")
        else -> listOf("Only $most pictures can be attached.")
    }

    return Fitting(held + allowed.take(room), fresh.mapNotNull { refusal(it, largest) } + over)
}

class PictureFiles @Inject constructor(@ApplicationContext context: Context) {
    private val resolver = context.contentResolver

    fun describe(address: Uri): Picture {
        var name = "This picture"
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
