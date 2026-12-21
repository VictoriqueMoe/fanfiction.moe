package moe.fanfiction.app.write

import android.content.Context
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import java.io.File
import java.io.IOException
import java.time.Instant
import javax.inject.Singleton
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.account.LastMember
import moe.fanfiction.app.net.siteJson

const val NEW_STORY = "story-new"

@Serializable
data class Unsaved(val savedAt: String, val text: String)

fun storyKey(storyId: String): String = "story-$storyId"

class UnsavedStore(private val folder: File, private val member: () -> String?, private val now: () -> Instant) {
    private val writing = Mutex()

    suspend fun read(key: String): Unsaved? = writing.withLock {
        withContext(Dispatchers.IO) {
            try {
                file(key)?.takeIf { it.exists() }?.let { siteJson.decodeFromString<Unsaved>(it.readText()) }
            } catch (_: IOException) {
                null
            } catch (_: SerializationException) {
                null
            }
        }
    }

    suspend fun keep(key: String, text: String): Result<Unit> = writing.withLock {
        withContext(Dispatchers.IO) {
            val file = file(key) ?: return@withContext Result.success(Unit)

            try {
                file.parentFile?.mkdirs()
                file.writeText(siteJson.encodeToString(Unsaved("${now()}", text)))
                Result.success(Unit)
            } catch (problem: IOException) {
                Result.failure(problem)
            }
        }
    }

    suspend fun clear(key: String) {
        writing.withLock {
            withContext(Dispatchers.IO) { file(key)?.delete() }
        }
    }

    suspend fun clearStarting(prefix: String) {
        writing.withLock {
            withContext(Dispatchers.IO) {
                val kept = member()?.let { File(folder, it).listFiles() }.orEmpty()

                for (file in kept) {
                    if (file.name.startsWith(prefix)) {
                        file.delete()
                    }
                }
            }
        }
    }

    suspend fun clearStory(storyId: String) {
        clear(storyKey(storyId))
        clearStarting("chapter-$storyId-")
    }

    private fun file(key: String): File? = member()?.let { File(File(folder, it), "$key.json") }
}

@Module
@InstallIn(SingletonComponent::class)
object WriteModule {
    @Provides
    @Singleton
    fun unsavedStore(@ApplicationContext context: Context, lastMember: LastMember): UnsavedStore =
        UnsavedStore(File(context.noBackupFilesDir, "unsaved"), lastMember::id, Instant::now)
}
