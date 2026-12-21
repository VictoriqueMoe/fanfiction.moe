package moe.fanfiction.app.suggestion

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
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
import moe.fanfiction.app.comment.CommentRepository
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.editor.rememberEditor
import moe.fanfiction.app.net.dto.SuggestionDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.plainText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val ROW_LINES = 4

data class SuggestionsState(
    val filter: SuggestionFilter = SuggestionFilter.Open,
    val member: Boolean = false,
    val sending: Boolean = false,
    val sendProblem: Words? = null,
    val sentRound: Int = 0,
)

@HiltViewModel
class SuggestionsViewModel @Inject constructor(
    private val suggestions: SuggestionRepository,
    account: AccountRepository,
    comments: CommentRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(SuggestionsState())
    val list = PagedList(viewModelScope, SuggestionDto::id) { limit, offset -> suggestions.list(_state.value.filter, limit, offset) }

    val state: StateFlow<SuggestionsState> = _state
    val rows: StateFlow<PagedState<SuggestionDto>> = list.state

    init {
        list.load()
        viewModelScope.launch {
            account.reader.collect { reader -> _state.update { it.copy(member = reader is Account.Member) } }
        }
        viewModelScope.launch {
            suggestions.changed.collect { changed ->
                val before = list.state.value.items.size

                list.change { afterChange(it, changed, _state.value.filter) }
                list.siteListGrew(list.state.value.items.size - before)
            }
        }
        viewModelScope.launch {
            suggestions.sent.collect {
                if (_state.value.filter == SuggestionFilter.Open || _state.value.filter == SuggestionFilter.All) {
                    list.load()
                }
            }
        }
        viewModelScope.launch {
            comments.commented.collect { change -> list.change { rows -> rows.map { withComments(it, change) } } }
        }
    }

    fun choose(filter: SuggestionFilter) {
        if (filter != _state.value.filter) {
            _state.update { it.copy(filter = filter) }
            list.clear()
            list.load()
        }
    }

    fun startWriting() {
        _state.update { it.copy(sendProblem = null) }
    }

    fun send(html: String, words: String) {
        if (_state.value.sending || words.isBlank()) {
            return
        }

        _state.update { it.copy(sending = true, sendProblem = null) }

        viewModelScope.launch {
            val error = suggestions.send(html).exceptionOrNull()

            _state.update {
                it.copy(
                    sending = false,
                    sendProblem = error?.let { failed -> formProblem(failed, words(R.string.suggestion_not_sent)) },
                    sentRound = if (error == null) it.sentRound + 1 else it.sentRound,
                )
            }
        }
    }
}

@Composable
fun SuggestionsScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: SuggestionsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val rows by model.rows.collectAsStateWithLifecycle()
    (val filter, val member) = state
    val filters = SuggestionFilter.entries.map { Choice(it, stringResource(it.label)) }
    val empty = stringResource(filter.empty)

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.suggestion_suggestions), Site.colours.butter, onBack)
        LazyColumn(
            contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 24.dp),
            modifier = Modifier.fillMaxSize().imePadding().navigationBarsPadding(),
        ) {
            item(key = "about") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
                    Text(stringResource(R.string.suggestion_about))
                    if (member) {
                        Write(state, model)
                    } else {
                        Text(stringResource(R.string.suggestion_log_in_to_suggest))
                        SiteButton(stringResource(R.string.log_in), onLogIn, primary = false)
                    }
                    Text(stringResource(R.string.suggestion_which), style = SiteText.heading, modifier = Modifier.semantics { heading() })
                    SiteChoices(filters, filter, model::choose)
                }
            }
            pagedItems(
                state = rows,
                key = { it.id },
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
                onLogIn = onLogIn,
            ) { suggestion ->
                SuggestionRow(suggestion) { onOpen(Destination.Suggestion(suggestion.id)) }
            }
        }
    }
}

@Composable
private fun Write(state: SuggestionsState, model: SuggestionsViewModel) {
    (val sending, val sendProblem, val sentRound) = state
    var writing by rememberSaveable { mutableStateOf(false) }
    var leaving by rememberSaveable { mutableStateOf(false) }
    var seenRound by rememberSaveable { mutableIntStateOf(sentRound) }

    LaunchedEffect(sentRound) {
        if (sentRound != seenRound) {
            seenRound = sentRound
            writing = false
        }
    }

    SiteButton(stringResource(R.string.suggestion_make), {
        model.startWriting()
        writing = true
    })

    if (writing) {
        val editor = rememberEditor("")

        SiteSheet(
            title = stringResource(R.string.suggestion_your_suggestion),
            onClose = { writing = false },
            mayClose = {
                if (editor.isChanged && !sending) {
                    leaving = true
                }
                !editor.isChanged && !sending
            },
            foot = {
                SiteButton(
                    text = stringResource(if (sending) R.string.sending else R.string.suggestion_send),
                    onClick = { model.send(editor.html, editor.draft.text) },
                    enabled = !sending && editor.draft.text.isNotBlank(),
                )
            },
        ) {
            if (sendProblem != null) {
                Text(textOf(sendProblem), color = Site.colours.danger)
            }
            TextEditor(stringResource(R.string.suggestion_your_suggestion), editor)
        }
    }

    if (leaving) {
        ConfirmDialog(
            text = stringResource(R.string.suggestion_leave_send_question),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.suggestion_keep_writing),
            onYes = {
                leaving = false
                writing = false
            },
            onNo = { leaving = false },
        )
    }
}

@Composable
private fun SuggestionRow(suggestion: SuggestionDto, onClick: () -> Unit) {
    (val body, val status, val commentCount) = suggestion
    (val muted, val rule) = Site.colours
    val words = remember(body) { plainText(body, BuildConfig.BASE_URL) }

    Column(
        verticalArrangement = Arrangement.spacedBy(4.dp),
        modifier = Modifier.fillMaxWidth().dashedLine(rule).clickable(onClick = onClick).padding(vertical = 12.dp),
    ) {
        Stamp(status)
        Text(words, maxLines = ROW_LINES, overflow = TextOverflow.Ellipsis)
        Text("${textOf(sentLine(suggestion))}, ${textOf(commentsWord(commentCount)).replaceFirstChar { it.lowercase() }}", style = SiteText.hand, color = muted)
    }
}
