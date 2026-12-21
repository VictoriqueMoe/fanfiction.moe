package moe.fanfiction.app.help

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.HelpRoute
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.people.roleName
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.world.markdownHtml

private val sides = Modifier.padding(horizontal = 16.dp)

data class HelpState(
    val page: HelpPage,
    val body: List<Block>? = null,
    val problem: Throwable? = null,
    val staff: List<UserDto> = emptyList(),
    val staffProblem: Throwable? = null,
    val viewerId: String? = null,
    val siteVersion: String = "",
)

@HiltViewModel
class HelpViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val help: HelpRepository,
    private val site: SiteRepository,
    private val account: AccountRepository,
) : ViewModel() {
    private val page = helpPageOf(saved.toRoute<HelpRoute>().slug)
    private val _state = MutableStateFlow(HelpState(page))

    val state: StateFlow<HelpState> = _state

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null, staffProblem = null) }

        viewModelScope.launch {
            help.page(page)
                .onSuccess { text ->
                    val body = withContext(Dispatchers.Default) { richText(markdownHtml(text), BuildConfig.BASE_URL) }

                    _state.update { it.copy(body = body) }
                }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }

        if (page == HelpPage.About) {
            viewModelScope.launch {
                val version = (site.info.value ?: site.refresh().getOrNull())?.version.orEmpty()
                val staff = help.staff()

                _state.update {
                    it.copy(
                        staff = staff.getOrDefault(emptyList()),
                        staffProblem = staff.exceptionOrNull(),
                        viewerId = (account.reader.value as? Account.Member)?.user?.id,
                        siteVersion = version,
                    )
                }
            }
        }
    }
}

@Composable
fun HelpScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: HelpViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val page, val body, val problem, val staff, val staffProblem, val viewerId, val siteVersion) = state

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(page.title), Site.colours.butter, onBack)
        LazyColumn(
            contentPadding = PaddingValues(top = 14.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
            modifier = Modifier.fillMaxSize().navigationBarsPadding(),
        ) {
            when {
                problem != null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                body == null -> item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
                else -> items(body) { block -> BlockView(block, SiteText.body, sides) }
            }
            if (staff.isNotEmpty()) {
                item(key = "staff") { Staff(staff, viewerId, onOpen) }
            }
            if (staffProblem != null && problem == null) {
                item(key = "staff problem") {
                    Column(sides, verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Text(textOf(formProblem(staffProblem, words(R.string.help_staff_not_loaded))), color = Site.colours.danger)
                        SiteButton(stringResource(R.string.try_again), model::load, primary = false, small = true)
                    }
                }
            }
            item(key = "more") { MorePages(page, onOpen) }
            if (page == HelpPage.About) {
                item(key = "credits") { Credits(siteVersion) }
            }
        }
    }
}

@Composable
private fun Staff(staff: List<UserDto>, viewerId: String?, onOpen: (Destination) -> Unit) {
    TapedNote(sides) {
        Text(stringResource(R.string.help_the_staff), style = SiteText.heading)
        for ((val id, val username, val displayName, val role) in staff) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), itemVerticalAlignment = Alignment.CenterVertically) {
                TextButton(displayName.ifEmpty { username }, { onOpen(Destination.Profile(username)) })
                Text(textOf(roleName(role)), style = SiteText.hand, color = Site.colours.muted)
                if (viewerId != null && viewerId != id) {
                    TextButton(stringResource(R.string.help_write_a_letter), { onOpen(Destination.LetterTo(id)) })
                }
            }
        }
    }
}

@Composable
private fun MorePages(here: HelpPage, onOpen: (Destination) -> Unit) {
    TapedNote(sides, fill = Site.colours.mint) {
        Text(stringResource(R.string.help_more_pages), style = SiteText.heading)
        for (page in HelpPage.entries) {
            if (page == here) {
                Text(stringResource(page.title), modifier = Modifier.padding(vertical = 10.dp))
            } else {
                TextButton(stringResource(page.title), { onOpen(Destination.Help(page.slug)) })
            }
        }
    }
}

@Composable
private fun Credits(siteVersion: String) {
    val links = LocalUriHandler.current

    Column(sides, verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(stringResource(R.string.help_never_sold))
        TextButton(stringResource(R.string.help_source_code), { links.openUri(SOURCE_CODE) })
        TextButton(stringResource(R.string.help_comic_vine), { links.openUri(COMIC_VINE) })
        TextButton(stringResource(R.string.help_tvmaze), { links.openUri(TVMAZE) })
        if (siteVersion.isNotEmpty()) {
            Text(stringResource(R.string.help_site_version, siteVersion), style = SiteText.hand, color = Site.colours.muted)
        }
        Text(stringResource(R.string.help_app_version, BuildConfig.VERSION_NAME), style = SiteText.hand, color = Site.colours.muted)
    }
}
