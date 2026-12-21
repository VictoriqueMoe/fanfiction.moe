package moe.fanfiction.app.account

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.textOf

@Composable
fun RegisterScreen(
    onDone: () -> Unit,
    onLogIn: () -> Unit,
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    model: RegisterViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    (val loaded, val registration, val siteKey, val checkRound, val agreed, val problem, val busy, val done) = state
    (
        val usernameProblem = username,
        val emailProblem = email,
        val passwordProblem = password,
        val confirmProblem = confirm,
        val inviteProblem = invite,
    ) = state.problems

    LaunchedEffect(done) {
        if (done) {
            onDone()
        }
    }

    AccountPage(stringResource(R.string.account_create_an_account), stringResource(R.string.account_register_lede), problem?.let { textOf(it) }, onBack) {
        if (!loaded) {
            if (problem == null) {
                Text(stringResource(R.string.loading), color = Site.colours.muted)
            } else {
                SiteButton(stringResource(R.string.try_again), model::load, primary = false)
            }
            return@AccountPage
        }

        if (registration == REGISTRATION_CLOSED) {
            Text(stringResource(R.string.account_register_closed))
            TextButton(stringResource(R.string.account_already_have_account), onLogIn)
            return@AccountPage
        }

        SiteField(stringResource(R.string.account_username), model.username, problem = usernameProblem?.let { textOf(it) }, fills = ContentType.NewUsername)
        Hint(stringResource(R.string.account_username_hint))
        SiteField(
            label = stringResource(R.string.account_email),
            state = model.email,
            problem = emailProblem?.let { textOf(it) },
            fills = ContentType.EmailAddress,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Email),
        )
        Hint(stringResource(R.string.account_email_hint))
        SiteField(
            label = stringResource(R.string.account_password),
            state = model.password,
            problem = passwordProblem?.let { textOf(it) },
            secret = true,
            fills = ContentType.NewPassword,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
        )
        Hint(stringResource(R.string.account_password_hint))
        SiteField(
            label = stringResource(R.string.account_confirm_password),
            state = model.confirm,
            problem = confirmProblem?.let { textOf(it) },
            secret = true,
            fills = ContentType.NewPassword,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
        )
        if (registration == REGISTRATION_BY_INVITE) {
            SiteField(stringResource(R.string.account_invite_code), model.invite, problem = inviteProblem?.let { textOf(it) })
            Hint(stringResource(R.string.account_invite_hint))
        }
        SiteCheckbox(stringResource(R.string.account_agree_to_terms), agreed, model::setAgreed)
        TextButton(stringResource(R.string.account_read_terms), { onOpen(destinationOf("/terms")) })
        TextButton(stringResource(R.string.account_read_content_policy), { onOpen(destinationOf("/content-policy")) })
        siteKey?.let { key ->
            key(checkRound) {
                HumanCheck(key, BuildConfig.SITE_ORIGIN, model::checkPassed, model::checkFailed)
            }
        }
        SiteButton(stringResource(R.string.account_create_account), model::submit, Modifier.fillMaxWidth(), enabled = !busy)
        TextButton(stringResource(R.string.account_already_have_account), onLogIn)
    }
}

@Composable
fun Hint(text: String) {
    Text(text, style = SiteText.small, color = Site.colours.muted)
}
