package moe.fanfiction.app.account

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.textOf

@Composable
fun TwoFactorScreen(onDone: () -> Unit, onBack: () -> Unit, model: TwoFactorViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()

    LaunchedEffect(state.done) {
        if (state.done) {
            onDone()
        }
    }

    if (state.expired) {
        AccountPage(stringResource(R.string.account_enter_security_code), stringResource(R.string.account_login_took_too_long), null, onBack) {
            SiteButton(stringResource(R.string.account_log_in_again), onBack, Modifier.fillMaxWidth())
        }
        return
    }

    AccountPage(
        title = stringResource(if (state.recovering) R.string.account_use_recovery_code else R.string.account_enter_security_code),
        lede = stringResource(if (state.recovering) R.string.account_recovery_code_lede else R.string.account_security_code_lede),
        problem = state.problem?.let { textOf(it) },
        onBack = onBack,
    ) {
        SiteField(
            label = stringResource(if (state.recovering) R.string.account_recovery_code else R.string.account_security_code),
            state = model.code,
            fills = if (state.recovering) null else ContentType.SmsOtpCode,
            keyboard = KeyboardOptions(keyboardType = if (state.recovering) KeyboardType.Text else KeyboardType.Number, imeAction = ImeAction.Done),
            onDone = model::submit,
        )
        SiteCheckbox(
            label = stringResource(R.string.account_trust_device),
            checked = state.trustDevice,
            onChange = model::setTrustDevice,
            hint = stringResource(R.string.account_trust_device_hint),
        )
        SiteButton(stringResource(R.string.account_verify), model::submit, Modifier.fillMaxWidth(), enabled = !state.busy)
        TextButton(stringResource(if (state.recovering) R.string.account_use_authenticator_code else R.string.account_lost_phone), model::switchMode)
    }
}
