package moe.fanfiction.app.staff

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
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
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.StaffMemberDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

fun standing(member: StaffMemberDto): Words = Joined(
    listOfNotNull(
        roleLabel(member.role).takeIf { member.role.isNotEmpty() },
        words(R.string.staff_banned).takeIf { member.banned },
        words(R.string.staff_locked).takeIf { member.locked },
        words(R.string.staff_joined, shortDay(member.createdAt)),
    ),
    ", ",
)

@Composable
fun BackOfficeScreen(permissions: List<String>, onOpen: (Destination) -> Unit, onBack: () -> Unit) {
    val sections = sectionsFor(permissions)

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        PageHead(stringResource(R.string.staff_back_office), Site.colours.ice, onBack, crumb = stringResource(R.string.menu))
        Column(Modifier.padding(horizontal = 16.dp, vertical = 14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(stringResource(R.string.staff_back_office_about))
            if (sections.isEmpty()) {
                Text(stringResource(R.string.staff_no_sections))
            }
            Column {
                for (section in sections) {
                    MenuRow(stringResource(section.label)) { onOpen(Destination.Staff(section.address)) }
                }
            }
        }
    }
}

@HiltViewModel
class MembersViewModel @Inject constructor(private val staff: StaffRepository) : ViewModel() {
    private val _search = MutableStateFlow("")
    private val _deleted = MutableStateFlow<Words?>(null)
    val list = PagedList(viewModelScope, StaffMemberDto::id) { limit, offset -> staff.members(_search.value, limit, offset) }

    val search: StateFlow<String> = _search
    val deleted: StateFlow<Words?> = _deleted
    val members: StateFlow<PagedState<StaffMemberDto>> = list.state

    init {
        list.load()
        viewModelScope.launch {
            staff.deleted.collect { gone ->
                _deleted.value = words(R.string.staff_account_was_deleted, gone.username)
                if (list.state.value.items.any { it.id == gone.id }) {
                    list.change { members -> members.filter { it.id != gone.id } }
                    list.siteListGrew(-1)
                }
            }
        }
    }

    fun look(text: String) {
        if (text != _search.value) {
            _search.update { text }
            list.clear()
            list.load()
        }
    }
}

@Composable
fun MembersScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: MembersViewModel = hiltViewModel()) {
    val members by model.members.collectAsStateWithLifecycle()
    val searched by model.search.collectAsStateWithLifecycle()
    val deleted by model.deleted.collectAsStateWithLifecycle()
    val search = rememberTextFieldState(searched)
    (val next, val total, val totalCapped) = members
    val empty = if (searched.isEmpty()) stringResource(R.string.staff_no_members) else stringResource(R.string.staff_nothing_matches, searched)

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.staff_section_members), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    deleted?.let { Text(textOf(it)) }
                    SearchBox(stringResource(R.string.staff_find_member), search, model::look)
                    if (next > 0) {
                        Text(textOf(pluralWords(R.plurals.staff_members, total, totalCapped)), style = SiteText.hand)
                    }
                }
            }
            pagedItems(
                state = members,
                key = { it.id },
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
                onLogIn = onLogIn,
            ) { member ->
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .dashedLine(Site.colours.rule)
                        .clickable { onOpen(Destination.Staff(StaffSection.Members.address, member.id)) }
                        .padding(vertical = 10.dp),
                ) {
                    Text(member.displayName.ifEmpty { member.username })
                    Text("@${member.username}", style = SiteText.small, color = Site.colours.muted)
                    Text(textOf(standing(member)), style = SiteText.hand, color = if (member.banned) Site.colours.danger else Site.colours.muted)
                }
            }
        }
    }
}
