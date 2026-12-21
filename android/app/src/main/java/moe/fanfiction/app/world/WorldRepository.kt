package moe.fanfiction.app.world

import android.content.Context
import androidx.core.content.edit
import dagger.hilt.android.qualifiers.ApplicationContext
import java.time.Instant
import java.time.format.DateTimeParseException
import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.WorldApi
import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.LorePageDto
import moe.fanfiction.app.net.dto.LoreRowDto
import moe.fanfiction.app.net.dto.PairingKindDto
import moe.fanfiction.app.net.dto.PairingRowDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart

private const val SEEN_ANNOUNCEMENT = "announcement-seen"
private const val SEEN_ANNOUNCEMENT_POSTED = "announcement-seen-posted"

fun isLater(posted: String, seen: String): Boolean = try {
    seen.isEmpty() || Instant.parse(posted) > Instant.parse(seen)
} catch (_: DateTimeParseException) {
    true
}

@Singleton
class WorldRepository @Inject constructor(
    private val api: WorldApi,
    private val calls: SiteCalls,
    private val shelf: ShelfChanges,
    @ApplicationContext context: Context,
) {
    private val preferences = context.getSharedPreferences("reader", Context.MODE_PRIVATE)

    suspend fun character(id: String): Result<CharacterProfileDto> = calls.call { api.character(id) }

    suspend fun pairings(characterId: String, search: String, limit: Int, offset: Int): Result<Page<PairingRowDto>> =
        calls.call { api.pairings(characterId, search.ifEmpty { null }, limit, offset) }.map { (val pairings, val total) -> Page(pairings, total) }

    suspend fun followPairing(characterId: String, pairing: PairingRowDto): Result<Unit> =
        calls.call { api.followPairing(characterId, pairing.partnerId, PairingKindDto(pairing.kind)) }.onSuccess { shelf.changed(ShelfPart.Following) }

    suspend fun series(id: String): Result<SeriesDto> = calls.call { api.series(id) }

    suspend fun universes(search: String, limit: Int, offset: Int): Result<Page<UniverseRowDto>> =
        calls.call { api.universes(search.ifEmpty { null }, limit, offset) }.map { (val universes, val total) -> Page(universes, total) }

    suspend fun lore(universeId: String): Result<List<LoreRowDto>> = calls.call { api.lore(universeId).pages }

    suspend fun lorePage(id: String): Result<LorePageDto> = calls.call { api.lorePage(id) }

    suspend fun announcements(limit: Int, offset: Int): Result<Page<AnnouncementDto>> =
        calls.call { api.announcements(limit, offset) }.map { (val announcements, val total) -> Page(announcements, total) }

    suspend fun announcement(id: String): Result<AnnouncementDto> = calls.call { api.announcement(id) }

    suspend fun hasNewAnnouncement(): Result<Boolean> =
        calls.call { api.latestAnnouncement().announcement }.map { it != null && it.id != preferences.getString(SEEN_ANNOUNCEMENT, null) }

    suspend fun sawLatestAnnouncement() {
        calls.call { api.latestAnnouncement().announcement }.onSuccess { latest ->
            if (latest != null) {
                sawAnnouncement(latest)
            }
        }
    }

    fun sawAnnouncement(announcement: AnnouncementDto) {
        val seen = preferences.getString(SEEN_ANNOUNCEMENT_POSTED, null).orEmpty()

        if (isLater(announcement.createdAt, seen)) {
            preferences.edit {
                putString(SEEN_ANNOUNCEMENT, announcement.id)
                putString(SEEN_ANNOUNCEMENT_POSTED, announcement.createdAt)
            }
        }
    }
}
