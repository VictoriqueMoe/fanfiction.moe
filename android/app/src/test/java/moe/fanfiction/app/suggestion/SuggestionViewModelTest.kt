package moe.fanfiction.app.suggestion

import androidx.compose.ui.text.LinkAnnotation
import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.SuggestionRoute
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.comment.CommentRepository
import moe.fanfiction.app.comment.Commented
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.SuggestionDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Block
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"
private const val WAIT = 5_000L
private const val STORY = "https://fanfiction.moe/stories/1"
private const val BROKEN = "https://broken.example/a"

class SuggestionViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val suggestions = mockk<SuggestionRepository>()
    private val account = mockk<AccountRepository>()
    private val comments = mockk<CommentRepository>()
    private val preview = LinkPreviewDto(url = STORY, type = "link", title = "The Lamplighter")
    private val suggestion = SuggestionDto(
        id = "1",
        author = UserDto(id = "9", username = "wren"),
        body = "<p>I was reading $STORY on the app, and $BROKEN too</p>",
        status = "open",
        createdAt = "2026-12-01T10:00:00Z",
    )

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { account.reader } returns MutableStateFlow<Account>(Account.Guest)
        every { comments.commented } returns MutableSharedFlow<Commented>()
        coEvery { suggestions.one("1") } returns Result.success(suggestion)
        coEvery { comments.linkPreview(STORY) } returns Result.success(preview)
        coEvery { comments.linkPreview(BROKEN) } returns Result.failure(ApiError.NotFound())
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    private fun model(): SuggestionViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<SuggestionRoute>() } returns SuggestionRoute("1")

        return SuggestionViewModel(saved, suggestions, account, comments)
    }

    private fun shown(model: SuggestionViewModel, ready: (SuggestionState) -> Boolean) = runBlocking { withTimeout(WAIT) { model.state.first(ready) } }

    @Test
    fun `an address written in a suggestion is a link`() {
        val state = shown(model()) { it.suggestion != null }
        val text = (state.body.single() as Block.Paragraph).text

        assertEquals(listOf(STORY, BROKEN), text.getLinkAnnotations(0, text.length).map { (it.item as LinkAnnotation.Url).url })
        assertEquals(listOf(STORY, BROKEN), state.links)
    }

    @Test
    fun `a link's preview is kept, and one that cannot be had is left out`() {
        val model = model()
        shown(model) { it.suggestion != null }

        model.preview(BROKEN)
        model.preview(STORY)
        model.preview(STORY)

        assertEquals(mapOf(STORY to preview), shown(model) { it.previews.isNotEmpty() }.previews)
        coVerify(exactly = 1) { comments.linkPreview(STORY) }
    }
}
