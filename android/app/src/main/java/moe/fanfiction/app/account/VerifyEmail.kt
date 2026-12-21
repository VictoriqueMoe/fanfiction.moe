package moe.fanfiction.app.account

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.VerifyEmailRoute
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

sealed interface Verifying {
    data object NoCode : Verifying

    data object Checking : Verifying

    data object Verified : Verifying

    data class Failed(val problem: Words, val canRetry: Boolean) : Verifying
}

fun verifyFailure(error: Throwable): Verifying.Failed = Verifying.Failed(
    problem = formProblem(error, words(R.string.account_email_not_verified)),
    canRetry = error is ApiError.Offline || error is ApiError.Maintenance || (error is ApiError.Other && (error.status == 429 || error.status >= 500)),
)

@HiltViewModel
class VerifyEmailViewModel @Inject constructor(private val saved: SavedStateHandle, private val account: AccountRepository) : ViewModel() {
    private val token = saved.toRoute<VerifyEmailRoute>().token
    private val _state = MutableStateFlow(
        when {
            saved[DONE] ?: false -> Verifying.Verified
            token.isEmpty() -> Verifying.NoCode
            else -> Verifying.Checking
        },
    )

    val state: StateFlow<Verifying> = _state
    val member: StateFlow<Boolean> = account.reader.map { it is Account.Member }.stateIn(viewModelScope, SharingStarted.Eagerly, false)

    init {
        check()
    }

    fun check() {
        if (token.isEmpty() || _state.value == Verifying.Verified) {
            return
        }

        _state.value = Verifying.Checking

        viewModelScope.launch {
            _state.value = account.verifyEmail(token).fold(
                onSuccess = {
                    saved[DONE] = true
                    Verifying.Verified
                },
                onFailure = ::verifyFailure,
            )
        }
    }
}

@Composable
fun VerifyEmailScreen(onLogIn: () -> Unit, onHome: () -> Unit, onBack: () -> Unit, model: VerifyEmailViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val member by model.member.collectAsStateWithLifecycle()
    val problem = (state as? Verifying.Failed)?.problem

    AccountPage(stringResource(R.string.account_verify_your_email), "", problem?.let { textOf(it) }, onBack) {
        when (val now = state) {
            Verifying.NoCode -> Text(stringResource(R.string.account_verify_link_no_code))
            Verifying.Checking -> Text(stringResource(R.string.account_checking_link))
            Verifying.Verified -> {
                Text(stringResource(R.string.account_email_verified))
                if (member) {
                    SiteButton(stringResource(R.string.account_go_home), onHome, Modifier.fillMaxWidth())
                } else {
                    SiteButton(stringResource(R.string.log_in), onLogIn, Modifier.fillMaxWidth())
                }
            }
            is Verifying.Failed -> {
                if (now.canRetry) {
                    SiteButton(stringResource(R.string.try_again), model::check, primary = false)
                }
                Text(stringResource(if (member) R.string.account_new_link_from_settings else R.string.account_log_in_for_new_link))
            }
        }
        if (state != Verifying.Verified) {
            TextButton(stringResource(R.string.account_back_home), onHome)
        }
    }
}
