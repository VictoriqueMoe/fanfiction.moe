package moe.fanfiction.app.story

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import moe.fanfiction.app.account.CurrentReader
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterRefDto
import moe.fanfiction.app.net.dto.InspirationDto
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadingItemDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.StoryListDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart

private const val RECENT_STORIES = 12

fun StoryListDto.toPage(): Page<StoryDto> = Page(fanfics, total, hiddenCount, totalCapped, hiddenCapped)

data class Placed(val storyId: String, val place: ReadingStateDto)

private data class Copy(val memberId: String?, val storyId: String)

private data class Chapters(val copy: Copy, val chapters: Map<Int, ChapterDto>)

private fun copyFor(reader: Reader, storyId: String) = Copy((reader as? Reader.Member)?.user?.id, storyId)

fun withPlace(stories: List<StoryDto>, placed: Placed): List<StoryDto> =
    stories.map { if (it.id == placed.storyId) it.copy(viewerReading = placed.place) else it }

@Singleton
class StoryRepository @Inject constructor(
    private val api: StoryApi,
    private val calls: SiteCalls,
    private val current: CurrentReader,
    private val shelf: ShelfChanges,
) {
    private val opened = MutableStateFlow<Map<Copy, StoryDetailDto>>(emptyMap())
    private val read = MutableStateFlow<Chapters?>(null)
    private val fetching = Mutex()
    private val _placed = MutableSharedFlow<Placed>()

    val placed: SharedFlow<Placed> = _placed

    fun open(id: String): Flow<StoryDetailDto?> =
        combine(opened, current.reader) { stories, reader -> stories[copyFor(reader, id)] }.distinctUntilChanged()

    fun held(id: String): StoryDetailDto? = opened.value[copyFor(current.reader.value, id)]

    suspend fun recent(rating: String): Result<List<StoryDto>> =
        calls.call { api.stories(mapOf("rating" to rating, "sort" to "updated"), limit = RECENT_STORIES, offset = 0).fanfics }

    suspend fun list(query: Map<String, String>, limit: Int, offset: Int): Result<StoryListDto> =
        calls.call { api.stories(query, limit, offset) }

    suspend fun inProgress(): Result<List<ReadingItemDto>> = calls.call { api.reading().items }

    suspend fun story(id: String): Result<StoryDetailDto> {
        val copy = copyFor(current.reader.value, id)

        return calls.call { api.story(id) }.onSuccess { story ->
            if (opened.value[copy]?.editedAt != story.editedAt) {
                read.update { if (it?.copy == copy) null else it }
            }

            opened.update { it + (copy to story) }
        }
    }

    fun keptChapter(storyId: String, number: Int): ChapterDto? {
        val copy = copyFor(current.reader.value, storyId)

        return read.value?.takeIf { it.copy == copy }?.chapters?.get(number)
    }

    suspend fun chapter(storyId: String, number: Int): Result<ChapterDto> {
        val before = keptChapter(storyId, number)

        return fetching.withLock {
            val copy = copyFor(current.reader.value, storyId)
            val arrived = keptChapter(storyId, number)

            if (arrived != null && arrived !== before) {
                return@withLock Result.success(arrived)
            }

            calls.call { api.chapter(storyId, number) }.onSuccess { chapter ->
                read.update { Chapters(copy, (if (it?.copy == copy) it.chapters else emptyMap()) + (number to chapter)) }
            }
        }
    }

    suspend fun chapterRef(chapterId: String): Result<ChapterRefDto> = calls.call { api.chapterRef(chapterId) }

    suspend fun inspired(storyId: String, limit: Int, offset: Int): Result<Page<InspirationDto>> =
        calls.call { api.inspired(storyId, limit, offset) }.map { (val stories, val total, val hiddenCount) -> Page(stories, total, hiddenCount) }

    suspend fun savePlace(storyId: String, number: Int): Result<ReadingStateDto> =
        calls.call { api.savePlace(storyId, PlaceDto(number)) }.onSuccess { keep(storyId, it) }

    suspend fun markRead(storyId: String, number: Int): Result<ReadingStateDto> =
        calls.call { api.markRead(storyId, PlaceDto(number)) }.onSuccess { keep(storyId, it) }

    suspend fun markUnread(storyId: String, number: Int): Result<ReadingStateDto> =
        calls.call { api.markUnread(storyId, PlaceDto(number)) }.onSuccess { keep(storyId, it) }

    suspend fun forgetReading(storyId: String): Result<Unit> =
        calls.call { api.forgetReading(storyId) }.onSuccess { keep(storyId, ReadingStateDto(chapterNumber = 0, readThrough = 0)) }

    suspend fun leaveKudos(storyId: String, leave: Boolean): Result<Unit> =
        calls.call { if (leave) api.giveKudos(storyId) else api.takeBackKudos(storyId) }.onSuccess {
            change(storyId) { story ->
                if (story.viewerKudos == leave) story else story.copy(viewerKudos = leave, kudosCount = story.kudosCount + if (leave) 1 else -1)
            }
        }

    suspend fun saveBookmark(storyId: String, bookmark: BookmarkDto): Result<Unit> =
        calls.call { api.saveBookmark(storyId, bookmark) }.onSuccess { bookmarked(storyId, bookmark) }

    suspend fun removeBookmark(storyId: String): Result<Unit> {
        val removed = calls.call { api.removeBookmark(storyId) }
        val alreadyGone = removed.exceptionOrNull() is ApiError.NotFound

        return (if (alreadyGone) Result.success(Unit) else removed).onSuccess { bookmarked(storyId, null) }
    }

    fun commented(storyId: String, chapterId: String?, by: Int) {
        change(storyId) { story ->
            story.copy(
                commentCount = maxOf(0, story.commentCount + by),
                chapters = story.chapters.map { if (it.id == chapterId) it.copy(commentCount = maxOf(0, it.commentCount + by)) else it },
            )
        }
    }

    private fun bookmarked(storyId: String, bookmark: BookmarkDto?) {
        change(storyId) { story ->
            val before = if (story.viewerBookmark == null) 0 else 1
            val after = if (bookmark == null) 0 else 1

            story.copy(viewerBookmark = bookmark, bookmarkCount = story.bookmarkCount + after - before)
        }
        shelf.changed(ShelfPart.Bookmarks)
    }

    private suspend fun keep(storyId: String, place: ReadingStateDto) {
        change(storyId) { it.copy(readingProgress = place.chapterNumber, readThrough = place.readThrough) }
        shelf.changed(ShelfPart.Reading)
        _placed.emit(Placed(storyId, place))
    }

    private fun change(storyId: String, edit: (StoryDetailDto) -> StoryDetailDto) {
        val copy = copyFor(current.reader.value, storyId)

        opened.update { stories ->
            val story = stories[copy] ?: return@update stories

            stories + (copy to edit(story))
        }
    }
}
