package moe.fanfiction.app.suggestion

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.SuggestionRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentRepository
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.comment.LinkPreview
import moe.fanfiction.app.comment.previewLinks
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.editor.rememberEditor
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.SuggestionDto
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private val sides = Modifier.padding(horizontal = 16.dp)

data class SuggestionState(
    val suggestion: SuggestionDto? = null,
    val body: List<Block> = emptyList(),
    val links: List<String> = emptyList(),
    val previews: Map<String, LinkPreviewDto> = emptyMap(),
    val problem: Throwable? = null,
    val mine: Boolean = false,
    val canMark: Boolean = false,
    val editing: Boolean = false,
    val busy: Boolean = false,
    val editProblem: Words? = null,
    val markProblem: Words? = null,
)

@HiltViewModel
class SuggestionViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val suggestions: SuggestionRepository,
    private val account: AccountRepository,
    private val comments: CommentRepository,
) : ViewModel() {
    private val id = saved.toRoute<SuggestionRoute>().id
    private val asked = mutableSetOf<String>()
    private val _state = MutableStateFlow(SuggestionState())

    val state: StateFlow<SuggestionState> = _state

    init {
        load()
        viewModelScope.launch {
            account.reader.collect { _state.update { shown -> withRights(shown) } }
        }
        viewModelScope.launch {
            comments.commented.collect { change -> _state.update { it.copy(suggestion = it.suggestion?.let { shown -> withComments(shown, change) }) } }
        }
    }

    fun load() {
        _state.update { it.copy(problem = null) }

        viewModelScope.launch {
            suggestions.one(id)
                .onSuccess { show(it) }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }

    fun edit(open: Boolean) {
        if (!_state.value.busy) {
            _state.update { it.copy(editing = open, editProblem = null) }
        }
    }

    fun save(html: String, words: String) {
        if (_state.value.busy || words.isBlank()) {
            return
        }

        _state.update { it.copy(busy = true, editProblem = null) }

        viewModelScope.launch {
            suggestions.edit(id, html)
                .onSuccess {
                    show(it)
                    _state.update { shown -> shown.copy(busy = false, editing = false) }
                }
                .onFailure { failed -> _state.update { it.copy(busy = false, editProblem = formProblem(failed, words(R.string.suggestion_not_saved))) } }
        }
    }

    fun mark(mark: SuggestionMark) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, markProblem = null) }

        viewModelScope.launch {
            suggestions.mark(id, mark)
                .onSuccess {
                    show(it)
                    _state.update { shown -> shown.copy(busy = false) }
                }
                .onFailure { failed -> _state.update { it.copy(busy = false, markProblem = formProblem(failed, words(R.string.suggestion_not_changed))) } }
        }
    }

    fun preview(url: String) {
        if (!asked.add(url)) {
            return
        }

        viewModelScope.launch {
            comments.linkPreview(url).onSuccess { preview -> _state.update { it.copy(previews = it.previews + (url to preview)) } }
        }
    }

    private suspend fun show(suggestion: SuggestionDto) {
        val body = withContext(Dispatchers.Default) { richText(suggestion.body, BuildConfig.BASE_URL, findLinks = true) }
        val links = withContext(Dispatchers.Default) { previewLinks(suggestion.body) }

        _state.update { withRights(it.copy(suggestion = suggestion, body = body, links = links)) }
    }

    private fun withRights(shown: SuggestionState): SuggestionState {
        val member = (account.reader.value as? Account.Member)?.user

        return shown.copy(
            mine = member != null && member.id == shown.suggestion?.author?.id,
            canMark = MARK_SUGGESTIONS in member?.private?.permissions.orEmpty(),
        )
    }
}

