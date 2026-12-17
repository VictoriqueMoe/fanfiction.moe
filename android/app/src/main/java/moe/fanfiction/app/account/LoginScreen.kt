package moe.fanfiction.app.account

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.openOnSite

@Composable
fun LoginScreen(onDone: () -> Unit, onTwoFactor: () -> Unit, onBack: () -> Unit, model: LoginViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val context = LocalContext.current

    LaunchedEffect(state.next) {
        when (state.next) {
            LoginStep.Done -> onDone()
            LoginStep.TwoFactor -> onTwoFactor()
            null -> return@LaunchedEffect
        }
        model.nextHandled()
    }

    AccountPage("Log in", "Pick up where you left off, with your bookmarks and reading history.", state.problem, onBack) {
        SiteField("Username", model.username, problem = state.usernameProblem, fills = ContentType.Username)
        SiteField(
            label = "Password",
            state = model.password,
            problem = state.passwordProblem,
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
        SiteButton("Log in", model::submit, Modifier.fillMaxWidth(), enabled = !state.busy)
        TextButton("Forgot your password?", { openOnSite(context, "/forgot-password") })
        TextButton("Create an account", { openOnSite(context, "/register") })
    }
}
