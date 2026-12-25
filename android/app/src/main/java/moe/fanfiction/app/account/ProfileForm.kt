package moe.fanfiction.app.account

import java.time.LocalDate
import java.time.Period
import java.time.format.DateTimeParseException
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.ProfileSaveDto
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val NOT_SAID = ""
const val MALE = "Male"
const val FEMALE = "Female"
const val CUSTOM = "Custom"
const val GENDER_LENGTH = 30
const val PRONOUN_LENGTH = 10
const val DISPLAY_NAME_LENGTH = 40
const val ABOUT_LENGTH = 5000
private const val ADULT_AGE = 18

val genderChoices = listOf(
    NOT_SAID to R.string.account_gender_not_said,
    MALE to R.string.account_gender_male,
    FEMALE to R.string.account_gender_female,
    CUSTOM to R.string.account_gender_custom,
)
val letterChoices = listOf(
    "everyone" to R.string.account_letters_everyone,
    "following" to R.string.account_letters_following,
    "nobody" to R.string.account_letters_nobody,
)
val profileTabChoices = listOf(
    "stories" to R.string.account_shelf_stories,
    "series" to R.string.account_shelf_series,
    "bookmarks" to R.string.account_shelf_bookmarks,
    "universes" to R.string.account_shelf_universes,
)

data class Pronouns(val subject: String, val possessive: String)

data class ProfileChoices(
    val gender: String = NOT_SAID,
    val dob: String = "",
    val dobPublic: Boolean = false,
    val customPronouns: Boolean = false,
    val dmsFrom: String = "everyone",
    val emailPublic: Boolean = false,
    val emailNotifications: Boolean = true,
    val hideMature: Boolean = false,
    val defaultLanguage: String = "",
    val storyLanguages: List<String> = emptyList(),
    val allowKudos: Boolean = true,
    val defaultProfileTab: String = "stories",
)

data class ProfileTexts(
    val displayName: String,
    val customGender: String,
    val pronounSubject: String,
    val pronounPossessive: String,
    val bio: String,
    val website: String,
    val bluesky: String,
    val fediverse: String,
    val tumblr: String,
    val twitter: String,
    val github: String,
    val discord: String,
)

fun genderChoiceOf(stored: String): String = when (val gender = stored.trim()) {
    "" -> NOT_SAID
    MALE, FEMALE -> gender
    else -> CUSTOM
}

fun storedGender(choice: String, custom: String): String = if (choice == CUSTOM) custom.trim() else choice

fun pronounsFor(choice: String): Pronouns = when (choice) {
    MALE -> Pronouns("he", "his")
    FEMALE -> Pronouns("she", "her")
    else -> Pronouns("", "")
}

fun hasCustomPronouns(profile: ProfileDto): Boolean {
    (val pronounSubject, val pronounPossessive) = profile

    return Pronouns(pronounSubject.trim(), pronounPossessive.trim()) != pronounsFor(genderChoiceOf(profile.gender))
}

fun dateOf(dob: String): LocalDate? = try {
    LocalDate.parse(dob)
} catch (_: DateTimeParseException) {
    null
}

fun isUnder18(dob: String, today: LocalDate): Boolean = dateOf(dob)?.let { Period.between(it, today).years < ADULT_AGE } ?: false

fun pronounHint(choices: ProfileChoices, texts: ProfileTexts): Words {
    (val subject, val possessive) = if (choices.customPronouns) {
        Pronouns(texts.pronounSubject.trim(), texts.pronounPossessive.trim())
    } else {
        pronounsFor(choices.gender)
    }

    return if (subject.isEmpty() && possessive.isEmpty()) {
        words(R.string.account_no_pronouns)
    } else {
        words(R.string.account_pronouns_are, subject, possessive)
    }
}

fun choicesOf(profile: ProfileDto): ProfileChoices {
    (val emailNotifications, val hideMature, val defaultLanguage, val storyLanguages, val allowKudos, val defaultProfileTab) = profile.private ?: PrivateDto()

    return ProfileChoices(
        gender = genderChoiceOf(profile.gender),
        dob = profile.dob,
        dobPublic = profile.dobPublic,
        customPronouns = hasCustomPronouns(profile),
        dmsFrom = profile.dmsFrom.ifEmpty { "everyone" },
        emailPublic = profile.emailPublic,
        emailNotifications = emailNotifications,
        hideMature = hideMature,
        defaultLanguage = defaultLanguage,
        storyLanguages = storyLanguages,
        allowKudos = allowKudos,
        defaultProfileTab = defaultProfileTab.ifEmpty { "stories" },
    )
}

fun profileSave(profile: ProfileDto, choices: ProfileChoices, texts: ProfileTexts): ProfileSaveDto {
    (val subject, val possessive) = if (choices.customPronouns) {
        Pronouns(texts.pronounSubject.trim(), texts.pronounPossessive.trim())
    } else {
        pronounsFor(choices.gender)
    }

    return ProfileSaveDto(
        displayName = texts.displayName.trim(),
        bio = texts.bio,
        bannerPosition = profile.bannerPosition,
        gender = storedGender(choices.gender, texts.customGender),
        pronounSubject = subject,
        pronounPossessive = possessive,
        socialTwitter = texts.twitter.trim(),
        socialDiscord = texts.discord.trim(),
        socialTumblr = texts.tumblr.trim(),
        socialGithub = texts.github.trim(),
        socialBluesky = texts.bluesky.trim(),
        socialFediverse = texts.fediverse.trim(),
        website = texts.website.trim(),
        emailPublic = choices.emailPublic,
        emailNotifications = choices.emailNotifications,
        defaultProfileTab = choices.defaultProfileTab,
        dmsFrom = choices.dmsFrom,
        hideMature = choices.hideMature,
        dob = choices.dob,
        dobPublic = choices.dobPublic,
        allowKudos = choices.allowKudos,
        notificationPopups = profile.private?.notificationPopups ?: false,
        defaultLanguage = choices.defaultLanguage,
        storyLanguages = choices.storyLanguages,
    )
}

fun withBannerFocus(profile: ProfileDto, focus: Float): ProfileSaveDto {
    (
        val emailNotifications,
        val defaultProfileTab,
        val hideMature,
        val allowKudos,
        val notificationPopups,
        val defaultLanguage,
        val storyLanguages,
    ) = profile.private ?: PrivateDto()

    return ProfileSaveDto(
        displayName = profile.displayName,
        bio = profile.bio,
        bannerPosition = focus,
        gender = profile.gender,
        pronounSubject = profile.pronounSubject,
        pronounPossessive = profile.pronounPossessive,
        socialTwitter = profile.socialTwitter,
        socialDiscord = profile.socialDiscord,
        socialTumblr = profile.socialTumblr,
        socialGithub = profile.socialGithub,
        socialBluesky = profile.socialBluesky,
        socialFediverse = profile.socialFediverse,
        website = profile.website,
        emailPublic = profile.emailPublic,
        emailNotifications = emailNotifications,
        defaultProfileTab = defaultProfileTab.ifEmpty { "stories" },
        dmsFrom = profile.dmsFrom,
        hideMature = hideMature,
        dob = profile.dob,
        dobPublic = profile.dobPublic,
        allowKudos = allowKudos,
        notificationPopups = notificationPopups,
        defaultLanguage = defaultLanguage,
        storyLanguages = storyLanguages,
    )
}
