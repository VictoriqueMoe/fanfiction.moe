package moe.fanfiction.app.offline

import android.content.Context
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import dagger.hilt.EntryPoint
import dagger.hilt.InstallIn
import dagger.hilt.android.EntryPointAccessors
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.account.LastMember
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.siteUnreachable

private const val SENDING = "reading places"

class PlaceSender @Inject constructor(@ApplicationContext private val context: Context) {
    fun later() {
        val send = OneTimeWorkRequestBuilder<PlaceSendWorker>()
            .setConstraints(Constraints(requiredNetworkType = NetworkType.CONNECTED))
            .build()

        WorkManager.getInstance(context).enqueueUniqueWork(SENDING, ExistingWorkPolicy.APPEND_OR_REPLACE, send)
    }
}

class PlaceSendWorker(context: Context, parameters: WorkerParameters) : CoroutineWorker(context, parameters) {
    @EntryPoint
    @InstallIn(SingletonComponent::class)
    interface Tools {
        fun account(): AccountRepository

        fun places(): ReadingPlaces
    }

    override suspend fun doWork(): Result {
        val tools = EntryPointAccessors.fromApplication<Tools>(applicationContext)

        tools.account().known().onFailure {
            return if (siteUnreachable(it)) Result.retry() else Result.failure()
        }

        return if (tools.places().send()) Result.success() else Result.retry()
    }
}

fun stateOf(row: PlaceRow): ReadingStateDto = ReadingStateDto(row.chapterNumber, row.readThrough)

fun waiting(row: PlaceRow): Boolean = row.unsentPlace || row.unsentRead.isNotEmpty()

fun placeOf(storyId: String, memberId: String, state: ReadingStateDto): PlaceRow = PlaceRow(
    storyId = storyId,
    memberId = memberId,
    chapterId = "",
    chapterNumber = state.chapterNumber,
    readThrough = state.readThrough,
    unsentPlace = false,
    unsentRead = "",
)

fun openedOffline(before: PlaceRow?, storyId: String, memberId: String, chapterId: String, number: Int): PlaceRow = PlaceRow(
    storyId = storyId,
    memberId = memberId,
    chapterId = chapterId,
    chapterNumber = number,
    readThrough = maxOf(before?.readThrough ?: 0, number - 1),
    unsentPlace = true,
    unsentRead = before?.unsentRead.orEmpty(),
)

fun finishedOffline(before: PlaceRow?, storyId: String, memberId: String, chapterId: String, number: Int): PlaceRow? {
    if (before != null && before.readThrough >= number) {
        return null
    }

    val place = before ?: placeOf(storyId, memberId, ReadingStateDto(number, number))

    return place.copy(readThrough = number, unsentRead = chapterId)
}

fun afterAnswer(before: PlaceRow?, answered: PlaceRow, newPlace: Boolean): PlaceRow {
    if (before == null) {
        return answered
    }

    val keepsPlace = before.unsentPlace && !newPlace
    val keepsRead = before.unsentRead.isNotEmpty() && before.readThrough > answered.readThrough
    val place = if (keepsPlace) before else answered

    return place.copy(
        readThrough = if (keepsPlace || keepsRead) maxOf(before.readThrough, answered.readThrough) else answered.readThrough,
        unsentPlace = keepsPlace,
        unsentRead = if (keepsRead) before.unsentRead else "",
    )
}

