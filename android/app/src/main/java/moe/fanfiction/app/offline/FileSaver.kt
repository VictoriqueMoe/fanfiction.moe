package moe.fanfiction.app.offline

import android.content.ContentResolver
import android.net.Uri
import android.provider.DocumentsContract
import android.provider.OpenableColumns
import android.util.Log
import java.io.File
import java.io.FileNotFoundException
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.getAndUpdate
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Words
import okhttp3.ResponseBody

private const val LOG_TAG = "FileSaver"
private const val TRUNCATE = "wt"

data class SavedFile(val key: String, val done: Words, val failed: Words, val problem: Throwable?)

@Singleton
class FileSaver @Inject constructor(private val folder: DownloadFolder, private val resolver: ContentResolver) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val _saving = MutableStateFlow<Set<String>>(emptySet())
    private val _saved = MutableStateFlow<List<SavedFile>>(emptyList())

    val saving: StateFlow<Set<String>> = _saving
    val saved: StateFlow<List<SavedFile>> = _saved

    fun save(key: String, done: Words, failed: Words, target: Uri, fetch: suspend () -> Result<ResponseBody>) {
        if (key in _saving.getAndUpdate { it + key }) {
            scope.launch { discard(target, onlyEmpty = true) }
            return
        }

        scope.launch {
            val result = try {
                write(key, target, fetch)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.w(LOG_TAG, "saving a file broke", e)
                Result.failure(DownloadProblem(R.string.offline_broke))
            } finally {
                _saving.update { it - key }
            }

            _saved.update { it + SavedFile(key, done, failed, result.exceptionOrNull()) }
        }
    }

    fun seen(file: SavedFile) {
        _saved.update { it - file }
    }

    suspend fun write(key: String, target: Uri, fetch: suspend () -> Result<ResponseBody>): Result<Unit> = withContext(Dispatchers.IO) {
        val fetched = File(folder.exports, key)

        try {
            folder.exports.mkdirs()

            val body = fetch().getOrElse {
                discard(target, onlyEmpty = true)

                return@withContext Result.failure(it)
            }

            copy(body.byteStream(), fetched::outputStream).onFailure {
                discard(target, onlyEmpty = true)

                return@withContext Result.failure(it)
            }

            val written = copy(fetched.inputStream()) { resolver.openOutputStream(target, TRUNCATE) ?: throw FileNotFoundException() }

            if (written.isFailure) {
                discard(target, onlyEmpty = false)
            }

            written.map { }
        } finally {
            fetched.delete()
        }
    }

    fun tidy() {
        for (fetched in folder.exports.listFiles().orEmpty()) {
            if (fetched.name !in _saving.value) {
                fetched.delete()
            }
        }
    }

    private fun discard(target: Uri, onlyEmpty: Boolean) {
        try {
            if (onlyEmpty && !isEmpty(target)) {
                return
            }

            DocumentsContract.deleteDocument(resolver, target)
        } catch (e: Exception) {
            Log.w(LOG_TAG, "a file that was not saved whole could not be removed", e)
        }
    }

    private fun isEmpty(target: Uri): Boolean {
        val found = resolver.query(target, arrayOf(OpenableColumns.SIZE), null, null, null) ?: return false

        return found.use { it.moveToFirst() && !it.isNull(0) && it.getLong(0) == 0L }
    }
}
