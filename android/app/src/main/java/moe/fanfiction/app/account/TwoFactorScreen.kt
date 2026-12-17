package moe.fanfiction.app.account

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.TextButton

@Composable
fun TwoFactorScreen(onDone: () -> Unit, onBack: () -> Unit, model: TwoFactorViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()

    LaunchedEffect(state.done) {
        if (state.done) {
            onDone()
        }
    }

    if (state.expired) {
        AccountPage("Enter your security code", "This login took too long, so it has to start again.", null, onBack) {
            SiteButton("Log in again", onBack, Modifier.fillMaxWidth())
        }
        return
    }

    AccountPage(
        title = if (state.recovering) "Use a recovery code" else "Enter your security code",
        lede = if (state.recovering) {
            "Enter one of the recovery codes you saved when you turned on two-factor authentication. Each code works once."
        } else {
            "Open your authenticator app and type the 6-digit code it shows for this site."
        },
        problem = state.problem,
        onBack = onBack,
    ) {
        SiteField(
            label = if (state.recovering) "Recovery code" else "Security code",
            state = model.code,
            fills = if (state.recovering) null else ContentType.SmsOtpCode,
            keyboard = KeyboardOptions(keyboardType = if (state.recovering) KeyboardType.Text else KeyboardType.Number, imeAction = ImeAction.Done),
            onDone = model::submit,
        )
        SiteCheckbox(
            label = "Trust this device for 30 days",
            checked = state.trustDevice,
            onChange = model::setTrustDevice,
            hint = "You will not be asked for a code here again until then.",
        )
        SiteButton("Verify", model::submit, Modifier.fillMaxWidth(), enabled = !state.busy)
        TextButton(if (state.recovering) "Use the code from your authenticator app" else "Lost your phone? Use a recovery code", model::switchMode)
    }
}
