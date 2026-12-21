package moe.fanfiction.app.staff

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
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
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.editor.EditorState
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.net.dto.StaffReportDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.textLength

const val NOTE_LENGTH = 2000

private const val OPEN = "open"
private const val RESOLVED = "resolved"
private val statuses = listOf(OPEN to R.string.staff_reports_waiting, RESOLVED to R.string.staff_reports_dealt_with, "all" to R.string.staff_reports_all)

data class ReportsState(val status: String = OPEN, val busy: Long? = null, val failed: Pair<Long, Words>? = null)

@HiltViewModel
class ReportsViewModel @Inject constructor(private val staff: StaffRepository, private val account: AccountRepository) : ViewModel() {
    private val _state = MutableStateFlow(ReportsState())
    val list = PagedList(viewModelScope, StaffReportDto::id) { limit, offset -> staff.reports(_state.value.status, limit, offset) }
    private val notes = mutableMapOf<Long, EditorState>()

    val state: StateFlow<ReportsState> = _state
    val reports: StateFlow<PagedState<StaffReportDto>> = list.state

    init {
        list.load()
    }

    fun show(status: String) {
        if (status != _state.value.status) {
            _state.update { it.copy(status = status, failed = null) }
            list.clear()
            list.load()
        }
    }

    fun noteFor(id: Long): EditorState = notes.getOrPut(id) { EditorState("") }

    fun resolve(report: StaffReportDto, note: String) {
        if (_state.value.busy != null) {
            return
        }

        _state.update { it.copy(busy = report.id, failed = null) }
        viewModelScope.launch {
            staff.resolve(report.id, note)
                .onSuccess {
                    val by = (account.reader.value as? Account.Member)?.user?.let(::nameOf).orEmpty()

                    notes.remove(report.id)
                    if (_state.value.status == OPEN) {
                        list.change { reports -> reports.filter { it.id != report.id } }
                        list.siteListGrew(-1)
                    } else {
                        list.change { reports ->
                            reports.map { if (it.id == report.id) it.copy(status = RESOLVED, resolvedBy = by, resolutionComment = note) else it }
                        }
                    }
                    _state.update { it.copy(busy = null) }
                }
                .onFailure { problem -> _state.update { it.copy(busy = null, failed = report.id to formProblem(problem, words(R.string.staff_report_not_closed))) } }
        }
    }
}

@Composable
fun ReportsScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: ReportsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val reports by model.reports.collectAsStateWithLifecycle()
    (val status, val busy, val failed) = state
    (val next, val total) = reports
    val empty = stringResource(if (status == OPEN) R.string.staff_nothing_waiting else R.string.staff_no_reports)

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.staff_section_reports), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(stringResource(R.string.staff_reports_about))
                    SiteChoices(statuses.map { [value, label] -> Choice(value, stringResource(label)) }, status, model::show)
                    if (next > 0) {
                        Text(textOf(pluralWords(R.plurals.staff_reports, total)), style = SiteText.hand)
                    }
                }
            }
            pagedItems(
                state = reports,
                key = { it.id },
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
                onLogIn = onLogIn,
            ) { report ->
                val problem = failed?.let { [id, words] -> words.takeIf { id == report.id } }

                ReportSlip(report, model.noteFor(report.id), busy != null, problem, onOpen) { note -> model.resolve(report, note) }
            }
        }
    }
}

@Composable
private fun Person(line: String, user: UserDto, onOpen: (Destination) -> Unit) {
    Column {
        Text(line, style = SiteText.small)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            TextButton(stringResource(R.string.staff_report_their_profile), { onOpen(Destination.Profile(user.username)) })
            TextButton(stringResource(R.string.staff_report_manage), { onOpen(Destination.Staff(StaffSection.Members.address, user.id)) })
        }
    }
}

@Composable
private fun ReportSlip(
    report: StaffReportDto,
    note: EditorState,
    busy: Boolean,
    failed: Words?,
    onOpen: (Destination) -> Unit,
    onResolve: (String) -> Unit,
) {
    (val reporter, val subject, val excerpt, val reason, val status, val resolutionComment, val resolvedAt, val createdAt) = report
    val place = reportedPlace(report)
    val why = remember(reason) { richText(reason, BuildConfig.BASE_URL, findLinks = true) }
    val answer = remember(resolutionComment) { richText(resolutionComment, BuildConfig.BASE_URL, findLinks = true) }
    val length = textLength(note.draft.text)

    Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(
            text = stringResource(if (status == RESOLVED) R.string.staff_report_heading_dealt_with else R.string.staff_report_heading_waiting, textOf(reportLabel(report))),
            style = SiteText.heading,
        )
        if (place != null) {
            TextButton(stringResource(R.string.staff_report_open_it), { onOpen(place) })
        }
        if (excerpt.isNotEmpty()) {
            Text("“$excerpt”", style = SiteText.hand)
        }
        Text(stringResource(R.string.staff_report_why), style = SiteText.small, color = Site.colours.muted)
        for (block in why) {
            BlockView(block, SiteText.body)
        }
        if (subject != null) {
            Person(stringResource(R.string.staff_report_whose, nameOf(subject), subject.username), subject, onOpen)
        }
        Person(stringResource(R.string.staff_report_sent_by, nameOf(reporter), reporter.username, shortDay(createdAt)), reporter, onOpen)
        if (status == RESOLVED) {
            Text(
                text = if (resolvedAt.isEmpty()) {
                    stringResource(R.string.staff_report_dealt_with_by, textOf(dealtWithBy(report)))
                } else {
                    stringResource(R.string.staff_report_dealt_with_by_on, textOf(dealtWithBy(report)), shortDay(resolvedAt))
                },
                style = SiteText.small,
            )
            for (block in answer) {
                BlockView(block, SiteText.body)
            }
        } else {
            TextEditor(stringResource(R.string.staff_report_note), note, below = {
                Text(
                    text = stringResource(R.string.staff_report_note_length, counted(length), counted(NOTE_LENGTH)),
                    color = if (length > NOTE_LENGTH) Site.colours.danger else Site.colours.muted,
                )
            })
            if (failed != null) {
                Text(textOf(failed), color = Site.colours.danger)
            }
            SiteButton(stringResource(R.string.staff_report_mark_dealt_with), { onResolve(note.html) }, enabled = !busy && length <= NOTE_LENGTH)
        }
    }
}
