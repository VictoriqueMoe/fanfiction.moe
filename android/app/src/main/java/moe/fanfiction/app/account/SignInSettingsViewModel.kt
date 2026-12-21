package moe.fanfiction.app.account

import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.clearText
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.EnrolmentDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

sealed interface TwoFactorStep {
    data object Password : TwoFactorStep

    data class Code(val setup: EnrolmentDto) : TwoFactorStep

    data class Codes(val codes: List<String>) : TwoFactorStep

    data object TurnOff : TwoFactorStep
}

data class SignInState(
    val email: String? = null,
    val emailProblem: Throwable? = null,
    val emailEnabled: Boolean = true,
    val siteName: String = "",
    val emailBusy: Boolean = false,
    val emailOutcome: Outcome? = null,
    val passwordBusy: Boolean = false,
    val passwordOutcome: Outcome? = null,
    val twoFactorOn: Boolean? = null,
    val twoFactorProblem: Throwable? = null,
    val step: TwoFactorStep? = null,
    val stepProblem: Words? = null,
    val stepBusy: Boolean = false,
)

fun recoveryCodesText(siteName: String, codes: List<String>): Words =
    Joined(listOf(words(R.string.account_recovery_codes_title, siteName), words(R.string.account_recovery_codes_once), Said("")) + codes.map(::Said), "\n")

@HiltViewModel
class SignInSettingsViewModel @Inject constructor(private val account: AccountRepository, private val site: SiteRepository) : ViewModel() {
    private val _state = MutableStateFlow(SignInState())

    val newEmail = TextFieldState()
    val emailPassword = TextFieldState()
    val currentPassword = TextFieldState()
    val newPassword = TextFieldState()
    val newPasswordAgain = TextFieldState()
    val stepInput = TextFieldState()

    val state: StateFlow<SignInState> = _state

    init {
        viewModelScope.launch {
            account.memberId.filterNotNull().collect {
                _state.value = SignInState()
                for (field in listOf(newEmail, emailPassword, currentPassword, newPassword, newPasswordAgain, stepInput)) {
                    field.clearText()
                }
                load()
            }
        }
    }

    fun load() {
        _state.update { it.copy(twoFactorProblem = null, emailProblem = null) }

        viewModelScope.launch {
            val info = site.info.value ?: site.refresh().getOrNull()

            _state.update { it.copy(emailEnabled = info?.emailEnabled != false, siteName = info?.siteName.orEmpty()) }
            account.ownProfile()
                .onSuccess { profile -> _state.update { it.copy(email = profile.email) } }
                .onFailure { problem -> _state.update { it.copy(emailProblem = problem) } }
            account.twoFactorOn()
                .onSuccess { on -> _state.update { it.copy(twoFactorOn = on) } }
                .onFailure { problem -> _state.update { it.copy(twoFactorProblem = problem) } }
        }
    }

    fun changeEmail() {
        val address = newEmail.text.toString().trim()
        val password = emailPassword.text.toString()

        if (_state.value.emailBusy || address.isEmpty() || password.isEmpty()) {
            return
        }

        _state.update { it.copy(emailBusy = true, emailOutcome = null) }

        viewModelScope.launch {
            val error = account.setEmail(address, password).exceptionOrNull()

            if (error == null) {
                newEmail.clearText()
                emailPassword.clearText()
            }

            _state.update {
                it.copy(
                    emailBusy = false,
                    emailOutcome = if (error == null) {
                        Outcome(words(R.string.account_email_change_sent, address))
                    } else {
                        Outcome(formProblem(error, words(R.string.account_address_not_changed)), failed = true)
                    },
                )
            }
        }
    }

    fun changePassword() {
        val old = currentPassword.text.toString()
        val new = newPassword.text.toString()

        if (_state.value.passwordBusy || old.isEmpty() || new.isEmpty() || new != newPasswordAgain.text.toString()) {
            return
        }

        _state.update { it.copy(passwordBusy = true, passwordOutcome = null) }

        viewModelScope.launch {
            val error = account.changePassword(old, new).exceptionOrNull()

            if (error == null) {
                currentPassword.clearText()
                newPassword.clearText()
                newPasswordAgain.clearText()
            }

            _state.update {
                it.copy(
                    passwordBusy = false,
                    passwordOutcome = if (error == null) {
                        Outcome(words(R.string.account_password_changed))
                    } else {
                        Outcome(formProblem(error, words(R.string.account_password_not_changed)), failed = true)
                    },
                )
            }
        }
    }

    fun begin(step: TwoFactorStep) {
        stepInput.clearText()
        _state.update { it.copy(step = step, stepProblem = null) }
    }

    fun closeStep() {
        (val step) = _state.value

        stepInput.clearText()
        _state.update { it.copy(step = null, stepProblem = null, twoFactorOn = if (step is TwoFactorStep.Codes) true else it.twoFactorOn) }
    }

    fun submitStep() {
        (val step, val stepBusy) = _state.value
        val typed = stepInput.text.toString()
        val empty = when (step) {
            TwoFactorStep.Password -> words(R.string.account_needs_current_password)
            is TwoFactorStep.Code -> words(R.string.account_needs_six_digit_code)
            TwoFactorStep.TurnOff -> words(R.string.account_needs_code_or_recovery)
            else -> return
        }

        if (stepBusy) {
            return
        }

        if (typed.isBlank()) {
            _state.update { it.copy(stepProblem = empty) }
            return
        }

        _state.update { it.copy(stepBusy = true, stepProblem = null) }

        viewModelScope.launch {
            val next = when (step) {
                TwoFactorStep.Password -> account.startTwoFactor(typed).map { TwoFactorStep.Code(it) }
                is TwoFactorStep.Code -> account.confirmTwoFactor(typed).map { TwoFactorStep.Codes(it) }
                else -> account.stopTwoFactor(typed).map { null }
            }
            val fallback = when (step) {
                TwoFactorStep.Password -> words(R.string.account_two_factor_not_set_up)
                is TwoFactorStep.Code -> words(R.string.account_two_factor_not_turned_on)
                else -> words(R.string.account_two_factor_not_turned_off)
            }

            stepInput.clearText()
            _state.update {
                next.fold(
                    onSuccess = { reached -> it.copy(stepBusy = false, step = reached, twoFactorOn = if (step == TwoFactorStep.TurnOff) false else it.twoFactorOn) },
                    onFailure = { error -> it.copy(stepBusy = false, stepProblem = stepProblem(error, fallback)) },
                )
            }
        }
    }
}

fun stepProblem(error: Throwable, fallback: Words): Words = when ((error as? ApiError.Other)?.code) {
    "invalid_code" -> words(R.string.account_code_not_right)
    "incorrect_password" -> words(R.string.account_current_password_incorrect)
    else -> formProblem(error, fallback)
}
