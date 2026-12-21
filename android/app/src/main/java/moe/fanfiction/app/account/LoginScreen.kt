package moe.fanfiction.app.account

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.ui.Modifier
import androidx.compose.material3.Text
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.textOf

@Composable
fun LoginScreen(
    onDone: () -> Unit,
    onTwoFactor: () -> Unit,
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    model: LoginViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()

    LaunchedEffect(state.next) {
        when (state.next) {
            LoginStep.Done -> onDone()
            LoginStep.TwoFactor -> onTwoFactor()
            null -> return@LaunchedEffect
        }
        model.nextHandled()
    }

    AccountPage(stringResource(R.string.log_in), stringResource(R.string.account_login_lede), state.problem?.let { textOf(it) }, onBack) {
        SiteField(stringResource(R.string.account_username), model.username, problem = state.usernameProblem?.let { textOf(it) }, fills = ContentType.Username)
        SiteField(
            label = stringResource(R.string.account_password),
            state = model.password,
            problem = state.passwordProblem?.let { textOf(it) },
            secret = true,
            fills = ContentType.Password,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
            onDone = model::submit,
        )
        state.siteKey?.let { siteKey ->
            key(state.checkRound) {
                HumanCheck(siteKey, BuildConfig.SITE_ORIGIN,model::checkPassed, model::checkFailed)
            }
        }
        SiteButton(stringResource(R.string.log_in), model::submit, Modifier.fillMaxWidth(), enabled = !state.busy)
        TextButton(stringResource(R.string.account_forgot_password), { onOpen(Destination.ForgotPassword) })
        if (state.closed) {
            Text(stringResource(R.string.account_new_accounts_closed), color = Site.colours.muted)
        } else {
            TextButton(stringResource(R.string.account_create_an_account), { onOpen(Destination.Register) })
        }
    }
}
