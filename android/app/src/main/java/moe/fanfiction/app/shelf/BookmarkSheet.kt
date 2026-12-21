package moe.fanfiction.app.shelf

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.editor.rememberEditor
import moe.fanfiction.app.net.dto.BookmarkDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.textOf

enum class SeenBy(@StringRes val label: Int, @StringRes val hint: Int?) {
    OnlyMe(R.string.shelf_seen_only_me, null),
    Everyone(R.string.shelf_seen_everyone, R.string.shelf_seen_everyone_hint),
    Recommended(R.string.shelf_seen_recommended, R.string.shelf_seen_recommended_hint),
}

fun seenBy(bookmark: BookmarkDto): SeenBy = when {
    bookmark.isRec -> SeenBy.Recommended
    bookmark.isPrivate -> SeenBy.OnlyMe
    else -> SeenBy.Everyone
}

fun bookmarkOf(notes: String, seenBy: SeenBy): BookmarkDto =
    BookmarkDto(notes = notes, isPrivate = seenBy == SeenBy.OnlyMe, isRec = seenBy == SeenBy.Recommended)

data class BookmarkTarget(val storyId: String, val title: String, val bookmark: BookmarkDto?)

data class BookmarkingState(val open: BookmarkTarget? = null, val busy: Boolean = false, val problem: Throwable? = null)

class Bookmarking(
    private val scope: CoroutineScope,
    private val stories: StoryRepository,
    private val onChanged: (String, BookmarkDto?) -> Unit = { _, _ -> },
) {
    private val _state = MutableStateFlow(BookmarkingState())

    val state: StateFlow<BookmarkingState> = _state

    fun open(target: BookmarkTarget) {
        _state.value = BookmarkingState(target)
    }

    fun close() {
        if (!_state.value.busy) {
            _state.value = BookmarkingState()
        }
    }

    fun save(bookmark: BookmarkDto) {
        send(bookmark) { stories.saveBookmark(it, bookmark) }
    }

    fun remove() {
        send(null) { stories.removeBookmark(it) }
    }

    private fun send(after: BookmarkDto?, change: suspend (String) -> Result<Unit>) {
        val target = _state.value.open ?: return

        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, problem = null) }
        scope.launch {
            change(target.storyId)
                .onSuccess {
                    _state.value = BookmarkingState()
                    onChanged(target.storyId, after)
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, problem = problem) } }
        }
    }
}

@Composable
fun BookmarkSheet(bookmarking: Bookmarking) {
    val state by bookmarking.state.collectAsStateWithLifecycle()
    (val open, val busy, val problem) = state

    if (open != null) {
        OpenSheet(open, busy, problem, bookmarking)
    }
}

@Composable
private fun OpenSheet(target: BookmarkTarget, busy: Boolean, problem: Throwable?, bookmarking: Bookmarking) {
    (val storyId, val title, val bookmark) = target
    val editor = rememberEditor(bookmark?.notes.orEmpty())
    var chosen by rememberSaveable(storyId) { mutableStateOf(bookmark?.let(::seenBy) ?: SeenBy.OnlyMe) }
    var removing by rememberSaveable { mutableStateOf(false) }

    var leaving by rememberSaveable { mutableStateOf(false) }
    val saved = bookmark?.let(::seenBy) ?: SeenBy.OnlyMe

    SiteSheet(
        title = stringResource(if (bookmark == null) R.string.shelf_bookmark_this else R.string.shelf_your_bookmark),
        onClose = bookmarking::close,
        mayClose = {
            val unsaved = editor.isChanged || chosen != saved

            if (unsaved && !busy) {
                leaving = true
            }
            !unsaved && !busy
        },
        foot = {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                if (bookmark != null) {
                    SiteButton(stringResource(R.string.remove), { removing = true }, primary = false, enabled = !busy)
                }
                SiteButton(
                    text = stringResource(if (busy) R.string.saving else R.string.shelf_save_bookmark),
                    onClick = { bookmarking.save(bookmarkOf(editor.html, chosen)) },
                    modifier = Modifier.weight(1f),
                    enabled = !busy,
                )
            }
        },
    ) {
        (val muted, val danger) = Site.colours

        Text(title, style = SiteText.small, color = muted)
        if (problem != null) {
            Text(stringResource(R.string.shelf_bookmark_not_saved, textOf(problemOf(problem).text)), color = danger)
        }
        TextEditor(stringResource(R.string.shelf_notes), editor, hint = stringResource(R.string.shelf_notes_hint))
        Column(Modifier.selectableGroup()) {
            Text(stringResource(R.string.shelf_who_can_see), style = SiteText.small)
            for (choice in SeenBy.entries) {
                SiteRadio(stringResource(choice.label), choice == chosen, { chosen = choice }, hint = choice.hint?.let { stringResource(it) })
            }
        }
    }

    if (removing) {
        ConfirmDialog(
            text = stringResource(R.string.shelf_remove_bookmark_question),
            yes = stringResource(R.string.shelf_remove_it),
            no = stringResource(R.string.keep_it),
            onYes = {
                removing = false
                bookmarking.remove()
            },
            onNo = { removing = false },
        )
    }
    if (leaving) {
        ConfirmDialog(
            text = stringResource(R.string.shelf_leave_question),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.shelf_keep_editing),
            onYes = bookmarking::close,
            onNo = { leaving = false },
        )
    }
}
