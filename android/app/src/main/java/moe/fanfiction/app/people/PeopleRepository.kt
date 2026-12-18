package moe.fanfiction.app.people

import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.browse.StorySort
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.follow.FollowRepository
import moe.fanfiction.app.follow.Followed
import moe.fanfiction.app.net.PeopleApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.ReportDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart
import moe.fanfiction.app.shelf.ShelfRequest
import moe.fanfiction.app.story.toPage

@Singleton
class PeopleRepository @Inject constructor(
    private val api: PeopleApi,
    private val calls: SiteCalls,
    private val follows: FollowRepository,
    private val shelf: ShelfChanges,
) {
    suspend fun profile(username: String): Result<ProfileDto> = calls.call { api.profile(username) }

    suspend fun stories(request: ShelfRequest, sort: StorySort): Result<Page<StoryDto>> {
        (val username, val search, val limit, val offset) = request

        return calls.call { api.stories(username, sort.by, if (sort.ascending) "asc" else null, search, limit, offset) }.map { it.toPage() }
    }

    suspend fun universes(request: ShelfRequest): Result<Page<UniverseRowDto>> {
        (val username, val search, val limit, val offset) = request

        return calls.call { api.universes(username, search, limit, offset) }.map { (val universes, val total) -> Page(universes, total) }
    }

    suspend fun blocking(memberId: String): Result<Boolean> = calls.call { api.blockStatus(memberId).blocking }

    suspend fun block(memberId: String, block: Boolean): Result<Unit> =
        calls.call { if (block) api.block(memberId) else api.unblock(memberId) }.onSuccess {
            if (block) {
                follows.learned(Followed(FollowKind.Member, memberId), following = false)
            }
            shelf.changed(ShelfPart.Following)
            shelf.changed(ShelfPart.Bookmarks)
            shelf.changed(ShelfPart.Reading)
        }

    suspend fun report(report: ReportDto): Result<Boolean> = calls.call { api.report(report).reported }
}
