package moe.fanfiction.app.account

import moe.fanfiction.app.R
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.unexplained
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val DONE = "done"

fun afterCheckPassed(problem: Words?): Words? =
    problem.takeIf { it != words(R.string.account_check_failed) && it != words(R.string.account_check_needed) }

fun asSentence(text: String): String {
    val start = text.trim().replaceFirstChar { it.uppercase() }

    return if (start.isEmpty() || start.last() in ".!?") start else "$start."
}

fun formProblem(error: Throwable, fallback: Words): Words = when (error) {
    is ApiError.Offline -> words(R.string.problem_offline)
    is ApiError.Maintenance -> words(R.string.problem_maintenance)
    is ApiError.Banned -> words(R.string.problem_banned)
    is ApiError.Locked -> words(R.string.problem_locked)
    is ApiError.EmailUnverified -> words(R.string.problem_email_unverified)
    is ApiError.SignedOut -> words(R.string.problem_signed_out)
    is ApiError.Other -> when {
        error.status == 429 -> words(R.string.problem_too_many_tries)
        error.message.isNullOrBlank() -> fallback
        else -> unexplained(error) ?: Said(asSentence(error.message.orEmpty()))
    }
    else -> fallback
}
