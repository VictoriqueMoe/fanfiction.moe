package moe.fanfiction.app.offline

import android.content.ContentResolver
import android.net.Uri
import android.provider.DocumentsContract
import android.provider.OpenableColumns
import android.util.Log
import java.io.File
import java.io.FileNotFoundException
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.time.Clock
import java.util.zip.ZipException
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.getAndUpdate
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import moe.fanfiction.app.account.LastMember
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.DownloadApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.story.DRAFT
import moe.fanfiction.app.story.MEMBERS_ONLY

private const val LOG_TAG = "Downloads"
private const val EPUB = "epub"
private const val COVER = "cover"
private const val TRUNCATE = "wt"
private const val NOT_WHOLE = "It did not arrive whole. Try again."
private const val NOT_SAVED = "It could not be saved on this phone."
private const val CHANGED = "The story changed while it was downloading. Try again."
private const val BROKE = "Something went wrong on this phone. Try again."

class DownloadProblem(message: String) : Exception(message)

class DownloadFolder(val root: File, val exports: File)

data class Download(
    val story: StoryDetailDto,
    val notice: String,
    val bytes: Long,
    val downloadedAt: Long,
    val changed: Boolean,
)

enum class LostWhy {
    TurnedOff,
    Gone,
    LoggedOut,
    WritersOwn,
}

data class Lost(val storyId: String, val title: String, val why: LostWhy)

private data class Fetched(val row: DownloadRow, val story: StoryDetailDto)

fun storyOf(row: DownloadRow): StoryDetailDto = siteJson.decodeFromString(row.story)

fun anyoneMayDownload(story: StoryDetailDto): Boolean = story.allowDownload && story.status != DRAFT

fun mayDownload(story: StoryDetailDto, memberId: String?): Boolean = anyoneMayDownload(story) || (memberId != null && story.author?.id == memberId)

fun forEveryone(story: StoryDetailDto): StoryDetailDto = story.copy(
    author = if (story.anonymous) null else story.author,
    readingProgress = 0,
    readThrough = 0,
    viewerBlocked = false,
    viewerKudos = false,
    viewerBookmark = null,
    viewerSubscribed = false,
    canEdit = false,
    canAddChapter = false,
)

fun copy(from: InputStream, open: () -> OutputStream): Result<Long> {
    val buffer = ByteArray(DEFAULT_BUFFER_SIZE)
    var bytes = 0L

    from.use { source ->
        val file = try {
            open()
        } catch (_: IOException) {
            return Result.failure(DownloadProblem(NOT_SAVED))
        }

        file.use { target ->
            while (true) {
                val read = try {
                    source.read(buffer)
                } catch (_: IOException) {
                    return Result.failure(ApiError.Offline())
                }

                if (read < 0) {
                    break
                }

                try {
                    target.write(buffer, 0, read)
                } catch (_: IOException) {
                    return Result.failure(DownloadProblem(NOT_SAVED))
                }

                bytes += read
            }
        }
    }

    return Result.success(bytes)
}

