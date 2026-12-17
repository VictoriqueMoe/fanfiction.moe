package moe.fanfiction.app.story

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.ChapterRoute
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.StoryDetailDto

data class OpenChapter(val chapter: ChapterDto, val before: List<Block>, val body: List<Block>, val after: List<Block>)

sealed interface ReaderState {
    data object Loading : ReaderState

    data class Failed(val problem: Throwable) : ReaderState

    data class AskAdult(val rating: String) : ReaderState

    data class Showing(val story: StoryDetailDto, val open: OpenChapter, val settings: SettingsDto) : ReaderState
}

@HiltViewModel
class ReaderViewModel @Inject constructor(
    saved: SavedStateHandle,
    private val stories: StoryRepository,
    private val account: AccountRepository,
    private val adult: AdultAnswer,
) : ViewModel() {
    private val route = saved.toRoute<ChapterRoute>()
    private val open = MutableStateFlow<OpenChapter?>(null)
    private val problem = MutableStateFlow<Throwable?>(null)
    private var markedRead = false

    val storyId: String = route.storyId

    val state: StateFlow<ReaderState> = combine(stories.open, open, problem, account.reader, adult.given) { known, chapter, failed, reader, answered ->
        val story = known?.takeIf { it.id == route.storyId }

        when {
            failed != null -> ReaderState.Failed(failed)
            story == null || chapter == null -> ReaderState.Loading
            asksForAdult(story.rating, reader, answered) -> ReaderState.AskAdult(story.rating)
            else -> ReaderState.Showing(story, chapter, (reader as? Reader.Member)?.user?.private?.settings ?: SettingsDto())
        }
    }.stateIn(viewModelScope, SharingStarted.Eagerly, ReaderState.Loading)

    init {
        load()
    }

    fun load() {
        problem.value = null
        viewModelScope.launch {
            account.known()

            if (stories.open.value?.id != route.storyId) {
                stories.story(route.storyId).onFailure {
                    problem.value = it
                    return@launch
                }
            }

            val chapter = stories.chapter(route.storyId, route.number).getOrElse {
                problem.value = it
                return@launch
            }

            open.value = withContext(Dispatchers.Default) {
                OpenChapter(
                    chapter = chapter,
                    before = chapterBlocks(chapter.notesBefore, BuildConfig.BASE_URL),
                    body = chapterBlocks(chapter.body, BuildConfig.BASE_URL),
                    after = chapterBlocks(chapter.notesAfter, BuildConfig.BASE_URL),
                )
            }

            if (account.reader.value is Reader.Member) {
                stories.savePlace(route.storyId, route.number)
            }
        }
    }

    fun reachedEnd() {
        val story = stories.open.value ?: return
        val showing = open.value ?: return
        val unread = showing.chapter.chapterNumber > story.readThrough

        if (markedRead || !unread || account.reader.value !is Reader.Member) {
            return
        }

        markedRead = true
        viewModelScope.launch {
            stories.markRead(route.storyId, showing.chapter.chapterNumber).onFailure { markedRead = false }
        }
    }

    fun answerAdult() {
        adult.give()
    }
}
