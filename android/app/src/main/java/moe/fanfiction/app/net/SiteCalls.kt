package moe.fanfiction.app.net

import android.util.Log
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.serialization.SerializationException
import kotlinx.serialization.builtins.nullable
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.net.dto.UserDto
import retrofit2.HttpException

private const val LOG_TAG = "SiteCalls"

class SiteCalls @Inject constructor(private val accountApi: AccountApi, private val current: CurrentAccount) {
    suspend fun <T> attempt(block: suspend () -> T): Result<T> = try {
        Result.success(block())
    } catch (e: CancellationException) {
        throw e
    } catch (e: HttpException) {
        val response = e.response()
        Result.failure(apiError(e.code(), response?.errorBody()?.string().orEmpty(), response?.headers()?.get("Retry-After")))
    } catch (_: SerializationException) {
        Result.failure(ApiError.Other(200, UNREADABLE, "unreadable answer"))
    } catch (e: IOException) {
        Log.w(LOG_TAG, "the site could not be reached", e)
        Result.failure(ApiError.Offline())
    }

    suspend fun session(): Result<UserDto?> = attempt {
        siteJson.decodeFromString(UserDto.serializer().nullable, accountApi.session().string())
    }

    suspend fun <T> call(block: suspend () -> T): Result<T> {
        val result = attempt(block)
        val status = (result.exceptionOrNull() as? ApiError.Other)?.status

        if (status != 401 && status != 403) {
            return result
        }

        val user = session().getOrElse { return result }

        if (status == 403) {
            current.reader.value = if (user == null) Account.Guest else Account.Member(user)
            return result
        }

        if (user == null) {
            current.reader.value = Account.Guest
            return Result.failure(ApiError.SignedOut())
        }

        return result
    }
}
