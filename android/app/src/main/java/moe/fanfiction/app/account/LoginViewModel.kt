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
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.SiteApi
import moe.fanfiction.app.net.SiteCalls

data class LoginState(
    val siteKey: String? = null,
    val token: String = "",
    val checkRound: Int = 0,
    val usernameProblem: String? = null,
    val passwordProblem: String? = null,
    val problem: String? = null,
    val busy: Boolean = false,
    val next: LoginStep? = null,
)

fun loginProblem(error: Throwable): String = when (error) {
    is ApiError.Offline -> "No connection. Check your internet and try again."
    is ApiError.Banned -> "Your account has been banned."
    is ApiError.SignedOut -> "You were logged in, but the site did not keep it. Try again."
    is ApiError.Other -> when (error.status) {
        401 -> "The username or password is wrong."
        429 -> "Too many tries. Wait a minute and try again."
        else -> error.message.orEmpty()
    }
    else -> "You could not be logged in. Try again."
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
                .onSuccess { (val turnstileEnabled, val turnstileSiteKey) -> _state.update { it.copy(siteKey = turnstileSiteKey.takeIf { turnstileEnabled }) } }
                .onFailure { error -> _state.update { it.copy(problem = loginProblem(error)) } }
        }
    }

    fun checkPassed(token: String) {
        _state.update { it.copy(token = token, problem = null) }
    }

    fun checkFailed() {
        _state.update { it.copy(token = "", problem = "The check that you are a person could not load. Try again.") }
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
                    usernameProblem = if (name.isBlank()) "Enter your username." else null,
                    passwordProblem = if (secret.isEmpty()) "Enter your password." else null,
                    problem = if (checkPending) "Complete the verification check." else null,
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
