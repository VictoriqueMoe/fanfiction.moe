package moe.fanfiction.app.shelf

import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.follow.FollowKind
import moe.fanfiction.app.net.ShelfApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.BookmarkItemDto
import moe.fanfiction.app.net.dto.FollowedListDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.story.toPage

data class ShelfRequest(val username: String, val search: String?, val limit: Int, val offset: Int)

@Singleton
class ShelfRepository @Inject constructor(private val api: ShelfApi, private val calls: SiteCalls) {
    suspend fun bookmarks(request: ShelfRequest): Result<Page<BookmarkItemDto>> {
        (val username, val search, val limit, val offset) = request

        return calls.call { api.bookmarks(username, search, limit, offset) }
            .map { (val bookmarks, val total, val hiddenCount) -> Page(bookmarks, total, hiddenCount) }
    }

    suspend fun reading(shelf: String, request: ShelfRequest): Result<Page<StoryDto>> {
        (val search, val limit, val offset) = request

        return calls.call { api.reading(shelf, search, limit, offset) }.map { it.toPage() }
    }

    suspend fun followed(kind: FollowKind, request: ShelfRequest): Result<FollowedListDto> {
        (val search, val limit, val offset) = request

        return calls.call { api.followed(kind.path, search, limit, offset) }
    }

    suspend fun series(request: ShelfRequest): Result<Page<SeriesDto>> {
        (val username, val search, val limit, val offset) = request

        return calls.call { api.series(username, search, limit, offset) }.map { (val series, val total) -> Page(series, total) }
    }
}
