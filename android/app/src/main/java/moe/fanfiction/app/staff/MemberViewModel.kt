package moe.fanfiction.app.staff

import androidx.annotation.StringRes
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.StaffRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.net.dto.AuditEntryDto
import moe.fanfiction.app.net.dto.StaffMemberDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val HISTORY_ROWS = 50

enum class MemberPart(@StringRes val title: Int, @StringRes val about: Int) {
    Standing(R.string.staff_standing, R.string.staff_standing_about),
    Role(R.string.staff_role, R.string.staff_role_about),
    Email(R.string.staff_email, R.string.staff_email_about),
    DisplayName(R.string.staff_display_name, R.string.staff_display_name_about),
    Password(R.string.staff_password, R.string.staff_password_about),
    History(R.string.staff_history, R.string.staff_history_about),
    Delete(R.string.staff_delete_account, R.string.staff_delete_account_about),
}

data class MemberState(
    val member: StaffMemberDto? = null,
    val problem: Throwable? = null,
    val permissions: List<String> = emptyList(),
    val busy: Boolean = false,
    val failed: Map<MemberPart, Words> = emptyMap(),
    val notes: Map<MemberPart, Words> = emptyMap(),
    val password: String? = null,
    val history: List<AuditEntryDto>? = null,
    val historyProblem: Throwable? = null,
    val deleted: Boolean = false,
    val renamed: Int = 0,
)

fun partsFor(permissions: List<String>): List<MemberPart> = listOfNotNull(
    MemberPart.Standing.takeIf { BAN_USER in permissions },
    MemberPart.Role.takeIf { MANAGE_ROLES in permissions },
    MemberPart.Email.takeIf { MANAGE_USER_EMAIL in permissions || SET_EMAIL_VERIFIED in permissions },
    MemberPart.DisplayName.takeIf { MANAGE_USER_ACCOUNT in permissions },
    MemberPart.Password.takeIf { RESET_PASSWORD in permissions },
    MemberPart.History.takeIf { VIEW_AUDIT_LOG in permissions },
    MemberPart.Delete.takeIf { DELETE_ANY_USER in permissions },
)

fun bannedWords(member: StaffMemberDto, day: (String) -> String): Words {
    val banned = Joined(
        listOfNotNull(
            words(R.string.staff_banned),
            words(R.string.staff_on_day, day(member.bannedAt)).takeIf { member.bannedAt.isNotEmpty() },
            member.bannedBy?.let { words(R.string.staff_by, nameOf(it)) },
        ),
    )

    return if (member.banReason.isEmpty()) words(R.string.staff_standing_sentence, banned) else words(R.string.staff_standing_with_reason, banned, member.banReason)
}

fun lockedWords(member: StaffMemberDto, day: (String) -> String): Words {
    val locked = Joined(listOfNotNull(words(R.string.staff_locked), words(R.string.staff_on_day, day(member.lockedAt)).takeIf { member.lockedAt.isNotEmpty() }))

    return if (member.lockReason.isEmpty()) words(R.string.staff_standing_sentence, locked) else words(R.string.staff_standing_with_reason, locked, member.lockReason)
}

@HiltViewModel
class MemberViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val staff: StaffRepository,
    account: AccountRepository,
) : ViewModel() {
    private val id = saved.toRoute<StaffRoute>().id
    private val _state = MutableStateFlow(MemberState())

    val state: StateFlow<MemberState> = _state

    init {
        viewModelScope.launch {
            account.reader.map { (it as? Account.Member)?.user?.private?.permissions.orEmpty() }.distinctUntilChanged().collect { permissions ->
                _state.update { it.copy(permissions = permissions) }
                loadHistory()
            }
        }
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }
        viewModelScope.launch {
            reload()
        }
    }

    private suspend fun reload() {
        staff.member(id)
            .onSuccess { member -> _state.update { it.copy(member = member, problem = null) } }
            .onFailure { problem -> _state.update { it.copy(problem = problem) } }
    }

    fun loadHistory() {
        if (VIEW_AUDIT_LOG !in _state.value.permissions) {
            return
        }

        _state.update { it.copy(historyProblem = null) }
        viewModelScope.launch {
            staff.history(id, HISTORY_ROWS, 0)
                .onSuccess { page -> _state.update { it.copy(history = page.items) } }
                .onFailure { problem -> _state.update { it.copy(historyProblem = problem) } }
        }
    }

    private fun act(
        part: MemberPart,
        fallback: Words,
        note: Words? = null,
        done: (MemberState) -> MemberState = { it },
        call: suspend () -> Result<Unit>,
    ) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, failed = it.failed - part, notes = it.notes - part) }
        viewModelScope.launch {
            val answer = call()

            _state.update {
                val now = if (answer.isSuccess) done(it) else it

                now.copy(
                    failed = answer.exceptionOrNull()?.let { problem -> it.failed + (part to formProblem(problem, fallback)) } ?: it.failed,
                    notes = if (answer.isSuccess && note != null) it.notes + (part to note) else it.notes,
                )
            }

            if (answer.isSuccess && !_state.value.deleted) {
                reload()
                loadHistory()
            }

            _state.update { it.copy(busy = false) }
        }
    }

    fun ban(reason: String) {
        act(MemberPart.Standing, words(R.string.staff_ban_not_changed)) { staff.ban(id, reason.trim()) }
    }

    fun unban() {
        act(MemberPart.Standing, words(R.string.staff_ban_not_changed)) { staff.unban(id) }
    }

    fun lock(reason: String) {
        act(MemberPart.Standing, words(R.string.staff_lock_not_changed)) { staff.lock(id, reason.trim()) }
    }

    fun unlock() {
        act(MemberPart.Standing, words(R.string.staff_lock_not_changed)) { staff.unlock(id) }
    }

    fun logOutEverywhere() {
        act(MemberPart.Standing, words(R.string.staff_not_logged_out), words(R.string.staff_sessions_ended)) { staff.logOutEverywhere(id) }
    }

    fun setRole(role: String) {
        val current = _state.value.member?.role.orEmpty()

        act(MemberPart.Role, words(R.string.staff_role_not_changed)) { staff.setRole(id, role, current) }
    }

    fun changeEmail(email: String) {
        act(MemberPart.Email, words(R.string.staff_email_not_changed)) { staff.changeEmail(id, email.trim()) }
    }

    fun setVerified(verified: Boolean) {
        act(MemberPart.Email, words(R.string.staff_verification_not_changed)) { staff.setVerified(id, verified) }
    }

    fun changeDisplayName(name: String) {
        act(MemberPart.DisplayName, words(R.string.staff_display_name_not_changed), done = { it.copy(renamed = it.renamed + 1) }) {
            staff.changeDisplayName(id, name)
        }
    }

    fun lockDisplayName(locked: Boolean) {
        act(MemberPart.DisplayName, words(R.string.staff_display_name_lock_not_changed)) { staff.lockDisplayName(id, locked) }
    }

    fun resetPassword() {
        act(MemberPart.Password, words(R.string.staff_password_not_reset)) {
            staff.resetPassword(id).map { password -> _state.update { it.copy(password = password) } }
        }
    }

    fun delete() {
        val member = _state.value.member ?: return

        act(MemberPart.Delete, words(R.string.staff_account_not_deleted)) {
            staff.delete(member).onSuccess { _state.update { it.copy(deleted = true) } }
        }
    }
}
