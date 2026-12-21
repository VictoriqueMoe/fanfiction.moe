package moe.fanfiction.app.write

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.res.stringResource
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.NoticeDialog
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

const val REMOVE_ANY_STORY = "delete_any_fanfic"

data class RemovalState(val asking: Boolean = false, val busy: Boolean = false, val problem: Words? = null, val gone: Boolean = false)

fun removalWords(title: String, mine: Boolean): Words =
    words(if (mine) R.string.write_delete_story_question else R.string.write_remove_story_question, title)

fun removalButton(mine: Boolean): Words = words(if (mine) R.string.write_delete_story else R.string.write_remove_story)

fun afterRemoval(story: StoryDetailDto, mine: Boolean): String? = story.author?.username?.takeIf { mine }

class StoryRemoval(private val scope: CoroutineScope, private val write: WriteRepository) {
    private val _state = MutableStateFlow(RemovalState())

    val state: StateFlow<RemovalState> = _state

    fun ask(asking: Boolean) {
        _state.update { it.copy(asking = asking, problem = null) }
    }

    fun remove(storyId: String) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(asking = false, busy = true, problem = null) }

        scope.launch {
            val problem = write.delete(storyId).exceptionOrNull()

            _state.update {
                it.copy(busy = false, gone = problem == null, problem = problem?.let { failed -> formProblem(failed, words(R.string.write_story_not_removed)) })
            }
        }
    }
}

@Composable
fun StoryRemovalDialog(removal: StoryRemoval, story: StoryDetailDto, mine: Boolean, onRemoved: (String?) -> Unit) {
    val state by removal.state.collectAsStateWithLifecycle()
    (val asking, val problem, val gone) = state

    LaunchedEffect(gone) {
        if (gone) {
            onRemoved(afterRemoval(story, mine))
        }
    }

    if (asking) {
        ConfirmDialog(textOf(removalWords(story.title, mine)), textOf(removalButton(mine)), stringResource(R.string.keep_it), { removal.remove(story.id) }) { removal.ask(false) }
    }
    if (problem != null) {
        NoticeDialog(textOf(problem)) { removal.ask(false) }
    }
}
