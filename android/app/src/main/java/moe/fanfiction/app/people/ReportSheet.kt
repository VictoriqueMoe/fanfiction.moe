package moe.fanfiction.app.people

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.maxLengthTrim
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import javax.inject.Inject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.ReportDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteTextArea
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import org.jsoup.nodes.Entities

private const val SOMETHING_ELSE = "Something else"
private const val LONGEST_DETAILS = 1800

val reportReasons = listOf(
    "Harassment, hate or threats" to R.string.people_reason_harassment,
    "Spam or advertising" to R.string.people_reason_spam,
    "Wrong rating or missing warnings" to R.string.people_reason_rating,
    "Copied from someone else's work" to R.string.people_reason_copied,
    "Sexual content involving minors" to R.string.people_reason_minors,
    SOMETHING_ELSE to R.string.people_reason_something_else,
)

data class ReportTarget(val type: String, val id: String, @StringRes val what: Int, val contextId: String? = null)

data class ReportingState(
    val open: ReportTarget? = null,
    val busy: Boolean = false,
    val problem: Throwable? = null,
    val sent: Boolean? = null,
)

fun reportOf(target: ReportTarget, reason: String, details: String): ReportDto {
    val written = details.trim().lines().filter { it.isNotBlank() }.joinToString("") { "<p>${Entities.escape(it.trim())}</p>" }

    return ReportDto(target.type, target.id, target.contextId, "<p>${Entities.escape(reason)}</p>$written")
}

class Reporting(private val scope: CoroutineScope, private val people: PeopleRepository) {
    private val _state = MutableStateFlow(ReportingState())

    val state: StateFlow<ReportingState> = _state

    fun open(target: ReportTarget) {
        _state.value = ReportingState(target)
    }

    fun close() {
        if (!_state.value.busy) {
            _state.value = ReportingState()
        }
    }

    fun send(reason: String, details: String) {
        val target = _state.value.open ?: return

        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, problem = null) }
        scope.launch {
            people.report(reportOf(target, reason, details))
                .onSuccess { fresh -> _state.update { it.copy(busy = false, sent = fresh) } }
                .onFailure { problem -> _state.update { it.copy(busy = false, problem = problem) } }
        }
    }
}

class ReportTools @Inject constructor(private val people: PeopleRepository) {
    fun of(scope: CoroutineScope) = Reporting(scope, people)
}

@Composable
fun ReportSheet(reporting: Reporting) {
    val state by reporting.state.collectAsStateWithLifecycle()
    (val open, val busy, val problem, val sent) = state

    when {
        open == null -> Unit
        sent != null -> SiteSheet(stringResource(R.string.people_thank_you), reporting::close) {
            Text(stringResource(if (sent) R.string.people_report_received else R.string.people_report_already))
        }
        else -> ReportForm(open, busy, problem, reporting)
    }
}

@Composable
private fun ReportForm(target: ReportTarget, busy: Boolean, problem: Throwable?, reporting: Reporting) {
    var reason by rememberSaveable(target.id) { mutableStateOf("") }
    val details = rememberTextFieldState()
    val other = reason == SOMETHING_ELSE
    val ready = reason.isNotEmpty() && (!other || details.text.isNotBlank())
    var leaving by rememberSaveable { mutableStateOf(false) }

    if (leaving) {
        ConfirmDialog(
            text = stringResource(R.string.people_leave_report_question),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.people_keep_writing),
            onYes = reporting::close,
            onNo = { leaving = false },
        )
    }

    SiteSheet(
        title = stringResource(R.string.people_report_this, stringResource(target.what)),
        onClose = reporting::close,
        foot = {
            SiteButton(
                text = stringResource(if (busy) R.string.sending else R.string.people_send_the_report),
                onClick = { reporting.send(reason, details.text.toString()) },
                modifier = Modifier,
                enabled = ready && !busy,
            )
        },
        mayClose = {
            val started = reason.isNotEmpty() || details.text.isNotBlank()

            if (started && !busy) {
                leaving = true
            }
            !started && !busy
        },
    ) {
        (val muted, val danger) = Site.colours

        Text(stringResource(R.string.people_report_private), style = SiteText.small, color = muted)
        if (problem != null) {
            Text(stringResource(R.string.people_report_not_sent, textOf(problemOf(problem).text)), color = danger)
        }
        Column(Modifier.selectableGroup()) {
            Text(stringResource(R.string.people_what_is_wrong), style = SiteText.small)
            for ([sent, label] in reportReasons) {
                SiteRadio(stringResource(label), sent == reason, { reason = sent })
            }
        }
        SiteTextArea(
            label = stringResource(if (other) R.string.people_tell_moderators else R.string.people_anything_else),
            state = details,
            limit = InputTransformation.maxLengthTrim(LONGEST_DETAILS),
        )
    }
}
