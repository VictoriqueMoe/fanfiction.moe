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
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.net.dto.RegisterDto
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val REGISTRATION_CLOSED = "closed"
const val REGISTRATION_BY_INVITE = "invite"

data class RegisterProblems(
    val username: Words? = null,
    val email: Words? = null,
    val password: Words? = null,
    val confirm: Words? = null,
    val invite: Words? = null,
    val agreement: Words? = null,
    val check: Words? = null,
) {
    val any = listOfNotNull(username, email, password, confirm, invite, agreement, check).isNotEmpty()
    val summary = agreement ?: check
}

data class RegisterState(
    val loaded: Boolean = false,
    val registration: String = "",
    val siteKey: String? = null,
    val token: String = "",
    val checkRound: Int = 0,
    val agreed: Boolean = false,
    val problems: RegisterProblems = RegisterProblems(),
    val problem: Words? = null,
    val busy: Boolean = false,
    val done: Boolean = false,
)

fun registerProblems(
    username: String,
    email: String,
    password: String,
    confirm: String,
    invite: String,
    byInvite: Boolean,
    agreed: Boolean,
    checkPending: Boolean,
) = RegisterProblems(
    username = words(R.string.account_needs_new_username).takeIf { username.isBlank() },
    email = words(R.string.account_needs_email).takeIf { email.isBlank() },
    password = words(R.string.account_needs_new_password).takeIf { password.isEmpty() },
    confirm = when {
        confirm.isEmpty() -> words(R.string.account_needs_password_again)
        confirm != password -> words(R.string.account_passwords_differ)
        else -> null
    },
    invite = words(R.string.account_needs_invite).takeIf { byInvite && invite.isBlank() },
    agreement = words(R.string.account_needs_agreement).takeIf { !agreed },
    check = words(R.string.account_check_needed).takeIf { checkPending },
)

@HiltViewModel
class RegisterViewModel @Inject constructor(private val account: AccountRepository, private val site: SiteRepository) : ViewModel() {
    private val _state = MutableStateFlow(RegisterState())

    val username = TextFieldState()
    val email = TextFieldState()
    val password = TextFieldState()
    val confirm = TextFieldState()
    val invite = TextFieldState()

    val state: StateFlow<RegisterState> = _state

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }

        viewModelScope.launch {
            site.refresh()
                .onSuccess { (val registrationType, val turnstileEnabled, val turnstileSiteKey) ->
                    _state.update { it.copy(loaded = true, registration = registrationType, siteKey = turnstileSiteKey.takeIf { turnstileEnabled }) }
                }
                .onFailure { error -> _state.update { it.copy(problem = formProblem(error, words(R.string.account_form_not_loaded))) } }
        }
    }

    fun setAgreed(agreed: Boolean) {
        _state.update { it.copy(agreed = agreed) }
    }

    fun checkPassed(token: String) {
        _state.update { it.copy(token = token, problem = afterCheckPassed(it.problem)) }
    }

    fun checkFailed() {
        _state.update { it.copy(token = "", problem = words(R.string.account_check_failed)) }
    }

    fun submit() {
        (val registration, val siteKey, val token, val agreed, val busy) = _state.value
        val byInvite = registration == REGISTRATION_BY_INVITE
        val secret = password.text.toString()
        val problems = registerProblems(
            username = username.text.toString(),
            email = email.text.toString(),
            password = secret,
            confirm = confirm.text.toString(),
            invite = invite.text.toString(),
            byInvite = byInvite,
            agreed = agreed,
            checkPending = siteKey != null && token.isEmpty(),
        )

        if (busy) {
            return
        }

        if (problems.any) {
            _state.update { it.copy(problems = problems, problem = problems.summary) }
            return
        }

        _state.update { it.copy(busy = true, problems = problems, problem = null) }

        viewModelScope.launch {
            val form = RegisterDto(
                username = username.text.toString().trim(),
                password = secret,
                email = email.text.toString().trim(),
                inviteCode = invite.text.toString().trim().takeIf { byInvite },
                turnstileToken = token.takeIf { siteKey != null },
            )
            val error = account.register(form).exceptionOrNull()

            if (error == null) {
                password.clearText()
                confirm.clearText()
            }

            _state.update {
                it.copy(
                    busy = false,
                    token = "",
                    checkRound = it.checkRound + 1,
                    done = error == null,
                    problem = error?.let { failed -> formProblem(failed, words(R.string.account_not_created)) },
                )
            }
        }
    }
}
