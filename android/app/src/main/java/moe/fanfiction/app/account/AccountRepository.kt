package moe.fanfiction.app.account

import android.net.Uri
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import moe.fanfiction.app.R
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.PeopleApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.ChangePasswordDto
import moe.fanfiction.app.net.dto.CodeDto
import moe.fanfiction.app.net.dto.CurrentPasswordDto
import moe.fanfiction.app.net.dto.EnrolmentDto
import moe.fanfiction.app.net.dto.ForgotPasswordDto
import moe.fanfiction.app.net.dto.LoginDto
import moe.fanfiction.app.net.dto.PasswordDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.ProfileSaveDto
import moe.fanfiction.app.net.dto.RegisterDto
import moe.fanfiction.app.net.dto.ResetPasswordDto
import moe.fanfiction.app.net.dto.SetEmailDto
import moe.fanfiction.app.net.dto.TokenDto
import moe.fanfiction.app.net.dto.TwoFactorCodeDto
import moe.fanfiction.app.offline.FileSaver
import moe.fanfiction.app.ui.words
import okhttp3.MultipartBody
import retrofit2.HttpException

const val BACKUP_KEY = "backup"

sealed interface LoginStep {
    data object Done : LoginStep

    data object TwoFactor : LoginStep
}

@Singleton
class AccountRepository @Inject constructor(
    private val accountApi: AccountApi,
    private val peopleApi: PeopleApi,
    private val calls: SiteCalls,
    private val current: CurrentAccount,
    private val pictures: PictureFiles,
    private val saver: FileSaver,
) {
    private val asking = Mutex()
    private val _profileChanged = MutableSharedFlow<Unit>()
    private val _deleted = MutableSharedFlow<Unit>()

    val profileChanged: SharedFlow<Unit> = _profileChanged
    val deleted: SharedFlow<Unit> = _deleted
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

    suspend fun register(form: RegisterDto): Result<Unit> {
        calls.attempt { accountApi.register(form) }.onFailure { return Result.failure(it) }

        return finishLogin().map { }
    }

    suspend fun forgotPassword(username: String, turnstileToken: String?): Result<Unit> =
        calls.attempt { accountApi.forgotPassword(ForgotPasswordDto(username.trim(), turnstileToken)) }

    suspend fun resetPassword(token: String, newPassword: String): Result<Unit> =
        calls.attempt { accountApi.resetPassword(ResetPasswordDto(token, newPassword)) }.onSuccess { refresh() }

    suspend fun verifyEmail(token: String): Result<Unit> {
        calls.attempt { accountApi.verifyEmail(TokenDto(token)) }.onFailure { return Result.failure(it) }

        if (current.reader.value is Account.Member) {
            refresh()
        }

        return Result.success(Unit)
    }

    suspend fun resendVerification(): Result<Unit> = calls.call { accountApi.resendVerification() }

    suspend fun ownProfile(): Result<ProfileDto> {
        val member = current.reader.value as? Account.Member ?: return Result.failure(ApiError.SignedOut())

        return calls.call { peopleApi.profile(member.user.username) }
    }

    suspend fun saveProfile(save: ProfileSaveDto): Result<Unit> = calls.call { accountApi.saveProfile(save) }.onSuccess {
        refresh()
        _profileChanged.emit(Unit)
    }

    suspend fun changeAvatar(picture: Picture): Result<String> =
        calls.call { accountApi.avatar(MultipartBody.Part.createFormData("avatar", picture.name, pictures.body(picture))).avatarUrl }.onSuccess {
            refresh()
            _profileChanged.emit(Unit)
        }

    suspend fun changeBanner(picture: Picture): Result<String> =
        calls.call { accountApi.banner(MultipartBody.Part.createFormData("banner", picture.name, pictures.body(picture))).bannerUrl }
            .onSuccess { _profileChanged.emit(Unit) }

    suspend fun setEmail(email: String, password: String): Result<Unit> = calls.call { accountApi.setEmail(SetEmailDto(email.trim(), password)) }

    suspend fun changePassword(old: String, new: String): Result<Unit> = calls.call { accountApi.changePassword(ChangePasswordDto(old, new)) }

    suspend fun twoFactorOn(): Result<Boolean> = calls.call { accountApi.twoFactor().enabled }

    suspend fun startTwoFactor(password: String): Result<EnrolmentDto> = calls.call { accountApi.startTwoFactor(CurrentPasswordDto(password)) }

    suspend fun confirmTwoFactor(code: String): Result<List<String>> = calls.call { accountApi.confirmTwoFactor(CodeDto(code.trim())).recoveryCodes }

    suspend fun stopTwoFactor(code: String): Result<Unit> = calls.call { accountApi.stopTwoFactor(CodeDto(code.trim())) }

    fun saveBackup(target: Uri) {
        saver.save(
            key = BACKUP_KEY,
            done = words(R.string.account_backup_saved),
            failed = words(R.string.account_backup_not_saved),
            target = target,
        ) {
            calls.call {
                val answer = accountApi.backup()

                answer.body()?.takeIf { answer.isSuccessful } ?: throw HttpException(answer)
            }
        }
    }

    suspend fun deleteAccount(password: String): Result<Unit> =
        calls.call { accountApi.deleteAccount(PasswordDto(password)) }.onSuccess {
            current.reader.value = Account.Guest
            _deleted.emit(Unit)
        }

    private suspend fun finishLogin(): Result<LoginStep> {
        val reader = refresh().getOrElse { return Result.failure(it) }

        if (reader !is Account.Member) {
            return Result.failure(ApiError.SignedOut())
        }

        return Result.success(LoginStep.Done)
    }
}
