package moe.fanfiction.app.story

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.ChapterRefDto
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadCheckDto
import moe.fanfiction.app.net.dto.ReadingItemDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.StoryDto

private const val RECENT_STORIES = 12

@Singleton
class StoryRepository @Inject constructor(private val api: StoryApi, private val calls: SiteCalls) {
    private val _open = MutableStateFlow<StoryDetailDto?>(null)

    val open: StateFlow<StoryDetailDto?> = _open

    suspend fun recent(rating: String): Result<List<StoryDto>> =
        calls.call { api.stories(rating = rating, sort = "updated", limit = RECENT_STORIES).fanfics }

    suspend fun inProgress(): Result<List<ReadingItemDto>> = calls.call { api.reading().items }

    suspend fun story(id: String): Result<StoryDetailDto> = calls.call { api.story(id) }.onSuccess { _open.value = it }

    suspend fun chapter(storyId: String, number: Int): Result<ChapterDto> = calls.call { api.chapter(storyId, number) }

    suspend fun chapterRef(chapterId: String): Result<ChapterRefDto> = calls.call { api.chapterRef(chapterId) }

    suspend fun savePlace(storyId: String, number: Int): Result<ReadingStateDto> =
        calls.call { api.savePlace(storyId, PlaceDto(number)) }.onSuccess { keep(storyId, it) }

    suspend fun markRead(storyId: String, number: Int): Result<ReadingStateDto> =
        calls.call { api.markRead(storyId, PlaceDto(number)) }.onSuccess { keep(storyId, it) }

    suspend fun forgetReading(storyId: String): Result<Unit> =
        calls.call { api.forgetReading(storyId) }.onSuccess { keep(storyId, ReadingStateDto(chapterNumber = 0, readThrough = 0)) }

    suspend fun languages(): Result<List<LanguageDto>> = calls.call { api.languages().languages }

    suspend fun passReadCheck(token: String): Result<Unit> = calls.call { api.passReadCheck(ReadCheckDto(token)) }

    private fun keep(storyId: String, place: ReadingStateDto) {
        _open.update { story ->
            if (story?.id != storyId) {
                return@update story
            }

            story.copy(readingProgress = place.chapterNumber, readThrough = place.readThrough)
        }
    }
}
