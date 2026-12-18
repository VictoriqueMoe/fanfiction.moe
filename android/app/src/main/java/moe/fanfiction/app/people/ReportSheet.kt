package moe.fanfiction.app.people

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
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import javax.inject.Inject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.net.dto.ReportDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteTextArea
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import org.jsoup.nodes.Entities

private const val SOMETHING_ELSE = "Something else"
private const val LONGEST_DETAILS = 1800

val reportReasons = listOf(
    "Harassment, hate or threats",
    "Spam or advertising",
    "Wrong rating or missing warnings",
    "Copied from someone else's work",
    "Sexual content involving minors",
    SOMETHING_ELSE,
)

data class ReportTarget(val type: String, val id: String, val what: String, val contextId: String? = null)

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
        sent != null -> SiteSheet("Thank you", reporting::close) {
            Text(
                if (sent) {
                    "A moderator will look at it. You will get a note when it has been dealt with."
                } else {
                    "You have already reported this, and a moderator will look at it."
                },
            )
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
            text = "Leave without sending this report?",
            yes = "Leave",
            no = "Keep writing",
            onYes = reporting::close,
            onNo = { leaving = false },
        )
    }

    SiteSheet(
        title = "Report this ${target.what}",
        onClose = reporting::close,
        foot = {
            SiteButton(
                text = if (busy) "Sending…" else "Send the report",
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

        Text("Only moderators see reports. The person you report is not told who sent it.", style = SiteText.small, color = muted)
        if (problem != null) {
            Text("The report could not be sent. ${problemOf(problem).text}", color = danger)
        }
        Column(Modifier.selectableGroup()) {
            Text("What is wrong?", style = SiteText.small)
            for (choice in reportReasons) {
                SiteRadio(choice, choice == reason, { reason = choice })
            }
        }
        SiteTextArea(
            label = if (other) "Tell the moderators what is wrong" else "Anything else (optional)",
            state = details,
            limit = InputTransformation.maxLengthTrim(LONGEST_DETAILS),
        )
    }
}
