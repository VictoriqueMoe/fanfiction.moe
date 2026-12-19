package moe.fanfiction.app.account

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.LoginDto
import moe.fanfiction.app.net.dto.TwoFactorCodeDto

sealed interface LoginStep {
    data object Done : LoginStep

    data object TwoFactor : LoginStep
}

@Singleton
class AccountRepository @Inject constructor(
    private val accountApi: AccountApi,
    private val calls: SiteCalls,
    private val current: CurrentAccount,
) {
    private val asking = Mutex()

    val reader: StateFlow<Account> = current.reader
    val memberId: Flow<String?> = current.reader.map { (it as? Account.Member)?.user?.id }.distinctUntilChanged()

    suspend fun known(): Result<Account> = asking.withLock {
        val reader = current.reader.value

        if (reader == Account.Unknown) refresh() else Result.success(reader)
    }

    suspend fun refresh(): Result<Account> = calls.session().map { user ->
        val reader = if (user == null) Account.Guest else Account.Member(user)
        current.reader.value = reader
        reader
    }

    suspend fun login(username: String, password: String, turnstileToken: String?): Result<LoginStep> {
        val answer = calls.attempt {
            accountApi.login(LoginDto(username = username.trim(), password = password, turnstileToken = turnstileToken))
        }.getOrElse { return Result.failure(it) }

        if (answer.twoFactorRequired) {
            return Result.success(LoginStep.TwoFactor)
        }

        return finishLogin()
    }

    suspend fun verify(code: String, trustDevice: Boolean): Result<LoginStep> {
        calls.attempt { accountApi.verify(TwoFactorCodeDto(code.trim(), trustDevice)) }.onFailure { return Result.failure(it) }

        return finishLogin()
    }

    suspend fun logout(): Result<Unit> = calls.attempt { accountApi.logout() }.onSuccess { current.reader.value = Account.Guest }

    private suspend fun finishLogin(): Result<LoginStep> {
        val reader = refresh().getOrElse { return Result.failure(it) }

        if (reader !is Account.Member) {
            return Result.failure(ApiError.SignedOut())
        }

        return Result.success(LoginStep.Done)
    }
}
