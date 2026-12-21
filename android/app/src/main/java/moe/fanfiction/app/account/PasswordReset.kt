package moe.fanfiction.app.account

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.clearText
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.R
import moe.fanfiction.app.ResetPasswordRoute
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

data class ForgotState(
    val loaded: Boolean = false,
    val emailEnabled: Boolean = true,
    val siteKey: String? = null,
    val token: String = "",
    val checkRound: Int = 0,
    val usernameProblem: Words? = null,
    val problem: Words? = null,
    val busy: Boolean = false,
    val sent: Boolean = false,
)

@HiltViewModel
class ForgotPasswordViewModel @Inject constructor(private val account: AccountRepository, private val site: SiteRepository) : ViewModel() {
    private val _state = MutableStateFlow(ForgotState())

    val username = TextFieldState()

    val state: StateFlow<ForgotState> = _state

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }

        viewModelScope.launch {
            site.refresh()
                .onSuccess { (val emailEnabled, val turnstileEnabled, val turnstileSiteKey) ->
                    _state.update { it.copy(loaded = true, emailEnabled = emailEnabled, siteKey = turnstileSiteKey.takeIf { turnstileEnabled }) }
                }
                .onFailure { error -> _state.update { it.copy(problem = formProblem(error, words(R.string.account_form_not_loaded))) } }
        }
    }

    fun checkPassed(token: String) {
        _state.update { it.copy(token = token, problem = afterCheckPassed(it.problem)) }
    }

    fun checkFailed() {
        _state.update { it.copy(token = "", problem = words(R.string.account_check_failed)) }
    }

    fun submit() {
        (val siteKey, val token, val busy) = _state.value
        val name = username.text.toString()
        val checkPending = siteKey != null && token.isEmpty()

        if (busy) {
            return
        }

        if (name.isBlank() || checkPending) {
            _state.update {
                it.copy(
                    usernameProblem = words(R.string.account_needs_username).takeIf { name.isBlank() },
                    problem = words(R.string.account_check_needed).takeIf { checkPending },
                )
            }
            return
        }

        _state.update { it.copy(busy = true, usernameProblem = null, problem = null) }

        viewModelScope.launch {
            val error = account.forgotPassword(name, token.takeIf { siteKey != null }).exceptionOrNull()

            _state.update {
                it.copy(
                    busy = false,
                    token = "",
                    checkRound = it.checkRound + 1,
                    sent = error == null,
                    problem = error?.let { failed -> formProblem(failed, words(R.string.account_reset_link_not_sent)) },
                )
            }
        }
    }
}

@Composable
fun ForgotPasswordScreen(onLogIn: () -> Unit, onBack: () -> Unit, model: ForgotPasswordViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val loaded, val emailEnabled, val siteKey, val checkRound, val usernameProblem, val problem, val busy, val sent) = state

    AccountPage(stringResource(R.string.account_reset_your_password), stringResource(R.string.account_forgot_lede), problem?.let { textOf(it) }, onBack) {
        if (sent) {
            Text(stringResource(R.string.account_reset_link_sent))
            TextButton(stringResource(R.string.account_back_to_log_in), onLogIn)
            return@AccountPage
        }

        if (!loaded && problem != null) {
            SiteButton(stringResource(R.string.try_again), model::load, primary = false)
            return@AccountPage
        }

        if (!emailEnabled) {
            Text(stringResource(R.string.account_reset_no_email))
        }
        SiteField(
            label = stringResource(R.string.account_username),
            state = model.username,
            problem = usernameProblem?.let { textOf(it) },
            fills = ContentType.Username,
            keyboard = KeyboardOptions(imeAction = ImeAction.Done),
            onDone = model::submit,
        )
        siteKey?.let { key ->
            key(checkRound) {
                HumanCheck(key, BuildConfig.SITE_ORIGIN, model::checkPassed, model::checkFailed)
            }
        }
        SiteButton(stringResource(R.string.account_send_reset_link), model::submit, Modifier.fillMaxWidth(), enabled = loaded && emailEnabled && !busy)
        TextButton(stringResource(R.string.account_back_to_log_in), onLogIn)
    }
}

data class ResetState(
    val newProblem: Words? = null,
    val confirmProblem: Words? = null,
    val problem: Words? = null,
    val busy: Boolean = false,
    val done: Boolean = false,
)

@HiltViewModel
class ResetPasswordViewModel @Inject constructor(private val saved: SavedStateHandle, private val account: AccountRepository) : ViewModel() {
    private val _state = MutableStateFlow(ResetState(done = saved[DONE] ?: false))

    val token = saved.toRoute<ResetPasswordRoute>().token
    val new = TextFieldState()
    val confirm = TextFieldState()

    val state: StateFlow<ResetState> = _state

    fun submit() {
        val secret = new.text.toString()
        val again = confirm.text.toString()
        val confirmProblem = when {
            again.isEmpty() -> words(R.string.account_needs_new_password_again)
            again != secret -> words(R.string.account_passwords_differ)
            else -> null
        }

        if (_state.value.busy) {
            return
        }

        if (secret.isEmpty() || confirmProblem != null) {
            _state.update { it.copy(newProblem = words(R.string.account_needs_a_new_password).takeIf { secret.isEmpty() }, confirmProblem = confirmProblem) }
            return
        }

        _state.update { it.copy(busy = true, newProblem = null, confirmProblem = null, problem = null) }

        viewModelScope.launch {
            val error = account.resetPassword(token, secret).exceptionOrNull()

            if (error == null) {
                saved[DONE] = true
                new.clearText()
                confirm.clearText()
            }

            _state.update {
                it.copy(
                    busy = false,
                    done = error == null,
                    problem = error?.let { failed -> formProblem(failed, words(R.string.account_password_not_reset)) },
                )
            }
        }
    }
}

@Composable
fun ResetPasswordScreen(onLogIn: () -> Unit, onForgot: () -> Unit, onBack: () -> Unit, model: ResetPasswordViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val newProblem, val confirmProblem, val problem, val busy, val done) = state

    AccountPage(stringResource(R.string.account_choose_new_password), stringResource(R.string.account_reset_lede), problem?.let { textOf(it) }, onBack) {
        if (model.token.isEmpty()) {
            Text(stringResource(R.string.account_reset_link_no_code))
            TextButton(stringResource(R.string.account_send_me_new_link), onForgot)
            return@AccountPage
        }

        if (done) {
            Text(stringResource(R.string.account_password_reset_done))
            SiteButton(stringResource(R.string.log_in), onLogIn, Modifier.fillMaxWidth())
            return@AccountPage
        }

        SiteField(
            label = stringResource(R.string.account_new_password),
            state = model.new,
            problem = newProblem?.let { textOf(it) },
            secret = true,
            fills = ContentType.NewPassword,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
        )
        SiteField(
            label = stringResource(R.string.account_confirm_new_password),
            state = model.confirm,
            problem = confirmProblem?.let { textOf(it) },
            secret = true,
            fills = ContentType.NewPassword,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
            onDone = model::submit,
        )
        SiteButton(stringResource(R.string.account_change_password), model::submit, Modifier.fillMaxWidth(), enabled = !busy)
    }
}