@Singleton
class DownloadRepository @Inject constructor(
    private val api: DownloadApi,
    private val stories: StoryApi,
    private val calls: SiteCalls,
    private val dao: OfflineDao,
    private val folder: DownloadFolder,
    private val member: LastMember,
    private val places: ReadingPlaces,
    private val clock: Clock,
    private val resolver: ContentResolver,
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val files = Mutex()
    private val _busy = MutableStateFlow<Set<String>>(emptySet())
    private val _failed = MutableStateFlow<Map<String, Throwable>>(emptyMap())
    private val _lost = MutableStateFlow<List<Lost>>(emptyList())
    private val _exporting = MutableStateFlow<Set<String>>(emptySet())
    private val _exported = MutableStateFlow<List<Exported>>(emptyList())

    val busy: StateFlow<Set<String>> = _busy
    val failed: StateFlow<Map<String, Throwable>> = _failed
    val lost: StateFlow<List<Lost>> = _lost
    val exporting: StateFlow<Set<String>> = _exporting
    val exported: StateFlow<List<Exported>> = _exported
    val all: Flow<List<Download>> = dao.downloads().map { rows -> rows.map(::downloadOf) }.flowOn(Dispatchers.IO)

    fun watch(storyId: String): Flow<Download?> = dao.watch(storyId).map { it?.let(::downloadOf) }.flowOn(Dispatchers.IO)

    fun start(storyId: String, known: StoryDetailDto?) {
        if (storyId in _busy.getAndUpdate { it + storyId }) {
            return
        }

        _failed.update { it - storyId }
        scope.launch {
            val done = try {
                download(storyId, known)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.w(LOG_TAG, "a download broke", e)
                Result.failure(DownloadProblem(BROKE))
            } finally {
                _busy.update { it - storyId }
            }

            done.onFailure { problem -> _failed.update { it + (storyId to problem) } }
        }
    }

    fun failureSeen(storyId: String) {
        _failed.update { it - storyId }
    }

    fun lostSeen(storyId: String) {
        _lost.update { gone -> gone.filter { it.storyId != storyId } }
    }

    fun export(storyId: String, title: String, format: ExportFormat, target: Uri) {
        if (storyId in _exporting.getAndUpdate { it + storyId }) {
            scope.launch { discard(target, onlyEmpty = true) }
            return
        }

        scope.launch {
            val done = try {
                exportTo(storyId, format, target)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.w(LOG_TAG, "an export broke", e)
                Result.failure(DownloadProblem(BROKE))
            } finally {
                _exporting.update { it - storyId }
            }

            _exported.update { it + Exported(storyId, title, done.exceptionOrNull()) }
        }
    }

    fun exportSeen(seen: Exported) {
        _exported.update { it - seen }
    }

    suspend fun exportTo(storyId: String, format: ExportFormat, target: Uri): Result<Unit> = withContext(Dispatchers.IO) {
        val fetched = File(folder.exports, storyId)

        try {
            folder.exports.mkdirs()

            val body = calls.call { api.story(storyId, format.format) }.getOrElse {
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

    private fun discard(target: Uri, onlyEmpty: Boolean) {
        try {
            if (onlyEmpty && !isEmpty(target)) {
                return
            }

            DocumentsContract.deleteDocument(resolver, target)
        } catch (e: Exception) {
            Log.w(LOG_TAG, "a file that did not export whole could not be removed", e)
        }
    }

    private fun isEmpty(target: Uri): Boolean {
        val found = resolver.query(target, arrayOf(OpenableColumns.SIZE), null, null, null) ?: return false

        return found.use { it.moveToFirst() && !it.isNull(0) && it.getLong(0) == 0L }
    }

    suspend fun download(storyId: String, known: StoryDetailDto?): Result<Unit> = withContext(Dispatchers.IO) {
        val home = File(folder.root, storyId)
        val stamp = generateSequence(clock.millis()) { it + 1 }.first { !File(home, it.toString()).exists() }.toString()
        val fresh = File(home, stamp)
        val epub = File(home, "$stamp.$EPUB")
        var kept = false

        try {
            home.mkdirs()

            (val row, val story) = fetch(storyId, known, fresh, epub).getOrElse { return@withContext Result.failure(it) }

            files.withLock {
                dao.save(row)
                kept = true

                for (old in home.listFiles().orEmpty()) {
                    if (old.name != stamp) {
                        old.deleteRecursively()
                    }
                }
            }

            val reader = member.id()

            if (row.visibility == MEMBERS_ONLY && reader == null) {
                lose(row, LostWhy.LoggedOut)
            } else if (!mayDownload(story, reader)) {
                lose(row, LostWhy.WritersOwn)
            } else if (story.readingProgress > 0 || story.readThrough > 0) {
                places.learned(storyId, ReadingStateDto(story.readingProgress, story.readThrough), newPlace = false)
            }

            Result.success(Unit)
        } finally {
            epub.delete()

            if (!kept) {
                fresh.deleteRecursively()
            }
        }
    }

    private suspend fun fetch(storyId: String, known: StoryDetailDto?, fresh: File, epub: File): Result<Fetched> {
        val body = calls.call { api.story(storyId, EPUB) }.getOrElse { return Result.failure(it) }

        copy(body.byteStream(), epub::outputStream).onFailure { return Result.failure(it) }

        (val facts, val chapters, val bytes) = try {
            unpack(epub, fresh)
        } catch (_: ZipException) {
            return Result.failure(DownloadProblem(NOT_WHOLE))
        } catch (_: IOException) {
            return Result.failure(DownloadProblem(NOT_SAVED))
        }
        (val modified, val notice) = facts

        val story = if (known != null && sameMoment(modified, known.editedAt)) {
            known
        } else {
            calls.call { stories.story(storyId) }.getOrElse { return Result.failure(it) }
        }

        if (!sameMoment(modified, story.editedAt)) {
            return Result.failure(DownloadProblem(CHANGED))
        }

        if (chapters != story.chapters.size) {
            return Result.failure(DownloadProblem(NOT_WHOLE))
        }

        val row = DownloadRow(
            storyId = storyId,
            story = siteJson.encodeToString(forEveryone(story)),
            editedAt = story.editedAt,
            visibility = story.visibility,
            notice = notice,
            folder = fresh.name,
            bytes = bytes + cover(story, fresh),
            downloadedAt = clock.millis(),
            changed = false,
        )

        return Result.success(Fetched(row, story))
    }

    private suspend fun cover(story: StoryDetailDto, into: File): Long {
        val address = (story.coverThumbnailUrl ?: story.coverImageUrl)?.takeIf { it.startsWith("/") && !it.startsWith("//") } ?: return 0
        val body = calls.call { api.picture(address) }.getOrElse { return 0 }
        val file = File(into, COVER)

        return copy(body.byteStream(), file::outputStream).getOrElse {
            file.delete()

            0
        }
    }

    suspend fun remove(storyId: String) {
        withContext(Dispatchers.IO) {
            dao.remove(storyId)
            dao.forgetSent(storyId)
            File(folder.root, storyId).deleteRecursively()
        }
    }

    suspend fun removeMembersOnly() {
        for (row in dao.withVisibility(MEMBERS_ONLY)) {
            lose(row, LostWhy.LoggedOut)
        }
    }

    suspend fun removeWritersOwn() {
        for (row in dao.downloads().first()) {
            if (!anyoneMayDownload(storyOf(row))) {
                lose(row, LostWhy.WritersOwn)
            }
        }
    }

    suspend fun tidy() {
        withContext(Dispatchers.IO) {
            files.withLock {
                val folders = dao.downloads().first().associate { it.storyId to it.folder }

                for (home in folder.root.listFiles().orEmpty()) {
                    val kept = folders[home.name]

                    if (home.name in _busy.value) {
                        continue
                    }

                    if (kept == null) {
                        home.deleteRecursively()
                        continue
                    }

                    for (other in home.listFiles().orEmpty()) {
                        if (other.name != kept) {
                            other.deleteRecursively()
                        }
                    }
                }
            }

            for (fetched in folder.exports.listFiles().orEmpty()) {
                if (fetched.name !in _exporting.value) {
                    fetched.delete()
                }
            }
        }
    }

    suspend fun seen(story: StoryDetailDto) {
        val row = dao.download(story.id) ?: return

        if (!mayDownload(story, member.id())) {
            lose(row, LostWhy.TurnedOff)
            return
        }

        files.withLock {
            val now = dao.download(story.id) ?: return
            (val keptAt = editedAt, val keptFor = visibility, val marked = changed) = now
            val kept = storyOf(now)
            val changed = keptAt != story.editedAt
            val sameRules = kept.allowDownload == story.allowDownload && kept.status == story.status

            if (changed != marked || keptFor != story.visibility || !sameRules) {
                val known = kept.copy(allowDownload = story.allowDownload, status = story.status)

                dao.save(now.copy(story = siteJson.encodeToString(known), changed = changed, visibility = story.visibility))
            }
        }
    }

    suspend fun gone(storyId: String) {
        dao.download(storyId)?.let { lose(it, LostWhy.Gone) }
    }

    private suspend fun lose(row: DownloadRow, why: LostWhy) {
        remove(row.storyId)
        _lost.update { it + Lost(row.storyId, storyOf(row).title, why) }
    }

    suspend fun story(storyId: String): StoryDetailDto? = withContext(Dispatchers.IO) {
        val row = dao.download(storyId) ?: return@withContext null
        val place = places.kept(storyId) ?: ReadingStateDto()

        downloadOf(row).story.copy(readingProgress = place.chapterNumber, readThrough = place.readThrough)
    }

    suspend fun chapter(storyId: String, number: Int, version: String): ChapterDto? = withContext(Dispatchers.IO) {
        val row = dao.download(storyId)?.takeIf { it.editedAt == version } ?: return@withContext null
        val home = File(File(folder.root, storyId), row.folder)
        val chapters = storyOf(row).chapters
        (val id, val chapterNumber, val title, val wordCount) = chapters.getOrNull(number - 1) ?: return@withContext null

        if (chapterNumber != number) {
            return@withContext null
        }

        val xhtml = try {
            File(home, chapterFile(number)).readText()
        } catch (_: IOException) {
            return@withContext null
        }
        (val notesBefore, val body, val notesAfter) = chapterText(xhtml, chapterHeading(chapters.map { it.title }, number - 1)) { name ->
            "file://${File(File(home, PICTURES), name).absolutePath}"
        }

        ChapterDto(
            id = id,
            chapterNumber = number,
            title = title,
            body = body,
            notesBefore = notesBefore,
            notesAfter = notesAfter,
            wordCount = wordCount,
            hasPrev = number > 1,
            hasNext = number < chapters.size,
        )
    }

    private fun downloadOf(row: DownloadRow): Download {
        (val storyId, val kept = folder, val notice, val bytes, val downloadedAt, val changed) = row
        val cover = File(File(File(folder.root, storyId), kept), COVER)

        return Download(
            story = storyOf(row).copy(coverImageUrl = null, coverThumbnailUrl = if (cover.exists()) "file://${cover.absolutePath}" else null),
            notice = notice,
            bytes = bytes,
            downloadedAt = downloadedAt,
            changed = changed,
        )
    }
}
