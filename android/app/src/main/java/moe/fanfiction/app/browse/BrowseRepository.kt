package moe.fanfiction.app.browse

import java.util.Locale
import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.net.BrowseApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.BrowseDto
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomListDto
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.SearchResultDto

private const val SUGGESTED = "fanfic,fandom,universe,character,user,announcement"
private const val PLACES = "fandom,universe,character,user,announcement"
private const val PEOPLE = "user"
private const val MOST_PEOPLE = 5
private const val PER_TYPE = 4
private const val MOST_PLACES = 8
private const val FALLBACK_LANGUAGE = "en"

@Singleton
class BrowseRepository @Inject constructor(
    private val api: BrowseApi,
    private val calls: SiteCalls,
    private val site: SiteRepository,
    private val current: CurrentAccount,
) {
    private var knownLanguages: List<LanguageDto>? = null
    private var knownGenres: List<String>? = null

    suspend fun browse(): Result<BrowseDto> = calls.call { api.browse() }

    suspend fun fandoms(kind: String, letter: String, sort: StorySort, search: String, limit: Int, offset: Int): Result<FandomListDto> {
        val query = buildMap {
            put("sort", sort.by)
            put("dir", if (sort.ascending) "asc" else "desc")
            put("limit", "$limit")
            put("offset", "$offset")
            if (letter.isNotEmpty()) {
                put("letter", letter)
            }
            if (search.isNotEmpty()) {
                put("search", search)
            }
        }

        return calls.call { api.fandoms(kind, query) }
    }

    suspend fun fandom(id: String): Result<FandomDto> = calls.call { api.fandom(id) }

    suspend fun cast(fandomId: String): Result<List<CastMemberDto>> = calls.call { api.cast(fandomId).characters }

    suspend fun languages(): Result<List<LanguageDto>> =
        knownLanguages?.let { Result.success(it) } ?: site.languages().onSuccess { knownLanguages = it }

    suspend fun genres(): Result<List<String>> =
        knownGenres?.let { Result.success(it) } ?: calls.call { api.genres().genres }.onSuccess { knownGenres = it }

    suspend fun suggestions(text: String): Result<List<SearchResultDto>> =
        calls.call { api.suggestions(text, SUGGESTED, PER_TYPE, searchLanguage()).results }

    suspend fun people(text: String): Result<List<SearchResultDto>> =
        calls.call { api.suggestions(text, PEOPLE, MOST_PEOPLE, searchLanguage()).results }

    suspend fun places(text: String): Result<List<SearchResultDto>> =
        calls.call { api.places(text, PLACES, MOST_PLACES, searchLanguage()).results }

    private suspend fun searchLanguage(): String {
        val chosen = (current.reader.value as? Account.Member)?.user?.private?.defaultLanguage.orEmpty()

        if (chosen.isNotEmpty()) {
            return chosen
        }

        val known = languages().getOrDefault(emptyList()).map { it.code }

        return Locale.getDefault().language.takeIf { it in known } ?: FALLBACK_LANGUAGE
    }
}
