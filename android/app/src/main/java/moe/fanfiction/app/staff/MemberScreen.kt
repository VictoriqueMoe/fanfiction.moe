package moe.fanfiction.app.staff

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.account.copySecret
import moe.fanfiction.app.net.dto.AuditEntryDto
import moe.fanfiction.app.net.dto.StaffMemberDto
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.rememberField
import moe.fanfiction.app.ui.textOf

@Composable
fun MemberScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: MemberViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val member, val problem, val permissions, val busy, val failed, val notes, val deleted, val renamed) = state

    LaunchedEffect(deleted) {
        if (deleted) {
            onBack()
        }
    }

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        PageHead(
            title = member?.let { it.displayName.ifEmpty { it.username } } ?: stringResource(R.string.staff_member),
            fill = Site.colours.ice,
            onBack = onBack,
            crumb = stringResource(R.string.staff_section_members),
            back = stringResource(R.string.staff_back_to_members),
        )
        Column(Modifier.padding(horizontal = 16.dp, vertical = 14.dp).navigationBarsPadding(), verticalArrangement = Arrangement.spacedBy(24.dp)) {
            when {
                problem != null && member == null -> ProblemView(problem, model::load, onLogIn)
                member == null -> Text(stringResource(R.string.staff_loading_member), color = Site.colours.muted)
                else -> {
                    Facts(member, onOpen)
                    if (problem != null) {
                        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text(stringResource(R.string.staff_member_not_up_to_date), color = Site.colours.danger)
                            SiteButton(stringResource(R.string.try_again), model::load, primary = false, small = true)
                        }
                    }
                    for (part in partsFor(permissions)) {
                        Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(top = 12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                            SectionTitle(stringResource(part.title))
                            Hint(stringResource(part.about))
                            failed[part]?.let { Text(textOf(it), color = Site.colours.danger) }
                            notes[part]?.let { Text(textOf(it)) }
                            when (part) {
                                MemberPart.Standing -> Standing(member, busy, model)
                                MemberPart.Role -> Role(member, busy, model)
                                MemberPart.Email -> Email(member, state, model)
                                MemberPart.DisplayName -> DisplayName(member, busy, renamed, model)
                                MemberPart.Password -> Password(state, model)
                                MemberPart.History -> History(state, model, onLogIn)
                                MemberPart.Delete -> Delete(member, busy, model)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Facts(member: StaffMemberDto, onOpen: (Destination) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text("@${member.username}")
        Text(stringResource(R.string.staff_role_is, textOf(roleLabel(member.role))))
        Text(stringResource(R.string.staff_joined, shortDay(member.createdAt)))
        TextButton(stringResource(R.string.staff_open_their_profile), { onOpen(Destination.Profile(member.username)) })
    }
}

@Composable
private fun Standing(member: StaffMemberDto, busy: Boolean, model: MemberViewModel) {
    val banReason = rememberField(member.banned)
    val lockReason = rememberField(member.locked)
    var asking by rememberSaveable { mutableStateOf("") }

    if (member.banned) {
        Text(textOf(bannedWords(member, ::shortDay)))
        SiteButton(stringResource(R.string.staff_lift_ban), model::unban, primary = false, enabled = !busy)
    } else {
        SiteField(stringResource(R.string.staff_ban_reason), banReason)
        Hint(stringResource(R.string.staff_ban_hint))
        SiteButton(stringResource(R.string.staff_ban), { asking = "ban" }, primary = false, enabled = !busy)
    }
    if (member.locked) {
        Text(textOf(lockedWords(member, ::shortDay)))
        SiteButton(stringResource(R.string.staff_unlock), model::unlock, primary = false, enabled = !busy)
    } else {
        SiteField(stringResource(R.string.staff_lock_reason), lockReason)
        Hint(stringResource(R.string.staff_lock_hint))
        SiteButton(stringResource(R.string.staff_lock), { asking = "lock" }, primary = false, enabled = !busy)
    }
    Text(stringResource(R.string.staff_log_out_everywhere_about))
    SiteButton(stringResource(R.string.staff_log_out_everywhere), { asking = "logout" }, primary = false, enabled = !busy)

    when (asking) {
        "ban" -> ConfirmDialog(stringResource(R.string.staff_ban_question, member.username), stringResource(R.string.staff_ban), stringResource(R.string.cancel), {
            asking = ""
            model.ban(banReason.text.toString())
        }, { asking = "" })
        "lock" -> ConfirmDialog(stringResource(R.string.staff_lock_question, member.username), stringResource(R.string.staff_lock), stringResource(R.string.cancel), {
            asking = ""
            model.lock(lockReason.text.toString())
        }, { asking = "" })
        "logout" -> ConfirmDialog(
            stringResource(R.string.staff_log_out_everywhere_question, member.username),
            stringResource(R.string.staff_log_out_everywhere),
            stringResource(R.string.cancel),
            {
                asking = ""
                model.logOutEverywhere()
            },
            { asking = "" },
        )
    }
}

@Composable
private fun Role(member: StaffMemberDto, busy: Boolean, model: MemberViewModel) {
    var chosen by rememberSaveable(member.role) { mutableStateOf(member.role) }

    if (member.role == SUPER_ADMIN) {
        Text(stringResource(R.string.staff_super_admin_fixed))
        return
    }

    SitePickOne(stringResource(R.string.staff_role), roleChoices.map { [value, label] -> Choice(value, stringResource(label)) }, chosen, { chosen = it })
    SiteButton(stringResource(R.string.staff_save_role), { model.setRole(chosen) }, primary = false, enabled = !busy && chosen != member.role)
}

@Composable
private fun Email(member: StaffMemberDto, state: MemberState, model: MemberViewModel) {
    (val permissions, val busy) = state
    val typed = rememberField(member.email)

    Text(
        when {
            member.email.isEmpty() -> stringResource(R.string.staff_no_email)
            member.emailVerified -> stringResource(R.string.staff_email_verified, member.email)
            else -> stringResource(R.string.staff_email_not_verified, member.email)
        },
    )
    if (SET_EMAIL_VERIFIED in permissions && member.email.isNotEmpty()) {
        SiteButton(
            text = stringResource(if (member.emailVerified) R.string.staff_mark_not_verified else R.string.staff_mark_verified),
            onClick = { model.setVerified(!member.emailVerified) },
            primary = !member.emailVerified,
            enabled = !busy,
        )
    }
    if (MANAGE_USER_EMAIL in permissions) {
        SiteField(stringResource(R.string.staff_new_email), typed, keyboard = KeyboardOptions(keyboardType = KeyboardType.Email))
        SiteButton(stringResource(R.string.staff_change_email), { model.changeEmail(typed.text.toString()) }, primary = false, enabled = !busy && typed.text.isNotBlank())
    }
}

@Composable
private fun DisplayName(member: StaffMemberDto, busy: Boolean, renamed: Int, model: MemberViewModel) {
    val typed = rememberField(member.displayName, renamed, text = member.displayName)

    SiteField(stringResource(R.string.staff_display_name), typed)
    SiteButton(
        text = stringResource(R.string.staff_save_display_name),
        onClick = { model.changeDisplayName(typed.text.toString()) },
        primary = false,
        enabled = !busy && typed.text.toString() != member.displayName,
    )
    SiteCheckbox(
        label = stringResource(R.string.staff_stop_name_changes),
        checked = member.displayNameLocked,
        onChange = model::lockDisplayName,
        hint = stringResource(R.string.staff_stop_name_changes_hint),
        enabled = !busy,
    )
}

@Composable
private fun Password(state: MemberState, model: MemberViewModel) {
    (val busy, val password) = state
    val context = LocalContext.current
    val copyLabel = stringResource(R.string.staff_new_password)
    var asking by rememberSaveable { mutableStateOf(false) }
    var copied by rememberSaveable(password) { mutableStateOf(false) }

    SiteButton(stringResource(R.string.staff_reset_password), { asking = true }, primary = false, enabled = !busy)
    if (password != null) {
        Text(stringResource(R.string.staff_new_password_once), style = SiteText.heading)
        Text(password)
        SiteButton(stringResource(if (copied) R.string.staff_copied else R.string.staff_copy_password), {
            copySecret(context, copyLabel, password)
            copied = true
        }, primary = false, small = true)
    }

    if (asking) {
        ConfirmDialog(stringResource(R.string.staff_reset_password_question), stringResource(R.string.staff_reset_password), stringResource(R.string.cancel), {
            asking = false
            model.resetPassword()
        }, { asking = false })
    }
}

@Composable
private fun History(state: MemberState, model: MemberViewModel, onLogIn: () -> Unit) {
    (val history, val historyProblem) = state

    when {
        historyProblem != null -> ProblemView(historyProblem, model::loadHistory, onLogIn)
        history == null -> Text(stringResource(R.string.staff_loading_history), color = Site.colours.muted)
        history.isEmpty() -> Text(stringResource(R.string.staff_nothing_recorded))
        else -> for (entry in history) {
            AuditRow(entry)
        }
    }
}

@Composable
fun AuditRow(entry: AuditEntryDto, modifier: Modifier = Modifier, subject: (@Composable () -> Unit)? = null) {
    Column(modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 8.dp)) {
        Text(textOf(auditLabel(entry.action)))
        Text(stringResource(R.string.staff_audit_when_by, shortDay(entry.createdAt), textOf(auditBy(entry))), style = SiteText.small, color = Site.colours.muted)
        subject?.invoke()
        if (entry.details.isNotEmpty()) {
            Text(entry.details, style = SiteText.small)
        }
    }
}

@Composable
private fun Delete(member: StaffMemberDto, busy: Boolean, model: MemberViewModel) {
    var deleting by rememberSaveable { mutableStateOf(false) }

    SiteButton(stringResource(R.string.staff_delete_account), { deleting = true }, primary = false, enabled = !busy)

    if (deleting) {
        val typed = rememberTextFieldState()

        SiteSheet(stringResource(R.string.staff_delete_member_question, member.username), { deleting = false }) {
            SiteField(
                label = stringResource(R.string.staff_type_to_confirm, member.username),
                state = typed,
                keyboard = KeyboardOptions(capitalization = KeyboardCapitalization.None, autoCorrectEnabled = false),
            )
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SiteButton(stringResource(R.string.staff_delete_for_good), {
                    deleting = false
                    model.delete()
                }, enabled = !busy && typed.text.toString() == member.username)
                SiteButton(stringResource(R.string.cancel), { deleting = false }, primary = false)
            }
        }
    }
}
