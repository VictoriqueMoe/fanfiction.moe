package moe.fanfiction.app.help

import androidx.annotation.StringRes
import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.R
import moe.fanfiction.app.net.HelpApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.UserDto

const val SOURCE_CODE = "https://github.com/VictoriqueMoe/fanfiction.moe"
const val COMIC_VINE = "https://comicvine.gamespot.com/"
const val TVMAZE = "https://www.tvmaze.com/"

enum class HelpPage(val slug: String, @StringRes val title: Int, val file: String = slug) {
    About("about", R.string.help_page_about),
    Help("help", R.string.help_page_help, "help-android"),
    Terms("terms", R.string.help_page_terms),
    Privacy("privacy", R.string.help_page_privacy),
    ContentPolicy("content-policy", R.string.help_page_content_policy),
}

fun helpPageOf(slug: String): HelpPage = HelpPage.entries.firstOrNull { it.slug == slug } ?: HelpPage.About

@Singleton
class HelpRepository @Inject constructor(private val api: HelpApi, private val calls: SiteCalls) {
    suspend fun page(page: HelpPage): Result<String> = calls.call { api.page(page.file).string() }

    suspend fun staff(): Result<List<UserDto>> = calls.call { api.staff() }
}
