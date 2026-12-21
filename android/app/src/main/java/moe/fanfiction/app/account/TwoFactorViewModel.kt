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
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

data class TwoFactorState(
    val recovering: Boolean = false,
    val trustDevice: Boolean = false,
    val problem: Words? = null,
    val expired: Boolean = false,
    val busy: Boolean = false,
    val done: Boolean = false,
)

@HiltViewModel
class TwoFactorViewModel @Inject constructor(private val account: AccountRepository) : ViewModel() {
    private val _state = MutableStateFlow(TwoFactorState())

    val code = TextFieldState()

    val state: StateFlow<TwoFactorState> = _state

    fun setTrustDevice(value: Boolean) {
        _state.update { it.copy(trustDevice = value) }
    }

    fun switchMode() {
        code.clearText()
        _state.update { it.copy(recovering = !it.recovering, problem = null) }
    }

    fun submit() {
        (val recovering, val trustDevice, val busy) = _state.value
        val entered = code.text.toString()

        if (busy) {
            return
        }

        if (entered.isBlank()) {
            _state.update { it.copy(problem = words(if (recovering) R.string.account_needs_recovery_code else R.string.account_needs_authenticator_code)) }
            return
        }

        _state.update { it.copy(busy = true, problem = null) }

        viewModelScope.launch {
            val error = account.verify(entered, trustDevice).exceptionOrNull()
            val refusal = (error as? ApiError.Other)?.code

            _state.update {
                it.copy(
                    busy = false,
                    done = error == null,
                    expired = refusal == "two_factor_expired",
                    problem = when {
                        error == null -> null
                        refusal == "invalid_code" -> words(R.string.account_code_wrong)
                        else -> loginProblem(error)
                    },
                )
            }
        }
    }
}
