package moe.fanfiction.app

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import moe.fanfiction.app.net.SiteApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.ReadCheckDto
import moe.fanfiction.app.net.dto.SiteInfoDto

@Singleton
class SiteRepository @Inject constructor(private val api: SiteApi, private val calls: SiteCalls) {
    private val _info = MutableStateFlow<SiteInfoDto?>(null)

    val info: StateFlow<SiteInfoDto?> = _info

    suspend fun refresh(): Result<SiteInfoDto> = calls.attempt { api.info() }.onSuccess { _info.value = it }

    suspend fun languages(): Result<List<LanguageDto>> = calls.call { api.languages().languages }

    suspend fun passReadCheck(token: String): Result<Unit> = calls.call { api.passReadCheck(ReadCheckDto(token)) }
}
