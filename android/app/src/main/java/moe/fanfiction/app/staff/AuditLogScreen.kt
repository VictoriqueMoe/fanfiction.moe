package moe.fanfiction.app.staff

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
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
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.AuditEntryDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

private val actions = listOf("" to R.string.staff_audit_every_action) + auditLabels.toList()

@HiltViewModel
class AuditLogViewModel @Inject constructor(private val staff: StaffRepository) : ViewModel() {
    private val _action = MutableStateFlow("")
    val list = PagedList(viewModelScope, AuditEntryDto::id) { limit, offset -> staff.auditLog(_action.value, limit, offset) }

    val action: StateFlow<String> = _action
    val entries: StateFlow<PagedState<AuditEntryDto>> = list.state

    init {
        list.load()
    }

    fun show(action: String) {
        if (action != _action.value) {
            _action.value = action
            list.clear()
            list.load()
        }
    }
}

@Composable
fun AuditLogScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: AuditLogViewModel = hiltViewModel()) {
    val action by model.action.collectAsStateWithLifecycle()
    val entries by model.entries.collectAsStateWithLifecycle()
    (val next, val total) = entries
    val empty = stringResource(R.string.staff_nothing_recorded)

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.staff_section_audit_log), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    SitePickOne(stringResource(R.string.staff_audit_show), actions.map { [value, label] -> Choice(value, stringResource(label)) }, action, model::show)
                    if (next > 0) {
                        Text(textOf(pluralWords(R.plurals.staff_entries, total)), style = SiteText.hand)
                    }
                }
            }
            pagedItems(
                state = entries,
                key = { it.id },
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
                onLogIn = onLogIn,
            ) { entry ->
                AuditRow(entry) {
                    if (entry.subjectId.isNotEmpty()) {
                        TextButton(
                            text = stringResource(R.string.staff_audit_for_manage, entry.subjectName.ifEmpty { entry.subjectUsername }),
                            onClick = { onOpen(Destination.Staff(StaffSection.Members.address, entry.subjectId)) },
                        )
                    }
                }
            }
        }
    }
}
