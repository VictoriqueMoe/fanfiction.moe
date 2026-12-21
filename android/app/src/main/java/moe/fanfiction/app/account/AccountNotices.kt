package moe.fanfiction.app.account

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import java.util.Locale
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Panel
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.Slant
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private val graceDay = DateTimeFormatter.ofPattern("d MMMM yyyy", Locale.UK)

data class Notice(val title: Words, val lines: List<Words>, val canResend: Boolean = false)

data class NoticesState(val notices: List<Notice> = emptyList(), val sending: Boolean = false, val sent: Outcome? = null)

fun unverifiedWords(graceUntil: String, now: Instant, zone: ZoneId = ZoneId.systemDefault()): Words {
    val until = try {
        Instant.parse(graceUntil)
    } catch (_: DateTimeParseException) {
        null
    }

    if (until == null || !until.isAfter(now)) {
        return words(R.string.account_unverified)
    }

    return words(R.string.account_unverified_until, graceDay.format(until.atZone(zone)))
}

fun noticesFor(user: UserDto?, siteNotice: String, now: Instant): List<Notice> {
    val private = user?.private
    val site = Notice(words(R.string.account_notice), listOf(Said(siteNotice))).takeIf { siteNotice.isNotBlank() }
    val locked = user?.takeIf { it.locked }?.let { (val lockReason) ->
        val reason = words(R.string.account_lock_reason, lockReason).takeIf { lockReason.isNotBlank() }

        Notice(words(R.string.account_locked), listOfNotNull(reason, words(R.string.account_locked_line)))
    }
    val unverified = private?.takeIf { !it.emailVerified }?.let {
        Notice(words(R.string.account_verify_your_email), listOf(unverifiedWords(it.verifyGraceUntil, now)), canResend = true)
    }

    return listOfNotNull(site, locked, unverified)
}

@HiltViewModel
class AccountNoticesViewModel @Inject constructor(private val account: AccountRepository, site: SiteRepository) : ViewModel() {
    private val sending = MutableStateFlow(NoticesState())

    val state: StateFlow<NoticesState> = combine(account.reader, site.info, sending) { reader, info, sent ->
        sent.copy(notices = noticesFor((reader as? Account.Member)?.user, info?.announcementBanner.orEmpty(), Instant.now()))
    }.stateIn(viewModelScope, SharingStarted.Eagerly, NoticesState())

    fun resend() {
        if (sending.value.sending) {
            return
        }

        sending.update { it.copy(sending = true, sent = null) }

        viewModelScope.launch {
            val error = account.resendVerification().exceptionOrNull()

            sending.update {
                it.copy(
                    sending = false,
                    sent = if (error == null) Outcome(words(R.string.account_new_link_sent)) else Outcome(formProblem(error, words(R.string.account_link_not_sent)), failed = true),
                )
            }
        }
    }
}

@Composable
fun AccountNotices(modifier: Modifier = Modifier, model: AccountNoticesViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val notices, val sending, val sent) = state

    if (notices.isEmpty()) {
        return
    }

    Column(modifier, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        for ((val title, val lines, val canResend) in notices) {
            Panel(Site.colours.butter, Modifier.fillMaxWidth(), Slant(topRight = 12.dp)) {
                Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(textOf(title), fontWeight = FontWeight.Bold, modifier = Modifier.semantics { heading() })
                    for (line in lines) {
                        Text(textOf(line))
                    }
                    if (canResend) {
                        OutcomeLine(sent)
                        SiteButton(stringResource(R.string.account_send_new_link), model::resend, primary = false, enabled = !sending, small = true)
                    }
                }
            }
        }
    }
}
