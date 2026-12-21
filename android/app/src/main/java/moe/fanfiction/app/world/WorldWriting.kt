package moe.fanfiction.app.world

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.WriteApi
import moe.fanfiction.app.net.dto.CharacterSaveDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.LoreOrderDto
import moe.fanfiction.app.net.dto.LoreSaveDto
import moe.fanfiction.app.net.dto.NewUniverseDto
import moe.fanfiction.app.net.dto.NothingDto
import moe.fanfiction.app.net.dto.RelatedDto
import moe.fanfiction.app.net.dto.RelationshipsDto
import moe.fanfiction.app.net.dto.UniverseSaveDto
import moe.fanfiction.app.write.CoverChoice
import moe.fanfiction.app.write.UnsavedStore
import okhttp3.MultipartBody

@Singleton
class WorldWriting @Inject constructor(
    private val api: WriteApi,
    private val calls: SiteCalls,
    private val pictures: PictureFiles,
    private val unsaved: UnsavedStore,
) {
    private val _changed = MutableSharedFlow<String>()

    val changed: SharedFlow<String> = _changed

    private fun part(picture: Picture): MultipartBody.Part = MultipartBody.Part.createFormData("image", picture.name, pictures.body(picture))

    private suspend fun touched(id: String, home: String?) {
        _changed.emit(id)
        if (home != null) {
            _changed.emit(home)
        }
    }

    suspend fun saveCharacter(id: String, home: String?, character: CharacterSaveDto): Result<Unit> =
        calls.call { api.saveCharacter(id, character) }.onSuccess { touched(id, home) }

    suspend fun saveRelationships(id: String, relationships: List<RelatedDto>): Result<Unit> =
        calls.call { api.saveRelationships(id, RelationshipsDto(relationships)) }.onSuccess { _changed.emit(id) }

    suspend fun characterPicture(id: String, home: String?, picture: Picture): Result<String> =
        calls.call { api.characterPicture(id, part(picture)).imageUrl }.onSuccess { touched(id, home) }

    suspend fun deleteCharacter(id: String, home: String?): Result<Unit> = calls.call { api.deleteCharacter(id) }.onSuccess { touched(id, home) }

    suspend fun makeCanon(id: String, home: String?): Result<String> = calls.call { api.makeCanon(id, NothingDto()).id }.onSuccess { touched(id, home) }

    suspend fun startUniverse(universe: NewUniverseDto): Result<FandomDto> =
        calls.call { api.startUniverse(universe) }.onSuccess { _changed.emit(it.id) }

    suspend fun saveUniverse(id: String, universe: UniverseSaveDto): Result<Unit> =
        calls.call { api.saveUniverse(id, universe) }.onSuccess { _changed.emit(id) }

    suspend fun universeCover(id: String, cover: CoverChoice): Result<Unit> = when (cover) {
        CoverChoice.Keep -> Result.success(Unit)
        CoverChoice.Remove -> calls.call { api.removeUniverseCover(id) }
        is CoverChoice.Replace -> calls.call { api.universeCover(id, part(cover.picture)) }.map { }
    }.onSuccess { _changed.emit(id) }

    suspend fun deleteUniverse(id: String): Result<Unit> = calls.call { api.deleteUniverse(id) }.onSuccess {
        unsaved.clearStarting(lorePrefix(id))
        _changed.emit(id)
    }

    suspend fun addLore(universeId: String, page: LoreSaveDto): Result<String> =
        calls.call { api.addLore(universeId, page).id }.onSuccess { _changed.emit(universeId) }

    suspend fun saveLore(universeId: String, pageId: String, page: LoreSaveDto): Result<Unit> =
        calls.call { api.saveLore(pageId, page) }.onSuccess { touched(pageId, universeId) }

    suspend fun deleteLore(universeId: String, pageId: String): Result<Unit> = calls.call { api.deleteLore(pageId) }.onSuccess {
        unsaved.clear(loreKey(universeId, pageId))
        _changed.emit(universeId)
    }

    suspend fun orderLore(universeId: String, pageIds: List<String>): Result<Unit> =
        calls.call { api.orderLore(universeId, LoreOrderDto(pageIds)) }.onSuccess { _changed.emit(universeId) }
}
