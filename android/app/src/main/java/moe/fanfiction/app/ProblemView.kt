package moe.fanfiction.app

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.HumanCheck
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.siteUnreachable
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.ui.Panel
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Slant

data class Problem(val title: String, val text: String, val canRetry: Boolean = true)

fun problemOf(error: Throwable): Problem = when (error) {
    is ApiError.Offline -> Problem("No connection", "Check your internet, then try again.")
    is ApiError.Maintenance -> Problem("Back soon", "The site is being worked on. Try again in a little while.")
    is ApiError.ReadLimit -> Problem(
        title = "Reading limit reached",
        text = "You have reached today's reading limit, which stops anyone copying the whole archive. It resets within a day.",
    )
    is ApiError.SignedOut -> Problem("You are logged out", "Log in again to carry on.", canRetry = false)
    is ApiError.Banned -> Problem("Your account has been banned", "You can no longer use this account.", canRetry = false)
    is ApiError.Locked -> Problem("Your account is locked", "You can read, but not change anything.", canRetry = false)
    is ApiError.EmailUnverified -> Problem("Verify your email", "Use the link in the email the site sent you, then try again.")
    is ApiError.NotFound -> Problem("Not found", "It may have been deleted, or it is only for members.", canRetry = false)
    else -> Problem("Something went wrong", error.message ?: "Try again.")
}

data class ReadCheckState(val siteKey: String? = null, val round: Int = 0, val problem: String? = null, val passed: Boolean = false)

@HiltViewModel
class ReadCheckViewModel @Inject constructor(private val site: SiteRepository) : ViewModel() {
    private val _state = MutableStateFlow(ReadCheckState())

    val state: StateFlow<ReadCheckState> = _state

    init {
        viewModelScope.launch {
            val info = site.info.value ?: site.refresh().getOrNull()
            _state.update { it.copy(siteKey = info?.turnstileSiteKey, problem = if (info == null) "The check could not load." else null) }
        }
    }

    fun answer(token: String) {
        viewModelScope.launch {
            site.passReadCheck(token)
                .onSuccess { _state.update { it.copy(passed = true, problem = null) } }
                .onFailure { _state.update { it.copy(round = it.round + 1, problem = "The check could not be confirmed. Try again.") } }
        }
    }

    fun failed() {
        _state.update { it.copy(problem = "The check could not load. Try again.") }
    }

    fun passHandled() {
        _state.update { it.copy(passed = false, round = it.round + 1) }
    }
}

@Composable
fun ProblemView(error: Throwable, onRetry: () -> Unit, onLogIn: () -> Unit, modifier: Modifier = Modifier) {
    if (error is ApiError.HumanCheckNeeded) {
        ReadCheck(onRetry, modifier)
        return
    }

    (val title, val text, val canRetry) = problemOf(error)
    val links = LocalUriHandler.current
    val downloads = siteUnreachable(error) && LocalDownloaded.current.isNotEmpty()

    ProblemPanel(title, text, modifier) {
        if (error is ApiError.SignedOut) {
            SiteButton("Log in", onLogIn)
        } else if (canRetry) {
            SiteButton("Try again", onRetry)
        }
        if (downloads) {
            SiteButton("Read your downloads", { links.openUri("${BuildConfig.BASE_URL}${Destination.Shelf(ShelfTab.Downloads.address).path}") }, primary = false)
        }
    }
}

@Composable
fun ProblemDialog(what: String, error: Throwable, onClose: () -> Unit) {
    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton("Close", onClose, primary = false) },
        text = { Text("$what ${problemOf(error).text}", color = Site.colours.ink, style = SiteText.body) },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}

@Composable
private fun ReadCheck(onPassed: () -> Unit, modifier: Modifier, model: ReadCheckViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()

    LaunchedEffect(state.passed) {
        if (state.passed) {
            model.passHandled()
            onPassed()
        }
    }

    ProblemPanel("Still reading?", "You have read a lot today. Confirm you are a person to keep going.", modifier) {
        state.problem?.let { Text(it, color = Site.colours.danger) }
        state.siteKey?.let { siteKey ->
            key(state.round) {
                HumanCheck(siteKey, BuildConfig.SITE_ORIGIN,model::answer, model::failed)
            }
        }
    }
}

@Composable
private fun ProblemPanel(title: String, text: String, modifier: Modifier, actions: @Composable () -> Unit) {
    Panel(Site.colours.butter, modifier.fillMaxWidth(), Slant(topRight = 16.dp)) {
        Column(Modifier.padding(start = 16.dp, end = 16.dp, top = 24.dp, bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(title, style = SiteText.heading, modifier = Modifier.semantics { heading() })
            Text(text)
            actions()
        }
    }
}
