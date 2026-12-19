package moe.fanfiction.app.offline

import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update

open class FakeOfflineDao : OfflineDao {
    val rows = MutableStateFlow<List<DownloadRow>>(emptyList())
    val kept = MutableStateFlow<List<PlaceRow>>(emptyList())

    override fun downloads(): Flow<List<DownloadRow>> = rows.map { all -> all.sortedByDescending { it.downloadedAt } }

    override fun watch(storyId: String): Flow<DownloadRow?> = rows.map { all -> all.firstOrNull { it.storyId == storyId } }

    override suspend fun download(storyId: String): DownloadRow? = rows.value.firstOrNull { it.storyId == storyId }

    override suspend fun withVisibility(visibility: String): List<DownloadRow> = rows.value.filter { it.visibility == visibility }

    override suspend fun save(row: DownloadRow) {
        rows.update { all -> all.filter { it.storyId != row.storyId } + row }
    }

    override suspend fun remove(storyId: String) {
        rows.update { all -> all.filter { it.storyId != storyId } }
    }

    override fun places(memberId: String): Flow<List<PlaceRow>> = kept.map { all -> all.filter { it.memberId == memberId } }

    override suspend fun place(storyId: String, memberId: String): PlaceRow? =
        kept.value.firstOrNull { it.storyId == storyId && it.memberId == memberId }

    override suspend fun unsent(memberId: String): List<PlaceRow> =
        kept.value.filter { it.memberId == memberId && (it.unsentPlace || it.unsentRead.isNotEmpty()) }

    override suspend fun save(place: PlaceRow) {
        kept.update { all -> all.filter { it.storyId != place.storyId || it.memberId != place.memberId } + place }
    }

    override suspend fun forget(storyId: String, memberId: String) {
        kept.update { all -> all.filter { it.storyId != storyId || it.memberId != memberId } }
    }

    override suspend fun forgetSent(storyId: String) {
        kept.update { all -> all.filter { it.storyId != storyId || it.unsentPlace || it.unsentRead.isNotEmpty() } }
    }
}
