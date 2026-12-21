package moe.fanfiction.app.staff

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.account.copySecret
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.net.dto.InviteDto
import moe.fanfiction.app.net.dto.PermissionsDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val INVITE_ONLY = "invite"

data class InvitesState(
    val needed: Boolean = true,
    val busy: Boolean = false,
    val code: String? = null,
    val problem: Words? = null,
    val failed: Pair<String, Words>? = null,
)

fun inviteWords(invite: InviteDto): Words = if (invite.usedAt.isEmpty()) {
    words(R.string.staff_invite_unused, shortDay(invite.createdAt))
} else {
    words(R.string.staff_invite_used, shortDay(invite.usedAt))
}

@HiltViewModel
class InvitesViewModel @Inject constructor(private val staff: StaffRepository, site: SiteRepository) : ViewModel() {
    private val _state = MutableStateFlow(InvitesState())
    val list = PagedList(viewModelScope, InviteDto::code) { limit, offset -> staff.invites(limit, offset) }

    val state: StateFlow<InvitesState> = _state
    val invites: StateFlow<PagedState<InviteDto>> = list.state

    init {
        list.load()
        viewModelScope.launch {
            val type = (site.info.value ?: site.refresh().getOrNull())?.registrationType

            _state.update { it.copy(needed = type == null || type == INVITE_ONLY) }
        }
    }

    fun create() {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, problem = null, failed = null) }
        viewModelScope.launch {
            staff.createInvite()
                .onSuccess { code ->
                    _state.update { it.copy(busy = false, code = code) }
                    list.load()
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, problem = formProblem(problem, words(R.string.staff_invite_not_created))) } }
        }
    }

    fun delete(code: String) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, problem = null, failed = null) }
        viewModelScope.launch {
            staff.deleteInvite(code)
                .onSuccess {
                    list.change { invites -> invites.filter { it.code != code } }
                    list.siteListGrew(-1)
                    _state.update { it.copy(busy = false, code = it.code.takeIf { held -> held != code }) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, failed = code to formProblem(problem, words(R.string.staff_invite_not_deleted))) } }
        }
    }
}

@Composable
fun InvitesScreen(onBack: () -> Unit, onLogIn: () -> Unit, model: InvitesViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val invites by model.invites.collectAsStateWithLifecycle()
    (val needed, val busy, val code, val problem, val failed) = state
    val context = LocalContext.current
    val copyLabel = stringResource(R.string.staff_invite_code)
    val empty = stringResource(R.string.staff_no_invites)
    var copied by rememberSaveable(code) { mutableStateOf(false) }
    var deleting by rememberSaveable { mutableStateOf<String?>(null) }

    deleting?.let { doomed ->
        ConfirmDialog(stringResource(R.string.staff_delete_invite_question, doomed), stringResource(R.string.delete), stringResource(R.string.keep_it), {
            deleting = null
            model.delete(doomed)
        }, { deleting = null })
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.staff_invites), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    if (!needed) {
                        Text(stringResource(R.string.staff_invites_not_needed))
                    }
                    SiteButton(stringResource(R.string.staff_create_invite), model::create, enabled = !busy)
                    if (code != null) {
                        Text(stringResource(R.string.staff_new_invite_code), style = SiteText.heading)
                        Text(code)
                        SiteButton(stringResource(if (copied) R.string.staff_copied else R.string.staff_copy_code), {
                            copySecret(context, copyLabel, code)
                            copied = true
                        }, primary = false, small = true)
                    }
                    if (problem != null) {
                        Text(textOf(problem), color = Site.colours.danger)
                    }
                }
            }
            pagedItems(state = invites, key = { it.code }, empty = empty, onMore = model.list::loadMore, onRetry = model.list::retry, onLogIn = onLogIn) { invite ->
                Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text(invite.code)
                    Text(textOf(inviteWords(invite)), style = SiteText.small, color = Site.colours.muted)
                    failed?.let { [failedCode, words] ->
                        if (failedCode == invite.code) {
                            Text(textOf(words), color = Site.colours.danger)
                        }
                    }
                    if (invite.usedAt.isEmpty()) {
                        SiteButton(stringResource(R.string.delete), { deleting = invite.code }, primary = false, small = true, enabled = !busy)
                    }
                }
            }
        }
    }
}

data class RolesState(
    val loaded: PermissionsDto? = null,
    val problem: Throwable? = null,
    val ticked: Map<String, Set<String>> = emptyMap(),
    val busy: Boolean = false,
    val failed: Pair<String, Words>? = null,
    val saved: String? = null,
)

@HiltViewModel
class RolesViewModel @Inject constructor(private val staff: StaffRepository) : ViewModel() {
    private val _state = MutableStateFlow(RolesState())

    val state: StateFlow<RolesState> = _state

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }
        viewModelScope.launch {
            staff.permissions()
                .onSuccess { loaded -> _state.update { it.copy(loaded = loaded, ticked = loaded.roles.associate { role -> role.role to role.permissions.toSet() }) } }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }

    fun tick(role: String, permission: String, on: Boolean) {
        _state.update {
            val now = it.ticked[role].orEmpty()

            it.copy(ticked = it.ticked + (role to if (on) now + permission else now - permission), saved = null)
        }
    }

    fun save(role: String) {
        val ticked = _state.value.ticked[role].orEmpty()

        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, failed = null, saved = null) }
        viewModelScope.launch {
            staff.savePermissions(role, ticked)
                .onSuccess {
                    _state.update {
                        it.copy(
                            busy = false,
                            saved = role,
                            loaded = it.loaded?.let { loaded ->
                                loaded.copy(roles = loaded.roles.map { held -> if (held.role == role) held.copy(permissions = ticked.toList()) else held })
                            },
                        )
                    }
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, failed = role to formProblem(problem, words(R.string.staff_permissions_not_saved))) } }
        }
    }
}

@Composable
fun RolesScreen(onBack: () -> Unit, onLogIn: () -> Unit, model: RolesViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val loaded, val problem, val ticked, val busy, val failed, val saved) = state

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        PageHead(stringResource(R.string.staff_section_roles), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        Column(Modifier.padding(horizontal = 16.dp, vertical = 14.dp).navigationBarsPadding(), verticalArrangement = Arrangement.spacedBy(20.dp)) {
            Text(stringResource(R.string.staff_roles_about))
            when {
                problem != null && loaded == null -> ProblemView(problem, model::load, onLogIn)
                loaded == null -> Text(stringResource(R.string.staff_loading_roles), color = Site.colours.muted)
                else -> for ((val role, val label, val permissions) in loaded.roles) {
                    val chosen = ticked[role].orEmpty()

                    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                        SectionTitle(label)
                        for (offered in loaded.permissions) {
                            SiteCheckbox(offered.label, offered.permission in chosen, { on -> model.tick(role, offered.permission, on) })
                        }
                        failed?.let { [failedRole, words] ->
                            if (failedRole == role) {
                                Text(textOf(words), color = Site.colours.danger)
                            }
                        }
                        if (saved == role) {
                            Text(stringResource(R.string.saved))
                        }
                        SiteButton(stringResource(R.string.staff_save_role_permissions, label.lowercase()), { model.save(role) }, enabled = !busy && chosen != permissions.toSet())
                    }
                }
            }
        }
    }
}
