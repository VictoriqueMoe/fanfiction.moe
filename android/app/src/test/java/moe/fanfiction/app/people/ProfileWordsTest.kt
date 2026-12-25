package moe.fanfiction.app.people

import java.time.LocalDate
import moe.fanfiction.app.R
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.ProfileStatsDto
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ProfileWordsTest {
    private val today = LocalDate.of(2026, 12, 18)

    @Test
    fun `the card shows only what the member gave`() {
        val profile = ProfileDto(createdAt = "2026-03-04T10:00:00Z", dob = "2000-12-19", stats = ProfileStatsDto(followerCount = 1))

        assertEquals(
            listOf(
                R.string.people_member_since to Said("March 2026"),
                R.string.people_born to words(R.string.people_born_with_age, "19 December 2000", pluralWords(R.plurals.people_years_old, 25)),
                R.string.people_followed_by to pluralWords(R.plurals.people_readers, 1),
            ),
            profileFacts(profile, today),
        )
        assertEquals(
            listOf(R.string.people_followed_by to pluralWords(R.plurals.people_readers, 0), R.string.people_account to words(R.string.people_banned)),
            profileFacts(ProfileDto(banned = true), today),
        )
        assertEquals("she/her", identityLine(ProfileDto(pronounSubject = "she", pronounPossessive = " her ")))
        assertEquals("woman, she", identityLine(ProfileDto(gender = "woman", pronounSubject = "she")))
        assertEquals("", identityLine(ProfileDto()))
    }

    @Test
    fun `links go only where the site sends them`() {
        val profile = ProfileDto(
            website = "https://ink.example/about",
            socialBluesky = "@ink.bsky.social",
            socialTumblr = "Ink-Well",
            socialTwitter = "@@ink",
            socialGithub = "ink well",
            socialDiscord = "ink#1",
            email = "ink@example.com",
            emailPublic = true,
        )

        assertEquals(
            listOf(
                ProfileLink(R.string.people_link_website, "ink.example", "https://ink.example/about"),
                ProfileLink(R.string.people_link_bluesky, "@ink.bsky.social", "https://bsky.app/profile/ink.bsky.social"),
                ProfileLink(R.string.people_link_tumblr, "Ink-Well", "https://ink-well.tumblr.com"),
                ProfileLink(R.string.people_link_x, "@ink", "https://x.com/ink"),
                ProfileLink(R.string.people_link_github, "ink well", "https://github.com/ink%20well"),
                ProfileLink(R.string.people_link_discord, "ink#1", null),
                ProfileLink(R.string.people_link_email, "ink@example.com", "mailto:ink@example.com"),
            ),
            profileLinks(profile),
        )
    }

    @Test
    fun `a fediverse account links to its own server, or is only shown when it names none`() {
        val expected = mapOf(
            "@fox@mastodon.social" to ("@fox@mastodon.social" to "https://mastodon.social/@fox"),
            " fox@Fedi.Example " to ("@fox@Fedi.Example" to "https://fedi.example/@fox"),
            "https://pleroma.example/users/fox/" to ("pleroma.example/users/fox" to "https://pleroma.example/users/fox/"),
            "@fox" to ("fox" to null),
            "fox@evil.example/path" to ("fox@evil.example/path" to null),
            "javascript:alert(1)" to ("javascript:alert(1)" to null),
        )

        for ((raw, link) in expected) {
            assertEquals(
                listOf(ProfileLink(R.string.people_link_fediverse, link.first, link.second)),
                profileLinks(ProfileDto(socialFediverse = raw)),
            )
        }
    }

    @Test
    fun `an address that is not a web page, a blog name that is not one and a private email are not links`() {
        val links = profileLinks(ProfileDto(website = "javascript:alert(1)", socialTumblr = "not a blog", email = "ink@example.com"))

        assertEquals(listOf(ProfileLink(R.string.people_link_tumblr, "not a blog", null)), links)
    }

    @Test
    fun `staff cannot be blocked, and letters follow the member's choice`() {
        assertFalse(canBeBlocked(ProfileDto(role = "moderator")))
        assertTrue(canBeBlocked(ProfileDto(role = "wrangler")))
        assertTrue(canBeBlocked(ProfileDto()))
        assertFalse(takesLetters(ProfileDto(dmsFrom = "nobody")))
        assertTrue(takesLetters(ProfileDto(dmsFrom = "following")))
        assertEquals(words(R.string.people_role_member), roleName(""))
        assertEquals(words(R.string.people_role_super_admin), roleName("super_admin"))
        assertEquals("Member", english(roleName("")))
        assertEquals("Super admin", english(roleName("super_admin")))
    }

    @Test
    fun `a report carries its reason and anything typed, as text and nothing else`() {
        val report = reportOf(ReportTarget("bookmark", "story", R.string.people_what_bookmark_note, "owner"), "Spam or advertising", "<b>buy</b>\n\nnow")

        assertEquals("<p>Spam or advertising</p><p>&lt;b&gt;buy&lt;/b&gt;</p><p>now</p>", report.reason)
        assertEquals(listOf("bookmark", "story", "owner"), listOf(report.targetType, report.targetId, report.contextId))
        assertEquals("<p>Something else</p>", reportOf(ReportTarget("user", "u", R.string.people_what_member), "Something else", "  ").reason)
    }
}
