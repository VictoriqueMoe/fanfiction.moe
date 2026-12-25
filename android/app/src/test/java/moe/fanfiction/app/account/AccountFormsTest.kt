package moe.fanfiction.app.account

import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset
import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.sizeWords
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.UNREADABLE
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class AccountFormsTest {
    private val today = LocalDate.of(2026, 12, 20)
    private val now = Instant.parse("2026-12-20T12:00:00Z")
    private val texts = ProfileTexts(
        displayName = " Wren ",
        customGender = " Fae ",
        pronounSubject = " ze ",
        pronounPossessive = "zir",
        bio = "<p>Hello</p>",
        website = " https://wren.example ",
        bluesky = "wren.bsky",
        fediverse = " @wren@fedi.example ",
        tumblr = "wren-t",
        twitter = "wren_x",
        github = "wren-g",
        discord = "wren#1",
    )

    @Test
    fun `the site's answer is shown as a sentence, and its absence as the form's own words`() {
        val fallback = words(R.string.save)

        assertEquals(Said("Username already taken."), formProblem(ApiError.Other(409, null, "username already taken"), fallback))
        assertEquals(fallback, formProblem(ApiError.Other(500, null, ""), fallback))
        assertEquals(words(R.string.problem_too_many_tries), formProblem(ApiError.Other(429, null, "too many requests"), fallback))
        assertEquals(words(R.string.problem_offline), formProblem(ApiError.Offline(), fallback))
        assertEquals(words(R.string.problem_locked), formProblem(ApiError.Locked(), fallback))
        assertEquals(words(R.string.net_answered_with_error, 502), formProblem(ApiError.Other(502, null, "status 502", explained = false), fallback))
        assertEquals(words(R.string.net_unreadable), formProblem(ApiError.Other(200, UNREADABLE, "unreadable answer"), fallback))
        assertEquals("Username already taken.", english(formProblem(ApiError.Other(409, null, "username already taken"), fallback)))
        assertEquals("Too many tries. Wait a little and try again.", english(formProblem(ApiError.Other(429, null, "too many requests"), fallback)))
        assertEquals("No connection. Check your internet and try again.", english(formProblem(ApiError.Offline(), fallback)))
        assertEquals("Your account is locked. You can read, but not change anything.", english(formProblem(ApiError.Locked(), fallback)))
        assertEquals("The site answered with error 502.", english(formProblem(ApiError.Other(502, null, "status 502", explained = false), fallback)))
        assertEquals(
            "The site sent something this version of the app cannot read.",
            english(formProblem(ApiError.Other(200, UNREADABLE, "unreadable answer"), fallback)),
        )
        assertEquals("Is it done?", asSentence(" is it done? "))
    }

    @Test
    fun `every empty or mismatched field of a new account is named`() {
        val empty = registerProblems("", " ", "", "", "", byInvite = true, agreed = false, checkPending = true)

        assertEquals(words(R.string.account_needs_new_username), empty.username)
        assertEquals(words(R.string.account_needs_email), empty.email)
        assertEquals(words(R.string.account_needs_new_password), empty.password)
        assertEquals(words(R.string.account_needs_password_again), empty.confirm)
        assertEquals(words(R.string.account_needs_invite), empty.invite)
        assertEquals(words(R.string.account_needs_agreement), empty.summary)
        assertEquals(
            listOf(
                "Choose a username.",
                "Enter your email address.",
                "Choose a password.",
                "Enter the password again.",
                "Enter the invite code you were given.",
                "Agree to the Terms and the Content policy to create an account.",
            ),
            listOf(empty.username, empty.email, empty.password, empty.confirm, empty.invite, empty.summary).map { english(it) },
        )
        assertTrue(empty.any)
    }

    @Test
    fun `a new account with everything filled in has no problems, and needs no invite when the site is open`() {
        val filled = registerProblems("wren", "w@x.example", "long words", "long words", "", byInvite = false, agreed = true, checkPending = false)

        assertFalse(filled.any)
        assertEquals(words(R.string.account_passwords_differ), registerProblems("wren", "w@x.example", "one", "two", "", false, true, false).confirm)
        assertEquals(words(R.string.account_check_needed), registerProblems("wren", "w@x.example", "one", "one", "", false, true, true).summary)
        assertEquals("The passwords do not match.", english(registerProblems("wren", "w@x.example", "one", "two", "", false, true, false).confirm))
        assertEquals("Complete the verification check.", english(registerProblems("wren", "w@x.example", "one", "one", "", false, true, true).summary))
    }

    @Test
    fun `gender is one of the site's choices or the member's own word`() {
        assertEquals(NOT_SAID, genderChoiceOf("  "))
        assertEquals(FEMALE, genderChoiceOf("Female"))
        assertEquals(CUSTOM, genderChoiceOf("Fae"))
        assertEquals("Fae", storedGender(CUSTOM, " Fae "))
        assertEquals("Male", storedGender(MALE, "ignored"))
        assertEquals("", storedGender(NOT_SAID, "ignored"))
    }

    @Test
    fun `pronouns follow the gender unless the member wrote their own`() {
        assertEquals(Pronouns("she", "her"), pronounsFor(FEMALE))
        assertEquals(Pronouns("", ""), pronounsFor(CUSTOM))
        assertFalse(hasCustomPronouns(ProfileDto(gender = "Male", pronounSubject = "he", pronounPossessive = "his")))
        assertTrue(hasCustomPronouns(ProfileDto(gender = "Male", pronounSubject = "they", pronounPossessive = "their")))
        assertEquals(words(R.string.account_no_pronouns), pronounHint(ProfileChoices(gender = CUSTOM), texts))
        assertEquals(words(R.string.account_pronouns_are, "ze", "zir"), pronounHint(ProfileChoices(gender = CUSTOM, customPronouns = true), texts))
        assertEquals(words(R.string.account_pronouns_are, "he", "his"), pronounHint(ProfileChoices(gender = MALE), texts))
        assertEquals("No pronouns are shown on your profile.", english(pronounHint(ProfileChoices(gender = CUSTOM), texts)))
        assertEquals("Your pronouns are ze/zir.", english(pronounHint(ProfileChoices(gender = CUSTOM, customPronouns = true), texts)))
        assertEquals("Your pronouns are he/his.", english(pronounHint(ProfileChoices(gender = MALE), texts)))
    }

    @Test
    fun `the form starts from the stored profile, with the site's defaults where nothing is stored`() {
        val stored = choicesOf(
            ProfileDto(
                gender = "Fae",
                dob = "1990-01-02",
                dobPublic = true,
                dmsFrom = "following",
                emailPublic = true,
                private = PrivateDto(hideMature = true, defaultLanguage = "ja", storyLanguages = listOf("ja"), allowKudos = false, defaultProfileTab = "series"),
            ),
        )
        val bare = choicesOf(ProfileDto())

        assertEquals(CUSTOM, stored.gender)
        assertEquals("following", stored.dmsFrom)
        assertTrue(stored.hideMature)
        assertEquals("ja", stored.defaultLanguage)
        assertEquals(listOf("ja"), stored.storyLanguages)
        assertFalse(stored.allowKudos)
        assertEquals("series", stored.defaultProfileTab)
        assertEquals("everyone", bare.dmsFrom)
        assertEquals("stories", bare.defaultProfileTab)
        assertEquals(NOT_SAID, bare.gender)
    }

    @Test
    fun `under 18 is counted to the day, and a missing date is not under 18`() {
        assertTrue(isUnder18("2008-12-21", today))
        assertFalse(isUnder18("2008-12-20", today))
        assertFalse(isUnder18("", today))
    }

    @Test
    fun `saving the profile sends every field, trimmed, and keeps what the form does not show`() {
        val profile = ProfileDto(bannerPosition = 30f, private = PrivateDto(notificationPopups = true))
        val choices = ProfileChoices(gender = CUSTOM, dob = "1990-01-02", customPronouns = true, dmsFrom = "nobody", storyLanguages = listOf("en"))

        val save = profileSave(profile, choices, texts)

        assertEquals("Wren", save.displayName)
        assertEquals("Fae", save.gender)
        assertEquals("ze", save.pronounSubject)
        assertEquals("https://wren.example", save.website)
        assertEquals(30f, save.bannerPosition)
        assertTrue(save.notificationPopups)
        assertEquals("nobody", save.dmsFrom)
        assertEquals(listOf("en"), save.storyLanguages)
        assertEquals("she", profileSave(profile, choices.copy(gender = FEMALE, customPronouns = false), texts).pronounSubject)
    }

    @Test
    fun `moving the banner sends the stored profile back with only the focus changed`() {
        val profile = ProfileDto(
            displayName = "Wren",
            bio = "<p>Hi</p>",
            gender = "Fae",
            dmsFrom = "following",
            dob = "1990-01-02",
            private = PrivateDto(hideMature = true, defaultProfileTab = "series", storyLanguages = listOf("ja")),
        )

        val save = withBannerFocus(profile, 80f)

        assertEquals(80f, save.bannerPosition)
        assertEquals("Wren", save.displayName)
        assertEquals("Fae", save.gender)
        assertEquals("following", save.dmsFrom)
        assertTrue(save.hideMature)
        assertEquals("series", save.defaultProfileTab)
        assertEquals(listOf("ja"), save.storyLanguages)
    }

    @Test
    fun `a member is told about a site notice, a lock and an unverified address`() {
        val member = UserDto(locked = true, lockReason = "Spam", private = PrivateDto(emailVerified = false))

        val notices = noticesFor(member, "Back at noon", now)

        assertEquals(
            listOf(words(R.string.account_notice), words(R.string.account_locked), words(R.string.account_verify_your_email)),
            notices.map { it.title },
        )
        assertEquals(listOf(Said("Back at noon")), notices[0].lines)
        assertEquals(words(R.string.account_lock_reason, "Spam"), notices[1].lines.first())
        assertEquals(listOf("Notice", "Your account is locked", "Verify your email address"), notices.map { english(it.title) })
        assertEquals("Reason: Spam", english(notices[1].lines.first()))
        assertTrue(notices[2].canResend)
        assertTrue(noticesFor(UserDto(private = PrivateDto(emailVerified = true)), " ", now).isEmpty())
        assertTrue(noticesFor(null, "", now).isEmpty())
    }

    @Test
    fun `the unverified notice gives the day everything stops working only while that day is still ahead`() {
        assertEquals(words(R.string.account_unverified_until, "25 December 2026"), unverifiedWords("2026-12-25T00:00:00Z", now, ZoneOffset.UTC))
        assertEquals(words(R.string.account_unverified), unverifiedWords("2026-12-01T00:00:00Z", now, ZoneOffset.UTC))
        assertEquals(words(R.string.account_unverified), unverifiedWords("", now, ZoneOffset.UTC))
        assertEquals(
            "Open the link we emailed you. Until 25 December 2026 everything works as normal; after that you need to verify before you post, comment or change your account.",
            english(unverifiedWords("2026-12-25T00:00:00Z", now, ZoneOffset.UTC)),
        )
        assertEquals("Open the link we emailed you before you post, comment or change your account.", english(unverifiedWords("", now, ZoneOffset.UTC)))
        assertEquals(
            "fanfiction.moe recovery codes\nEach code works once.\n\naaaaa-bbbbb\nccccc-ddddd",
            english(recoveryCodesText("fanfiction.moe", listOf("aaaaa-bbbbb", "ccccc-ddddd"))),
        )
    }

    @Test
    fun `recovery codes are copied with the site's name and one code a line`() {
        assertEquals(
            Joined(
                listOf(
                    words(R.string.account_recovery_codes_title, "fanfiction.moe"),
                    words(R.string.account_recovery_codes_once),
                    Said(""),
                    Said("aaaaa-bbbbb"),
                    Said("ccccc-ddddd"),
                ),
                "\n",
            ),
            recoveryCodesText("fanfiction.moe", listOf("aaaaa-bbbbb", "ccccc-ddddd")),
        )
    }

    @Test
    fun `a wrong code or password is said plainly`() {
        val fallback = words(R.string.account_two_factor_not_set_up)

        assertEquals(words(R.string.account_code_not_right), stepProblem(ApiError.Other(400, "invalid_code", "that code is not right"), fallback))
        assertEquals(words(R.string.account_current_password_incorrect), stepProblem(ApiError.Other(403, "incorrect_password", "x"), fallback))
        assertEquals(fallback, stepProblem(ApiError.Other(500, null, ""), fallback))
        assertEquals("That code is not right. Check it and try again.", english(stepProblem(ApiError.Other(400, "invalid_code", "that code is not right"), fallback)))
        assertEquals("Your current password is incorrect.", english(stepProblem(ApiError.Other(403, "incorrect_password", "x"), fallback)))
    }

    @Test
    fun `a picture over the site's size is refused before it is sent, and no size limit refuses nothing`() {
        val picture = Picture("content://p", "cat.gif", 3 * 1024 * 1024, "image/gif")

        assertEquals(
            words(R.string.account_picture_too_large, "cat.gif", sizeWords(picture.size), sizeWords(1024 * 1024)),
            tooLarge(picture, 1024 * 1024),
        )
        assertEquals("cat.gif is too large (3.0 MB). Pictures can be up to 1.0 MB.", english(tooLarge(picture, 1024 * 1024)))
        assertNull(tooLarge(picture, 10 * 1024 * 1024))
        assertNull(tooLarge(picture, 0))
    }

    @Test
    fun `about you is refused over the site's length`() {
        assertEquals(words(R.string.account_about_too_long, 5001, 5000), aboutTooLong(5001))
        assertEquals("About you is too long: 5001 of 5000 characters.", english(aboutTooLong(5001)))
        assertNull(aboutTooLong(5000))
    }

    @Test
    fun `a verification that failed can be tried again only when the fault may pass`() {
        assertTrue(verifyFailure(ApiError.Offline()).canRetry)
        assertTrue(verifyFailure(ApiError.Other(503, null, "busy")).canRetry)

        (val problem, val canRetry) = verifyFailure(ApiError.Other(400, null, "verification link is invalid or has expired"))

        assertFalse(canRetry)
        assertEquals(Said("Verification link is invalid or has expired."), problem)
    }
}