@Composable
fun SuggestionScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: SuggestionViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val suggestion, val body, val links, val previews, val problem, val editing) = state

    for (url in links) {
        LaunchedEffect(url) { model.preview(url) }
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.suggestion_suggestion), Site.colours.butter, onBack, crumb = stringResource(R.string.suggestion_suggestions))
        LazyColumn(
            contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp),
            modifier = Modifier.fillMaxSize().navigationBarsPadding(),
        ) {
            when {
                suggestion == null && problem != null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                suggestion == null -> item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
                else -> {
                    item(key = "sent") {
                        Column(sides, verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            Stamp(suggestion.status)
                            Text(textOf(sentLine(suggestion)), style = SiteText.hand, color = Site.colours.muted)
                        }
                    }
                    items(body) { block -> BlockView(block, SiteText.body, sides) }
                    items(links.filter { it in previews }) { url ->
                        Column(sides) {
                            previews[url]?.let { LinkPreview(url, it) }
                        }
                    }
                    item(key = "actions") { Actions(suggestion, state, model, onOpen) }
                    item(key = "comments") {
                        val title = stringResource(R.string.suggestion_suggestion)

                        CommentsLink(
                            heading = stringResource(R.string.suggestion_comments),
                            count = suggestion.commentCount,
                            onClick = { onOpen(Destination.Comments(CommentKind.Suggestion, suggestion.id, title = title)) },
                            modifier = sides,
                        )
                    }
                }
            }
        }
    }

    if (editing && suggestion != null) {
        EditSheet(suggestion, state, model)
    }
}

@Composable
private fun Actions(suggestion: SuggestionDto, state: SuggestionState, model: SuggestionViewModel, onOpen: (Destination) -> Unit) {
    (val mine, val canMark, val busy, val markProblem) = state
    var asking by rememberSaveable { mutableStateOf<SuggestionMark?>(null) }

    Column(sides, verticalArrangement = Arrangement.spacedBy(10.dp)) {
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(stringResource(R.string.suggestion_see_who_sent), { onOpen(Destination.Profile(suggestion.author.username)) }, primary = false, small = true)
            if (mine) {
                SiteButton(stringResource(R.string.edit), { model.edit(true) }, primary = false, small = true, enabled = !busy)
            }
            if (canMark) {
                for (mark in marksFor(suggestion.status)) {
                    SiteButton(stringResource(mark.button), { asking = mark }, primary = false, small = true, enabled = !busy)
                }
            }
        }
        if (markProblem != null) {
            Text(textOf(markProblem), color = Site.colours.danger)
        }
    }

    asking?.let { mark ->
        ConfirmDialog(
            text = stringResource(mark.question),
            yes = stringResource(mark.yes),
            no = stringResource(R.string.suggestion_leave_it),
            onYes = {
                asking = null
                model.mark(mark)
            },
            onNo = { asking = null },
        )
    }
}

@Composable
private fun EditSheet(suggestion: SuggestionDto, state: SuggestionState, model: SuggestionViewModel) {
    (val busy, val editProblem) = state
    val editor = rememberEditor(suggestion.body)
    var leaving by rememberSaveable { mutableStateOf(false) }

    SiteSheet(
        title = stringResource(R.string.suggestion_edit_yours),
        onClose = { model.edit(false) },
        mayClose = {
            if (editor.isChanged && !busy) {
                leaving = true
            }
            !editor.isChanged && !busy
        },
        foot = {
            SiteButton(
                text = stringResource(if (busy) R.string.saving else R.string.save),
                onClick = { model.save(editor.html, editor.draft.text) },
                enabled = !busy && editor.draft.text.isNotBlank(),
            )
        },
    ) {
        if (editProblem != null) {
            Text(textOf(editProblem), color = Site.colours.danger)
        }
        TextEditor(stringResource(R.string.suggestion_your_suggestion), editor)
    }

    if (leaving) {
        ConfirmDialog(
            text = stringResource(R.string.suggestion_leave_edit_question),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.suggestion_keep_editing),
            onYes = {
                leaving = false
                model.edit(false)
            },
            onNo = { leaving = false },
        )
    }
}
