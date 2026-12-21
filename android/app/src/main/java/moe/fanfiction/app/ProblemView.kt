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
import androidx.compose.ui.res.stringResource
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
import moe.fanfiction.app.net.unexplained
import moe.fanfiction.app.offline.DownloadProblem
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.ui.Panel
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Slant
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

data class Problem(val title: Words, val text: Words, val canRetry: Boolean = true)

fun problemOf(error: Throwable): Problem = when (error) {
    is ApiError.Offline -> Problem(words(R.string.app_problem_offline_title), words(R.string.app_problem_offline_text))
    is ApiError.Maintenance -> Problem(words(R.string.app_problem_maintenance_title), words(R.string.problem_maintenance))
    is ApiError.ReadLimit -> Problem(
        title = words(R.string.app_problem_read_limit_title),
        text = words(R.string.app_problem_read_limit_text),
    )
    is ApiError.SignedOut -> Problem(words(R.string.app_problem_signed_out_title), words(R.string.app_problem_signed_out_text), canRetry = false)
    is ApiError.Banned -> Problem(words(R.string.app_problem_banned_title), words(R.string.app_problem_banned_text), canRetry = false)
    is ApiError.Locked -> Problem(words(R.string.app_problem_locked_title), words(R.string.app_problem_locked_text), canRetry = false)
    is ApiError.EmailUnverified -> Problem(words(R.string.app_problem_email_title), words(R.string.app_problem_email_text))
    is ApiError.NotFound -> Problem(words(R.string.app_problem_not_found_title), words(R.string.app_problem_not_found_text), canRetry = false)
    is ApiError.Other -> Problem(words(R.string.app_problem_other_title), unexplained(error) ?: Said(error.message.orEmpty()))
    is DownloadProblem -> Problem(words(R.string.app_problem_other_title), words(error.words))
    else -> Problem(words(R.string.app_problem_other_title), error.message?.let(::Said) ?: words(R.string.app_problem_other_text))
}

data class ReadCheckState(val siteKey: String? = null, val round: Int = 0, val problem: Words? = null, val passed: Boolean = false)

@HiltViewModel
class ReadCheckViewModel @Inject constructor(private val site: SiteRepository) : ViewModel() {
    private val _state = MutableStateFlow(ReadCheckState())

    val state: StateFlow<ReadCheckState> = _state

    init {
        viewModelScope.launch {
            val info = site.info.value ?: site.refresh().getOrNull()
            _state.update { it.copy(siteKey = info?.turnstileSiteKey, problem = if (info == null) words(R.string.app_check_not_loaded) else null) }
        }
    }

    fun answer(token: String) {
        viewModelScope.launch {
            site.passReadCheck(token)
                .onSuccess { _state.update { it.copy(passed = true, problem = null) } }
                .onFailure { _state.update { it.copy(round = it.round + 1, problem = words(R.string.app_check_not_confirmed)) } }
        }
    }

    fun failed() {
        _state.update { it.copy(problem = words(R.string.app_check_not_loaded_try_again)) }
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

    ProblemPanel(textOf(title), textOf(text), modifier) {
        if (error is ApiError.SignedOut) {
            SiteButton(stringResource(R.string.log_in), onLogIn)
        } else if (canRetry) {
            SiteButton(stringResource(R.string.try_again), onRetry)
        }
        if (downloads) {
            SiteButton(stringResource(R.string.app_read_downloads), { links.openUri("${BuildConfig.BASE_URL}${Destination.Shelf(ShelfTab.Downloads.address).path}") }, primary = false)
        }
    }
}

@Composable
fun ProblemDialog(what: String, error: Throwable, onClose: () -> Unit) {
    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton(stringResource(R.string.close), onClose, primary = false) },
        text = { Text("$what ${textOf(problemOf(error).text)}", color = Site.colours.ink, style = SiteText.body) },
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

    ProblemPanel(stringResource(R.string.app_still_reading), stringResource(R.string.app_still_reading_text), modifier) {
        state.problem?.let { Text(textOf(it), color = Site.colours.danger) }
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
