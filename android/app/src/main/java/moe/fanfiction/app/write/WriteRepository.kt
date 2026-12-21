package moe.fanfiction.app.write

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.BrowseApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.WriteApi
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.ChapterSaveDto
import moe.fanfiction.app.net.dto.UrlsDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.ImportResultDto
import moe.fanfiction.app.net.dto.NewFandomDto
import moe.fanfiction.app.net.dto.NewUniverseDto
import moe.fanfiction.app.net.dto.NothingDto
import moe.fanfiction.app.net.dto.PositionDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.SeriesOrderDto
import moe.fanfiction.app.net.dto.SeriesSaveDto
import moe.fanfiction.app.net.dto.SeriesStoryDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart
import moe.fanfiction.app.net.dto.TagDto
import moe.fanfiction.app.offline.DownloadRepository
import moe.fanfiction.app.story.StoryRepository
import okhttp3.MultipartBody
import retrofit2.HttpException

const val PICK_ROWS = 8
const val FOUND = 200

sealed interface FandomCheck {
    data object Free : FandomCheck

    data class Exists(val fandom: FandomDto) : FandomCheck
}

sealed interface CoverChoice {
    data object Keep : CoverChoice

    data object Remove : CoverChoice

    data class Replace(val picture: Picture) : CoverChoice
}

data class Saved(val storyId: String, val coverProblem: Throwable? = null, val story: StoryDetailDto? = null)

