package moe.fanfiction.app.story

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterRefDto
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadingItemDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.net.dto.StoryListDto
import moe.fanfiction.app.paging.Page

private const val RECENT_STORIES = 12

fun StoryListDto.toPage(): Page<StoryDto> = Page(fanfics, total, hiddenCount, totalCapped, hiddenCapped)

@Singleton
class StoryRepository @Inject constructor(private val api: StoryApi, private val calls: SiteCalls) {
    private val opened = MutableStateFlow<Map<String, StoryDetailDto>>(emptyMap())

    fun open(id: String): Flow<StoryDetailDto?> = opened.map { it[id] }.distinctUntilChanged()

    fun held(id: String): StoryDetailDto? = opened.value[id]

    suspend fun recent(rating: String): Result<List<StoryDto>> =
        calls.call { api.stories(mapOf("rating" to rating, "sort" to "updated"), limit = RECENT_STORIES, offset = 0).fanfics }

    suspend fun list(query: Map<String, String>, limit: Int, offset: Int): Result<StoryListDto> =
        calls.call { api.stories(query, limit, offset) }

    suspend fun inProgress(): Result<List<ReadingItemDto>> = calls.call { api.reading().items }

    suspend fun story(id: String): Result<StoryDetailDto> =
        calls.call { api.story(id) }.onSuccess { story -> opened.update { it + (id to story) } }

    suspend fun chapter(storyId: String, number: Int): Result<ChapterDto> = calls.call { api.chapter(storyId, number) }

    suspend fun chapterRef(chapterId: String): Result<ChapterRefDto> = calls.call { api.chapterRef(chapterId) }

    suspend fun savePlace(storyId: String, number: Int): Result<ReadingStateDto> =
        calls.call { api.savePlace(storyId, PlaceDto(number)) }.onSuccess { keep(storyId, it) }

    suspend fun markRead(storyId: String, number: Int): Result<ReadingStateDto> =
        calls.call { api.markRead(storyId, PlaceDto(number)) }.onSuccess { keep(storyId, it) }

    suspend fun forgetReading(storyId: String): Result<Unit> =
        calls.call { api.forgetReading(storyId) }.onSuccess { keep(storyId, ReadingStateDto(chapterNumber = 0, readThrough = 0)) }

    private fun keep(storyId: String, place: ReadingStateDto) {
        change(storyId) { it.copy(readingProgress = place.chapterNumber, readThrough = place.readThrough) }
    }

    private fun change(storyId: String, edit: (StoryDetailDto) -> StoryDetailDto) {
        opened.update { stories ->
            val story = stories[storyId] ?: return@update stories

            stories + (storyId to edit(story))
        }
    }
}
