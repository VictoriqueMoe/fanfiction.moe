package moe.fanfiction.app.story

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.toRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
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
import moe.fanfiction.app.settings.SettingsRepository
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.richText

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
    settings: SettingsRepository,
) : ViewModel() {
    private val route = saved.toRoute<ChapterRoute>()
    private val open = MutableStateFlow<OpenChapter?>(null)
    private val problem = MutableStateFlow<Throwable?>(null)
    private val loaded = combine(stories.open(route.storyId), open, problem, ::Triple)
    private var markedRead = false
    private var loading: Job? = null

    val state: StateFlow<ReaderState> = combine(loaded, account.reader, adult.given, settings.settings) { [story, chapter, failed], reader, answered, chosen ->
        when {
            failed != null -> ReaderState.Failed(failed)
            story == null || chapter == null -> ReaderState.Loading
            asksForAdult(story.rating, reader, answered) -> ReaderState.AskAdult(story.rating)
            else -> ReaderState.Showing(story, chapter, chosen)
        }
    }.stateIn(viewModelScope, SharingStarted.Eagerly, ReaderState.Loading)

    init {
        viewModelScope.launch {
            account.known()
            account.memberId.collect { load() }
        }
    }

    fun load() {
        loading?.cancel()
        problem.value = null
        loading = viewModelScope.launch {
            account.known()

            if (stories.held(route.storyId) == null) {
                stories.story(route.storyId).onFailure {
                    problem.value = it
                    return@launch
                }
            }

            if (open.value == null) {
                val chapter = stories.chapter(route.storyId, route.number).getOrElse {
                    problem.value = it
                    return@launch
                }

                open.value = withContext(Dispatchers.Default) {
                    OpenChapter(
                        chapter = chapter,
                        before = richText(chapter.notesBefore, BuildConfig.BASE_URL, findLinks = true),
                        body = richText(chapter.body, BuildConfig.BASE_URL),
                        after = richText(chapter.notesAfter, BuildConfig.BASE_URL, findLinks = true),
                    )
                }
            }

            if (account.reader.value is Reader.Member) {
                stories.savePlace(route.storyId, route.number)
            }
        }
    }

    fun reachedEnd() {
        val story = stories.held(route.storyId) ?: return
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
