package moe.fanfiction.app.people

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
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.story.Word

private val monthAndYear = DateTimeFormatter.ofPattern("MMMM yyyy", Locale.UK)
private val longDay = DateTimeFormatter.ofPattern("d MMMM yyyy", Locale.UK)
private val tumblrBlog = Regex("^[a-z0-9-]{1,32}$", RegexOption.IGNORE_CASE)
private val staff = setOf("super_admin", "admin", "moderator")
private val roles = mapOf(
    "super_admin" to "Super admin",
    "admin" to "Admin",
    "moderator" to "Moderator",
    "wrangler" to "Wrangler",
)

data class ProfileLink(val label: String, val text: String, val address: String?)

fun roleName(role: String): String = if (role.isEmpty()) "Member" else roles[role] ?: role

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

fun bornLine(dob: String, today: LocalDate): String {
    val born = try {
        LocalDate.parse(dob)
    } catch (_: DateTimeParseException) {
        return dob
    }
    val age = Period.between(born, today).years

    return if (age < 0) longDay.format(born) else "${longDay.format(born)} (${countOf(age, "year old", "years old")})"
}

fun profileFacts(profile: ProfileDto, today: LocalDate = LocalDate.now(ZoneOffset.UTC)): List<Pair<String, String>> {
    (val createdAt, val banned, val dob, val stats) = profile

    return listOf(
        "Member since" to memberSince(createdAt),
        "Born" to if (dob.isEmpty()) "" else bornLine(dob, today),
        "Followed by" to countOf(stats.followerCount, "reader", "readers"),
        "Account" to if (banned) "Banned" else "",
    ).filter { it.second.isNotEmpty() }
}

private fun handle(raw: String): String = raw.trim().trimStart('@')

private fun encoded(value: String): String = URLEncoder.encode(value, "UTF-8").replace("+", "%20")

private fun hostOf(address: String): String? = try {
    URI(address).takeIf { it.scheme == "https" || it.scheme == "http" }?.host
} catch (_: URISyntaxException) {
    null
}

fun profileLinks(profile: ProfileDto): List<ProfileLink> = buildList {
    val website = profile.website.trim()
    val bluesky = handle(profile.socialBluesky)
    val tumblr = handle(profile.socialTumblr)
    val twitter = handle(profile.socialTwitter)
    val github = handle(profile.socialGithub)
    val discord = handle(profile.socialDiscord)

    hostOf(website)?.let { add(ProfileLink("Website", it, website)) }
    if (bluesky.isNotEmpty()) {
        add(ProfileLink("Bluesky", "@$bluesky", "https://bsky.app/profile/${encoded(bluesky)}"))
    }
    if (tumblr.isNotEmpty()) {
        add(ProfileLink("Tumblr", tumblr, "https://${tumblr.lowercase()}.tumblr.com".takeIf { tumblrBlog.matches(tumblr) }))
    }
    if (twitter.isNotEmpty()) {
        add(ProfileLink("X", "@$twitter", "https://x.com/${encoded(twitter)}"))
    }
    if (github.isNotEmpty()) {
        add(ProfileLink("GitHub", github, "https://github.com/${encoded(github)}"))
    }
    if (discord.isNotEmpty()) {
        add(ProfileLink("Discord", discord, null))
    }
    if (profile.emailPublic && profile.email.isNotEmpty()) {
        add(ProfileLink("Email", profile.email, "mailto:${profile.email}"))
    }
}

fun linkWords(link: ProfileLink): List<Word> = listOf(Word("${link.label}: "), Word(link.text, link.address))
