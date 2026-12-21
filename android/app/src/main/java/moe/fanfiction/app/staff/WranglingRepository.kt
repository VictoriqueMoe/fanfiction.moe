package moe.fanfiction.app.staff

import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StaffApi
import moe.fanfiction.app.net.dto.CategoryIdDto
import moe.fanfiction.app.net.dto.CharacterMatchDto
import moe.fanfiction.app.net.dto.FiledStoryDto
import moe.fanfiction.app.net.dto.IntoDto
import moe.fanfiction.app.net.dto.MediaTypeDto
import moe.fanfiction.app.net.dto.MoveStoriesDto
import moe.fanfiction.app.net.dto.MoveToDto
import moe.fanfiction.app.net.dto.NameDto
import moe.fanfiction.app.net.dto.NothingDto
import moe.fanfiction.app.net.dto.SelectionDto
import moe.fanfiction.app.net.dto.StoryCharactersAskDto
import moe.fanfiction.app.net.dto.StoryCharactersDto
import moe.fanfiction.app.net.dto.WaitingCharacterDto
import moe.fanfiction.app.net.dto.WaitingFandomDto
import moe.fanfiction.app.paging.Page

enum class Approval(val address: String) {
    Canon("approve"),
    FanMade("approve-fan-made"),
    Own("make-original"),
}

@Singleton
class WranglingRepository @Inject constructor(private val api: StaffApi, private val calls: SiteCalls) {
    suspend fun fandoms(search: String, limit: Int, offset: Int): Result<Page<WaitingFandomDto>> =
        calls.call { api.waitingFandoms(search.ifEmpty { null }, limit, offset) }.map { (val categories, val total) -> Page(categories, total) }

    suspend fun characters(search: String, limit: Int, offset: Int): Result<Page<WaitingCharacterDto>> =
        calls.call { api.waitingCharacters(search.ifEmpty { null }, limit, offset) }.map { (val characters, val total) -> Page(characters, total) }

    suspend fun approveFandom(id: String): Result<Unit> = calls.call { api.approveFandom(id, NothingDto()) }

    suspend fun renameFandom(id: String, name: String): Result<Unit> = calls.call { api.renameFandom(id, NameDto(name)) }

    suspend fun setMediaType(id: String, mediaType: String): Result<Unit> = calls.call { api.setMediaType(id, MediaTypeDto(mediaType)) }

    suspend fun mergeFandom(id: String, into: String): Result<Unit> = calls.call { api.mergeFandom(id, IntoDto(into)) }

    suspend fun rejectFandom(id: String, moveTo: String): Result<Unit> = calls.call { api.rejectFandom(id, MoveToDto(moveTo)) }

    suspend fun approveCharacter(id: String, approval: Approval): Result<Unit> = calls.call { api.approveCharacter(id, approval.address, NothingDto()) }

    suspend fun renameCharacter(id: String, name: String): Result<Unit> = calls.call { api.renameCharacter(id, NameDto(name)) }

    suspend fun moveCharacter(id: String, fandomId: String): Result<Unit> = calls.call { api.moveCharacter(id, CategoryIdDto(fandomId)) }

    suspend fun mergeCharacter(id: String, into: String): Result<Unit> = calls.call { api.mergeCharacter(id, IntoDto(into)) }

    suspend fun rejectCharacter(id: String): Result<Unit> = calls.call { api.rejectCharacter(id, NothingDto()) }

    suspend fun filedStories(fandomId: String, author: String, search: String, limit: Int, offset: Int): Result<Page<FiledStoryDto>> =
        calls.call { api.filedStories(fandomId, author.ifEmpty { null }, search.ifEmpty { null }, limit, offset) }.map { (val stories, val total) -> Page(stories, total) }

    suspend fun storyCharacters(fandomId: String, selection: SelectionDto, targetId: String): Result<StoryCharactersDto> =
        calls.call { api.storyCharacters(fandomId, StoryCharactersAskDto(selection, targetId)) }

    suspend fun moveStories(fandomId: String, selection: SelectionDto, targetId: String, matches: List<CharacterMatchDto>): Result<Int> =
        calls.call { api.moveStories(fandomId, MoveStoriesDto(selection, targetId, matches)).moved }
}
