package moe.fanfiction.app.update

import moe.fanfiction.app.net.dto.SiteInfoDto

enum class UpdateNeed { None, Available, Required }

private fun numbers(version: String): List<Int>? {
    val parts = version.trim().removePrefix("v").split(".").map { it.toIntOrNull() ?: return null }

    return parts.takeIf { it.isNotEmpty() }
}

fun isOlder(version: String, than: String): Boolean {
    val own = numbers(version) ?: return false
    val other = numbers(than) ?: return false

    for (index in 0 until maxOf(own.size, other.size)) {
        val difference = (own.getOrElse(index) { 0 }).compareTo(other.getOrElse(index) { 0 })

        if (difference != 0) {
            return difference < 0
        }
    }

    return false
}

fun updateNeed(version: String, info: SiteInfoDto?): UpdateNeed = when {
    info == null -> UpdateNeed.None
    isOlder(version, info.appMinimumVersion) -> UpdateNeed.Required
    isOlder(version, info.appLatestVersion) && info.appDownloadUrl.isNotEmpty() -> UpdateNeed.Available
    else -> UpdateNeed.None
}
