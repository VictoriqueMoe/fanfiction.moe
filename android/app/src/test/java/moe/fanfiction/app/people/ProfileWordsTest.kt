package moe.fanfiction.app.people

import java.time.LocalDate
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.ProfileStatsDto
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
            listOf("Member since" to "March 2026", "Born" to "19 December 2000 (25 years old)", "Followed by" to "1 reader"),
            profileFacts(profile, today),
        )
        assertEquals(listOf("Followed by" to "0 readers", "Account" to "Banned"), profileFacts(ProfileDto(banned = true), today))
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
                ProfileLink("Website", "ink.example", "https://ink.example/about"),
                ProfileLink("Bluesky", "@ink.bsky.social", "https://bsky.app/profile/ink.bsky.social"),
                ProfileLink("Tumblr", "Ink-Well", "https://ink-well.tumblr.com"),
                ProfileLink("X", "@ink", "https://x.com/ink"),
                ProfileLink("GitHub", "ink well", "https://github.com/ink%20well"),
                ProfileLink("Discord", "ink#1", null),
                ProfileLink("Email", "ink@example.com", "mailto:ink@example.com"),
            ),
            profileLinks(profile),
        )
    }

    @Test
    fun `an address that is not a web page, a blog name that is not one and a private email are not links`() {
        val links = profileLinks(ProfileDto(website = "javascript:alert(1)", socialTumblr = "not a blog", email = "ink@example.com"))

        assertEquals(listOf(ProfileLink("Tumblr", "not a blog", null)), links)
    }

    @Test
    fun `staff cannot be blocked, and letters follow the member's choice`() {
        assertFalse(canBeBlocked(ProfileDto(role = "moderator")))
        assertTrue(canBeBlocked(ProfileDto(role = "wrangler")))
        assertTrue(canBeBlocked(ProfileDto()))
        assertFalse(takesLetters(ProfileDto(dmsFrom = "nobody")))
        assertTrue(takesLetters(ProfileDto(dmsFrom = "following")))
        assertEquals("Member", roleName(""))
        assertEquals("Super admin", roleName("super_admin"))
    }

    @Test
    fun `a report carries its reason and anything typed, as text and nothing else`() {
        val report = reportOf(ReportTarget("bookmark", "story", "bookmark note", "owner"), "Spam or advertising", "<b>buy</b>\n\nnow")

        assertEquals("<p>Spam or advertising</p><p>&lt;b&gt;buy&lt;/b&gt;</p><p>now</p>", report.reason)
        assertEquals(listOf("bookmark", "story", "owner"), listOf(report.targetType, report.targetId, report.contextId))
        assertEquals("<p>Something else</p>", reportOf(ReportTarget("user", "u", "member"), "Something else", "  ").reason)
    }
}