@Singleton
class WriteRepository @Inject constructor(
    private val api: WriteApi,
    private val browse: BrowseApi,
    private val calls: SiteCalls,
    private val stories: StoryRepository,
    private val downloads: DownloadRepository,
    private val pictures: PictureFiles,
    private val unsaved: UnsavedStore,
    private val shelf: ShelfChanges,
) {
    private val _deleted = MutableSharedFlow<String>()
    private val _saved = MutableSharedFlow<String>()
    private val _seriesChanged = MutableSharedFlow<String>()

    val deleted: SharedFlow<String> = _deleted
    val saved: SharedFlow<String> = _saved
    val seriesChanged: SharedFlow<String> = _seriesChanged

    suspend fun kinds(): Result<List<FandomKindDto>> = calls.call { browse.browse().kinds }

    suspend fun genres(): Result<List<String>> = calls.call { browse.genres().genres }

    suspend fun fandom(id: String): Result<FandomDto> = calls.call { browse.fandom(id) }

    suspend fun writtenIn(): Result<List<FandomDto>> = calls.call { api.writtenIn(PICK_ROWS).categories }

    suspend fun search(text: String, types: String, parents: String? = null): Result<List<SearchResultDto>> =
        calls.call { api.search(text, types, parents, PICK_ROWS).results }

    suspend fun fandomOfTitle(kind: String, externalId: String): Result<FandomDto> = calls.call { api.fandomOfTitle(kind, externalId, NothingDto()) }

    suspend fun linkToTitle(fandomId: String): Result<FandomDto> = calls.call { api.linkToTitle(fandomId, NothingDto()) }

    suspend fun checkFandom(name: String, mediaType: String, differentWork: Boolean): Result<FandomCheck> = calls.call {
        val answer = api.checkFandom(NewFandomDto(name, mediaType, differentWork))
        val existing = answer.body()

        when {
            answer.code() == FOUND && existing != null -> FandomCheck.Exists(existing)
            answer.isSuccessful -> FandomCheck.Free
            else -> throw HttpException(answer)
        }
    }

    suspend fun universes(): Result<List<FandomDto>> = calls.call { api.universes().universes }

    suspend fun cast(fandomIds: List<String>): Result<List<CastMemberDto>> = calls.call { api.cast(fandomIds.joinToString(",")).characters }

    suspend fun ownCharacters(): Result<List<CastMemberDto>> = calls.call { api.ownCharacters().characters }

    suspend fun tags(text: String): Result<List<TagDto>> = calls.call { api.tags(text, PICK_ROWS).tags }

    suspend fun pendingCharacters(storyId: String): Result<List<String>> = calls.call { api.pendingCharacters(storyId).names }

    suspend fun clearPendingCharacters(storyId: String): Result<Unit> = calls.call { api.clearPendingCharacters(storyId) }

    suspend fun startUniverse(name: String): Result<FandomDto> = calls.call { api.startUniverse(NewUniverseDto(name)) }

    suspend fun save(storyId: String?, form: StoryForm, status: String, cover: CoverChoice): Result<Saved> {
        val story = storySave(form, existingCategoryIds(form), status, creating = storyId == null)
        val id = if (storyId == null) {
            calls.call { api.create(story).id }
        } else {
            calls.call { api.update(storyId, story) }.map { storyId }
        }.getOrElse { return Result.failure(it) }
        val coverProblem = saveCover(id, cover).exceptionOrNull()
        val now = stories.story(id).getOrNull()

        _saved.emit(id)

        return Result.success(Saved(id, coverProblem, now))
    }

    suspend fun saveCover(storyId: String, cover: CoverChoice): Result<Unit> = when (cover) {
        CoverChoice.Keep -> Result.success(Unit)
        CoverChoice.Remove -> calls.call { api.removeCover(storyId) }
        is CoverChoice.Replace -> calls.call {
            api.cover(storyId, MultipartBody.Part.createFormData("image", cover.picture.name, pictures.body(cover.picture)))
        }.map { }
    }

    suspend fun delete(storyId: String): Result<Unit> = calls.call { api.delete(storyId) }.onSuccess {
        downloads.remove(storyId)
        unsaved.clearStory(storyId)
        _deleted.emit(storyId)
    }

    suspend fun place(storyId: String, position: Int): Result<Unit> = calls.call { api.place(storyId, PositionDto(position)) }

    suspend fun uploadPicture(picture: Picture): Result<String> =
        calls.call { api.picture(MultipartBody.Part.createFormData("image", picture.name, pictures.body(picture))).imageUrl }

    suspend fun keptPictures(addresses: List<String>): Result<List<String>> = calls.call { api.keptPictures(UrlsDto(addresses)).urls }

    suspend fun addChapter(storyId: String, chapter: ChapterSaveDto): Result<Unit> =
        calls.call { api.addChapter(storyId, chapter) }.map { changedStory(storyId) }

    suspend fun saveChapter(storyId: String, chapterId: String, chapter: ChapterSaveDto): Result<Unit> =
        calls.call { api.saveChapter(chapterId, chapter) }.map { changedStory(storyId) }

    suspend fun deleteChapter(storyId: String, chapterId: String): Result<Unit> =
        calls.call { api.deleteChapter(chapterId) }.map { changedStory(storyId) }

    private suspend fun changedStory(storyId: String) {
        stories.story(storyId)
        _saved.emit(storyId)
    }

    suspend fun importStories(parts: List<MultipartBody.Part>): Result<ImportResultDto> = calls.call { api.import(parts) }

    suspend fun saveSeries(seriesId: String?, series: SeriesSaveDto, cover: CoverChoice): Result<Saved> {
        val id = if (seriesId == null) {
            calls.call { api.startSeries(series).id }
        } else {
            calls.call { api.saveSeries(seriesId, series) }.map { seriesId }
        }.getOrElse { return Result.failure(it) }
        val coverProblem = when (cover) {
            CoverChoice.Keep -> null
            CoverChoice.Remove -> calls.call { api.removeSeriesCover(id) }.exceptionOrNull()
            is CoverChoice.Replace -> calls.call {
                api.seriesCover(id, MultipartBody.Part.createFormData("image", cover.picture.name, pictures.body(cover.picture)))
            }.exceptionOrNull()
        }

        touchedSeries(id)

        return Result.success(Saved(id, coverProblem))
    }

    suspend fun deleteSeries(seriesId: String): Result<Unit> = calls.call { api.deleteSeries(seriesId) }.onSuccess { touchedSeries(seriesId) }

    suspend fun addToSeries(seriesId: String, storyId: String): Result<Unit> =
        calls.call { api.addToSeries(seriesId, SeriesStoryDto(storyId)) }.onSuccess { changedSeries(seriesId, storyId) }

    suspend fun takeOutOfSeries(seriesId: String, storyId: String): Result<Unit> =
        calls.call { api.takeOutOfSeries(seriesId, storyId) }.onSuccess { changedSeries(seriesId, storyId) }

    suspend fun orderSeries(seriesId: String, storyIds: List<String>): Result<Unit> =
        calls.call { api.orderSeries(seriesId, SeriesOrderDto(storyIds)) }.onSuccess { touchedSeries(seriesId) }

    private suspend fun changedSeries(seriesId: String, storyId: String) {
        stories.story(storyId)
        touchedSeries(seriesId)
    }

    private suspend fun touchedSeries(seriesId: String) {
        shelf.changed(ShelfPart.Series)
        _seriesChanged.emit(seriesId)
    }
}
