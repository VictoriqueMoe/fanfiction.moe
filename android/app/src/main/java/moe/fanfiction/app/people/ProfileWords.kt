package moe.fanfiction.app.people

import androidx.annotation.StringRes
import java.net.URI
import java.net.URISyntaxException
import java.net.URLEncoder
import java.time.Instant
import java.time.LocalDate
import java.time.Period
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import java.util.Locale
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

private val monthAndYear = DateTimeFormatter.ofPattern("MMMM yyyy", Locale.UK)
private val longDay = DateTimeFormatter.ofPattern("d MMMM yyyy", Locale.UK)
private val tumblrBlog = Regex("^[a-z0-9-]{1,32}$", RegexOption.IGNORE_CASE)
private val fediverseHandle = Regex("^([a-z0-9_.-]+)@((?:[a-z0-9-]+\\.)+[a-z0-9-]{2,})$", RegexOption.IGNORE_CASE)
private val staff = setOf("super_admin", "admin", "moderator")
private val roles = mapOf(
    "super_admin" to R.string.people_role_super_admin,
    "admin" to R.string.people_role_admin,
    "moderator" to R.string.people_role_moderator,
    "wrangler" to R.string.people_role_wrangler,
)

data class ProfileLink(@StringRes val label: Int, val text: String, val address: String?)

fun roleName(role: String): Words = if (role.isEmpty()) words(R.string.people_role_member) else roles[role]?.let { words(it) } ?: Said(role)

fun canBeBlocked(profile: ProfileDto): Boolean = profile.role !in staff

fun takesLetters(profile: ProfileDto): Boolean = profile.dmsFrom != "nobody"

fun profileName(profile: ProfileDto): String = profile.displayName.ifEmpty { profile.username }

fun identityLine(profile: ProfileDto): String {
    (val gender, val pronounSubject, val pronounPossessive) = profile
    val pronouns = listOf(pronounSubject.trim(), pronounPossessive.trim()).filter { it.isNotEmpty() }.joinToString("/")

    return listOf(gender.trim(), pronouns).filter { it.isNotEmpty() }.joinToString(", ")
}

fun memberSince(createdAt: String, zone: ZoneId = ZoneId.systemDefault()): String = try {
    monthAndYear.format(Instant.parse(createdAt).atZone(zone))
} catch (_: DateTimeParseException) {
    ""
}

fun bornLine(dob: String, today: LocalDate): Words {
    val born = try {
        LocalDate.parse(dob)
    } catch (_: DateTimeParseException) {
        return Said(dob)
    }
    val age = Period.between(born, today).years

    return if (age < 0) Said(longDay.format(born)) else words(R.string.people_born_with_age, longDay.format(born), pluralWords(R.plurals.people_years_old, age))
}

fun profileFacts(profile: ProfileDto, today: LocalDate = LocalDate.now(ZoneOffset.UTC)): List<Pair<Int, Words>> {
    (val createdAt, val banned, val dob, val stats) = profile
    val since = memberSince(createdAt)

    return listOf(
        R.string.people_member_since to if (since.isEmpty()) null else Said(since),
        R.string.people_born to if (dob.isEmpty()) null else bornLine(dob, today),
        R.string.people_followed_by to pluralWords(R.plurals.people_readers, stats.followerCount),
        R.string.people_account to if (banned) words(R.string.people_banned) else null,
    ).mapNotNull { [label, value] -> value?.let { label to it } }
}

private fun handle(raw: String): String = raw.trim().trimStart('@')

private fun encoded(value: String): String = URLEncoder.encode(value, "UTF-8").replace("+", "%20")

private fun hostOf(address: String): String? = try {
    URI(address).takeIf { it.scheme == "https" || it.scheme == "http" }?.host
} catch (_: URISyntaxException) {
    null
}

private fun fediverseLink(raw: String): ProfileLink? {
    val written = raw.trim()
    val host = hostOf(written)
    if (host != null) {
        return ProfileLink(R.string.people_link_fediverse, host.lowercase() + URI(written).rawPath.trimEnd('/'), written)
    }

    val name = handle(written)
    if (name.isEmpty()) {
        return null
    }

    val parts = fediverseHandle.matchEntire(name)?.groupValues ?: return ProfileLink(R.string.people_link_fediverse, name, null)

    return ProfileLink(R.string.people_link_fediverse, "@$name", "https://${parts[2].lowercase()}/@${parts[1]}")
}

fun profileLinks(profile: ProfileDto): List<ProfileLink> = buildList {
    val website = profile.website.trim()
    val bluesky = handle(profile.socialBluesky)
    val tumblr = handle(profile.socialTumblr)
    val twitter = handle(profile.socialTwitter)
    val github = handle(profile.socialGithub)
    val discord = handle(profile.socialDiscord)

    hostOf(website)?.let { add(ProfileLink(R.string.people_link_website, it, website)) }
    if (bluesky.isNotEmpty()) {
        add(ProfileLink(R.string.people_link_bluesky, "@$bluesky", "https://bsky.app/profile/${encoded(bluesky)}"))
    }
    fediverseLink(profile.socialFediverse)?.let { add(it) }
    if (tumblr.isNotEmpty()) {
        add(ProfileLink(R.string.people_link_tumblr, tumblr, "https://${tumblr.lowercase()}.tumblr.com".takeIf { tumblrBlog.matches(tumblr) }))
    }
    if (twitter.isNotEmpty()) {
        add(ProfileLink(R.string.people_link_x, "@$twitter", "https://x.com/${encoded(twitter)}"))
    }
    if (github.isNotEmpty()) {
        add(ProfileLink(R.string.people_link_github, github, "https://github.com/${encoded(github)}"))
    }
    if (discord.isNotEmpty()) {
        add(ProfileLink(R.string.people_link_discord, discord, null))
    }
    if (profile.emailPublic && profile.email.isNotEmpty()) {
        add(ProfileLink(R.string.people_link_email, profile.email, "mailto:${profile.email}"))
    }
}

fun linkWords(link: ProfileLink, label: String): List<Word> = listOf(Word(label), Word(link.text, link.address))
