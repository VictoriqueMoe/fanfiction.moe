package moe.fanfiction.app.net

import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

private const val BANNED = "your account has been banned"
private const val LOCKED = "your account is locked"
private const val MAINTENANCE = "site is under maintenance"

const val UNREADABLE = "unreadable"
const val UNOPENED = "unopened"

val siteJson = Json {
    ignoreUnknownKeys = true
    coerceInputValues = true
    encodeDefaults = true
    explicitNulls = false
}

sealed class ApiError(message: String) : Exception(message) {
    class Offline : ApiError("no connection")

    class Maintenance : ApiError(MAINTENANCE)

    class ReadLimit(val retryAfterSeconds: Long?) : ApiError("reading limit reached")

    class HumanCheckNeeded : ApiError("person check needed")

    class SignedOut : ApiError("signed out")

    class Banned : ApiError(BANNED)

    class Locked : ApiError(LOCKED)

    class EmailUnverified : ApiError("email not verified")

    class NotFound : ApiError("not found")

    class Other(val status: Int, val code: String?, message: String, val explained: Boolean = true) : ApiError(message)
}

fun unexplained(error: ApiError.Other): Words? = when {
    error.code == UNREADABLE -> words(R.string.net_unreadable)
    error.code == UNOPENED -> words(R.string.net_picture_unopened, error.message.orEmpty())
    !error.explained -> words(R.string.net_answered_with_error, error.status)
    else -> null
}

fun siteUnreachable(problem: Throwable?): Boolean =
    problem is ApiError.Offline || problem is ApiError.Maintenance || (problem is ApiError.Other && problem.status >= 500)

@Serializable
private data class ErrorBodyDto(val error: String = "", val code: String? = null)

private fun errorBody(body: String): ErrorBodyDto = try {
    siteJson.decodeFromString<ErrorBodyDto>(body)
} catch (_: SerializationException) {
    ErrorBodyDto()
}

fun apiError(status: Int, body: String, retryAfter: String?): ApiError {
    val answer = errorBody(body)

    return when {
        answer.code == "read_limit" -> ApiError.ReadLimit(retryAfter?.toLongOrNull())
        answer.code == "read_challenge" -> ApiError.HumanCheckNeeded()
        answer.code == "email_unverified" -> ApiError.EmailUnverified()
        status == 403 && answer.error == BANNED -> ApiError.Banned()
        status == 403 && answer.error == LOCKED -> ApiError.Locked()
        status == 404 -> ApiError.NotFound()
        status == 503 && answer.error == MAINTENANCE -> ApiError.Maintenance()
        else -> ApiError.Other(status, answer.code, answer.error.ifEmpty { "status $status" }, explained = answer.error.isNotEmpty())
    }
}
