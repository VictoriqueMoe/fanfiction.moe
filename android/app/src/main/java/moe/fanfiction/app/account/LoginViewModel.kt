package moe.fanfiction.app.account

import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.clearText
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.SiteApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.unexplained
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

data class LoginState(
    val siteKey: String? = null,
    val closed: Boolean = false,
    val token: String = "",
    val checkRound: Int = 0,
    val usernameProblem: Words? = null,
    val passwordProblem: Words? = null,
    val problem: Words? = null,
    val busy: Boolean = false,
    val next: LoginStep? = null,
)

fun loginProblem(error: Throwable): Words = when (error) {
    is ApiError.Offline -> words(R.string.problem_offline)
    is ApiError.Banned -> words(R.string.problem_banned)
    is ApiError.SignedOut -> words(R.string.account_login_not_kept)
    is ApiError.Other -> when (error.status) {
        401 -> words(R.string.account_login_wrong)
        429 -> words(R.string.account_login_too_many_tries)
        else -> unexplained(error) ?: Said(error.message.orEmpty())
    }
    else -> words(R.string.account_login_failed)
}

@HiltViewModel
class LoginViewModel @Inject constructor(
    private val account: AccountRepository,
    private val siteApi: SiteApi,
    private val calls: SiteCalls,
) : ViewModel() {
    private val _state = MutableStateFlow(LoginState())

    val username = TextFieldState()
    val password = TextFieldState()

    val state: StateFlow<LoginState> = _state

    init {
        viewModelScope.launch {
            calls.attempt { siteApi.info() }
                .onSuccess { (val registrationType, val turnstileEnabled, val turnstileSiteKey) ->
                    _state.update { it.copy(siteKey = turnstileSiteKey.takeIf { turnstileEnabled }, closed = registrationType == REGISTRATION_CLOSED) }
                }
                .onFailure { error -> _state.update { it.copy(problem = loginProblem(error)) } }
        }
    }

    fun checkPassed(token: String) {
        _state.update { it.copy(token = token, problem = afterCheckPassed(it.problem)) }
    }

    fun checkFailed() {
        _state.update { it.copy(token = "", problem = words(R.string.account_check_failed)) }
    }

    fun nextHandled() {
        _state.update { it.copy(next = null) }
    }

    fun submit() {
        (val siteKey, val token, val busy) = _state.value
        val name = username.text.toString()
        val secret = password.text.toString()
        val checkPending = siteKey != null && token.isEmpty()

        if (busy) {
            return
        }

        if (name.isBlank() || secret.isEmpty() || checkPending) {
            _state.update {
                it.copy(
                    usernameProblem = if (name.isBlank()) words(R.string.account_needs_username) else null,
                    passwordProblem = if (secret.isEmpty()) words(R.string.account_needs_password) else null,
                    problem = if (checkPending) words(R.string.account_check_needed) else null,
                )
            }
            return
        }

        _state.update { it.copy(busy = true, problem = null, usernameProblem = null, passwordProblem = null) }

        viewModelScope.launch {
            val result = account.login(name, secret, token.takeIf { siteKey != null })

            if (result.isSuccess) {
                password.clearText()
            }

            _state.update {
                it.copy(
                    busy = false,
                    token = "",
                    checkRound = it.checkRound + 1,
                    next = result.getOrNull(),
                    problem = result.exceptionOrNull()?.let(::loginProblem),
                )
            }
        }
    }
}