@Singleton
class ReadingPlaces @Inject constructor(
    private val api: StoryApi,
    private val calls: SiteCalls,
    private val dao: OfflineDao,
    private val member: LastMember,
    private val current: CurrentAccount,
    private val sender: PlaceSender,
) {
    private val writing = Mutex()

    fun of(memberId: String): Flow<Map<String, ReadingStateDto>> =
        dao.places(memberId).map { rows -> rows.associate { it.storyId to stateOf(it) } }

    suspend fun kept(storyId: String): ReadingStateDto? = member.id()?.let { dao.place(storyId, it) }?.let(::stateOf)

    suspend fun learned(storyId: String, state: ReadingStateDto, newPlace: Boolean) {
        val memberId = (current.reader.value as? Account.Member)?.user?.id ?: return

        writing.withLock {
            if (dao.download(storyId) == null) {
                return
            }

            val after = afterAnswer(dao.place(storyId, memberId), placeOf(storyId, memberId, state), newPlace)

            keep(after)

            if (waiting(after)) {
                sender.later()
            }
        }
    }

    suspend fun reset(storyId: String, state: ReadingStateDto) {
        val memberId = (current.reader.value as? Account.Member)?.user?.id ?: return

        writing.withLock { keep(placeOf(storyId, memberId, state)) }
    }

    suspend fun opened(storyId: String, chapterId: String, number: Int): ReadingStateDto? = queue(storyId) { memberId, before ->
        openedOffline(before, storyId, memberId, chapterId, number)
    }

    suspend fun finished(storyId: String, chapterId: String, number: Int): ReadingStateDto? = queue(storyId) { memberId, before ->
        finishedOffline(before, storyId, memberId, chapterId, number)
    }

    private suspend fun queue(storyId: String, change: (String, PlaceRow?) -> PlaceRow?): ReadingStateDto? {
        val memberId = member.id() ?: return null

        return writing.withLock {
            if (dao.download(storyId) == null) {
                return null
            }

            val before = dao.place(storyId, memberId)
            val after = change(memberId, before) ?: return before?.let(::stateOf)

            dao.save(after)
            sender.later()

            stateOf(after)
        }
    }

    suspend fun caughtUp(storyId: String, server: ReadingStateDto): ReadingStateDto {
        val memberId = (current.reader.value as? Account.Member)?.user?.id ?: return server

        return writing.withLock {
            val row = dao.place(storyId, memberId)

            if (row == null || !waiting(row)) {
                keep(placeOf(storyId, memberId, server))

                return server
            }

            send(row, server).fold(
                onSuccess = { it ?: server },
                onFailure = { if (siteUnreachable(it)) stateOf(row) else server },
            )
        }
    }

    suspend fun send(): Boolean {
        val memberId = (current.reader.value as? Account.Member)?.user?.id ?: return true

        for (found in dao.unsent(memberId)) {
            val problem = writing.withLock {
                val row = dao.place(found.storyId, memberId)?.takeIf(::waiting) ?: return@withLock null

                send(row, known = null).exceptionOrNull()
            }

            if (siteUnreachable(problem)) {
                return false
            }

            if (problem is ApiError.SignedOut) {
                return true
            }
        }

        return true
    }

    private suspend fun send(row: PlaceRow, known: ReadingStateDto?): Result<ReadingStateDto?> {
        (val storyId, val memberId, val chapterId, val unsentPlace, val unsentRead) = row
        var server = known

        if (unsentRead.isNotEmpty()) {
            val number = numberOf(storyId, unsentRead).getOrElse { return given(row, it) }

            if (number != null) {
                server = calls.call { api.markRead(storyId, PlaceDto(number)) }.getOrElse { return given(row, it) }
            }
        }

        if (unsentPlace) {
            val number = numberOf(storyId, chapterId).getOrElse { return given(row, it) }

            if (number != null && server == null && number > 1) {
                server = calls.call { api.markRead(storyId, PlaceDto(number - 1)) }.getOrElse { return given(row, it) }
            }

            if (number != null && server == null) {
                dao.save(row.copy(unsentRead = ""))

                return Result.success(null)
            }

            if (number != null && server != null && server.chapterNumber < number) {
                server = calls.call { api.savePlace(storyId, PlaceDto(number)) }.getOrElse { return given(row, it) }
            }
        }

        keep(if (server == null) row.copy(unsentPlace = false, unsentRead = "") else placeOf(storyId, memberId, server))

        return Result.success(server)
    }

    private suspend fun given(row: PlaceRow, problem: Throwable): Result<ReadingStateDto?> {
        if (!siteUnreachable(problem) && problem !is ApiError.SignedOut) {
            keep(row.copy(unsentPlace = false, unsentRead = ""))
        }

        return Result.failure(problem)
    }

    private suspend fun keep(row: PlaceRow) {
        val started = row.chapterNumber > 0 || row.readThrough > 0

        if (waiting(row) || (started && dao.download(row.storyId) != null)) {
            dao.save(row)
        } else {
            dao.forget(row.storyId, row.memberId)
        }
    }

    private suspend fun numberOf(storyId: String, chapterId: String): Result<Int?> {
        if (chapterId.isEmpty()) {
            return Result.success(null)
        }

        return calls.call { api.chapterRef(chapterId) }.fold(
            onSuccess = { (val chapterNumber, val owner = storyId) -> Result.success(chapterNumber.takeIf { owner == storyId }) },
            onFailure = { if (it is ApiError.NotFound) Result.success(null) else Result.failure(it) },
        )
    }
}
