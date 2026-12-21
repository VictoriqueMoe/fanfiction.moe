package moe.fanfiction.app.staff

import moe.fanfiction.app.Destination
import moe.fanfiction.app.english
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.net.dto.AuditEntryDto
import moe.fanfiction.app.net.dto.InviteDto
import moe.fanfiction.app.net.dto.StaffMemberDto
import moe.fanfiction.app.net.dto.StaffReportDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class StaffWordsTest {
    private val wren = UserDto(id = "u1", username = "wren", displayName = "Wren")

    @Test
    fun `the back office shows only the sections a role may open, and none without the panel permission`() {
        assertEquals(
            listOf(StaffSection.Members, StaffSection.Reports),
            sectionsFor(listOf(VIEW_ADMIN_PANEL, VIEW_USERS, MANAGE_REPORTS, BAN_USER)),
        )
        assertTrue(sectionsFor(listOf(VIEW_USERS, MANAGE_REPORTS)).isEmpty())
        assertEquals(
            listOf(StaffSection.Invites, StaffSection.Roles, StaffSection.Announcements, StaffSection.Genres, StaffSection.BannedGifs, StaffSection.Settings),
            sectionsFor(listOf(VIEW_ADMIN_PANEL, MANAGE_ROLES, MANAGE_SETTINGS)),
        )
    }

    @Test
    fun `a member's page shows only the parts the role may use`() {
        assertEquals(listOf(MemberPart.Standing, MemberPart.DisplayName), partsFor(listOf(VIEW_USERS, BAN_USER, MANAGE_USER_ACCOUNT)))
        assertEquals(listOf(MemberPart.Email), partsFor(listOf(SET_EMAIL_VERIFIED)))
        assertTrue(partsFor(emptyList()).isEmpty())
    }

    @Test
    fun `roles, audit actions and standing are named in plain words`() {
        assertEquals(words(R.string.staff_role_moderator), roleLabel("moderator"))
        assertEquals(words(R.string.staff_role_member), roleLabel(""))
        assertEquals(words(R.string.staff_audit_ban_user), auditLabel("ban_user"))
        assertEquals(Said("fanfic delete admin"), auditLabel("fanfic_delete_admin"))
        assertEquals(words(R.string.staff_a_deleted_account), auditBy(AuditEntryDto()))
        assertEquals(Said("Wren"), auditBy(AuditEntryDto(actorName = "Wren")))
        assertEquals(
            Joined(listOf(words(R.string.staff_role_moderator), words(R.string.staff_banned), words(R.string.staff_joined, "5 Dec 2026")), ", "),
            standing(StaffMemberDto(role = "moderator", banned = true, createdAt = "2026-12-05T10:00:00Z")),
        )
    }

    @Test
    fun `a ban and a lock say when, by whom and why when those are known`() {
        val day: (String) -> String = { "5 Dec 2026" }

        assertEquals(
            words(
                R.string.staff_standing_with_reason,
                Joined(listOf(words(R.string.staff_banned), words(R.string.staff_on_day, "5 Dec 2026"), words(R.string.staff_by, "Wren"))),
                "spam",
            ),
            bannedWords(StaffMemberDto(banned = true, bannedAt = "x", bannedBy = wren, banReason = "spam"), day),
        )
        assertEquals(words(R.string.staff_standing_sentence, Joined(listOf(words(R.string.staff_banned)))), bannedWords(StaffMemberDto(banned = true), day))
        assertEquals(
            words(R.string.staff_standing_with_reason, Joined(listOf(words(R.string.staff_locked), words(R.string.staff_on_day, "5 Dec 2026"))), "cooling off"),
            lockedWords(StaffMemberDto(locked = true, lockedAt = "x", lockReason = "cooling off"), day),
        )
    }

    @Test
    fun `a report names what was reported and leads to it, and a letter has nowhere to open`() {
        val comment = StaffReportDto(targetType = "chapter_comment", targetId = "c9", contextId = "ch1")

        assertEquals(words(R.string.staff_report_chapter_comment), reportLabel(comment))
        assertEquals("A comment on a chapter", english(reportLabel(comment)))
        assertEquals(Destination.Comments(CommentKind.Chapter, "ch1", "c9"), reportedPlace(comment))
        assertEquals(Destination.Story("s1"), reportedPlace(StaffReportDto(targetType = "fanfic", targetId = "s1")))
        assertEquals(Destination.Profile("wren", "bookmarks"), reportedPlace(StaffReportDto(targetType = "bookmark", targetId = "b1", subject = wren)))
        assertNull(reportedPlace(StaffReportDto(targetType = "bookmark", targetId = "b1")))
        assertNull(reportedPlace(StaffReportDto(targetType = "chat_message", targetId = "m1")))
        assertEquals(words(R.string.staff_by, words(R.string.staff_moderator_who_left)), dealtWithBy(StaffReportDto()))
        assertEquals("by a moderator who has since left", english(dealtWithBy(StaffReportDto())))
    }

    @Test
    fun `an invite says whether it was used`() {
        assertEquals(words(R.string.staff_invite_unused, "5 Dec 2026"), inviteWords(InviteDto("abc", createdAt = "2026-12-05T10:00:00Z")))
        assertEquals(
            words(R.string.staff_invite_used, "6 Dec 2026"),
            inviteWords(InviteDto("abc", usedAt = "2026-12-06T10:00:00Z", createdAt = "2026-12-05T10:00:00Z")),
        )
    }

    @Test
    fun `settings send only what changed, count the changes and convert megabytes`() {
        val saved = mapOf("site_name" to "fanfiction.moe", "smtp_password" to SECRET_MASK, "max_body_size" to "52428800")
        val draft = saved + ("site_name" to "Fanfic") + ("max_body_size" to megabytesToBytes("64"))

        assertEquals(mapOf("site_name" to "Fanfic", "max_body_size" to "67108864"), changedSettings(saved, draft))
        assertEquals("50", bytesToMegabytes("52428800"))
        assertEquals("0", bytesToMegabytes("nonsense"))
        assertEquals(words(R.string.staff_site_no_changes), saveWords(0))
        assertEquals(pluralWords(R.plurals.staff_site_save_changes, 1), saveWords(1))
        assertEquals(pluralWords(R.plurals.staff_site_save_changes, 3), saveWords(3))
        assertEquals(words(R.string.staff_site_everything_saved), unsavedWords(0))
        assertEquals(pluralWords(R.plurals.staff_site_changes_unsaved, 2), unsavedWords(2))
        assertEquals(listOf("No changes to save", "Save 1 change", "Save 3 changes"), listOf(0, 1, 3).map { english(saveWords(it)) })
        assertEquals(listOf("Everything is saved.", "2 changes not saved yet."), listOf(0, 2).map { english(unsavedWords(it)) })
    }

    @Test
    fun `the staff words people read are worded as they always were`() {
        val day: (String) -> String = { "5 Dec 2026" }

        assertEquals("Moderator", english(roleLabel("moderator")))
        assertEquals("Member", english(roleLabel("")))
        assertEquals("Banned", english(auditLabel("ban_user")))
        assertEquals("fanfic delete admin", english(auditLabel("fanfic_delete_admin")))
        assertEquals("a deleted account", english(auditBy(AuditEntryDto())))
        assertEquals("Wren", english(auditBy(AuditEntryDto(actorName = "Wren"))))
        assertEquals(
            "Moderator, Banned, Joined 5 Dec 2026",
            english(standing(StaffMemberDto(role = "moderator", banned = true, createdAt = "2026-12-05T10:00:00Z"))),
        )
        assertEquals("Banned.", english(bannedWords(StaffMemberDto(banned = true), day)))
        assertEquals(
            "Locked on 5 Dec 2026. Reason: cooling off",
            english(lockedWords(StaffMemberDto(locked = true, lockedAt = "x", lockReason = "cooling off"), day)),
        )
        assertEquals("Created 5 Dec 2026, unused", english(inviteWords(InviteDto("abc", createdAt = "2026-12-05T10:00:00Z"))))
        assertEquals("Used 6 Dec 2026", english(inviteWords(InviteDto("abc", usedAt = "2026-12-06T10:00:00Z", createdAt = "2026-12-05T10:00:00Z"))))
    }

    @Test
    fun `a setting that depends on another shows only while that one has the right value, and every key is listed once`() {
        val host = settingSections.flatMap { it.fields }.first { it.key == "smtp_host" }
        val keys = settingSections.flatMap { it.fields }.map { it.key }

        assertTrue(isShown(host, mapOf("email_provider" to "smtp")))
        assertFalse(isShown(host, mapOf("email_provider" to "cloudflare")))
        assertEquals(keys.size, keys.toSet().size)
        assertTrue(settingSections.flatMap { it.fields }.filter { it.kind == SettingKind.Pick }.all { it.options.isNotEmpty() })
    }
}
