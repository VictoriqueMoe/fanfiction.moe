package moe.fanfiction.app.suggestion

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.english
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentRepository
import moe.fanfiction.app.comment.CommentTarget
import moe.fanfiction.app.comment.Commented
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.SuggestionDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class SuggestionsTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val suggestions = mockk<SuggestionRepository>()
    private val account = mockk<AccountRepository>()
    private val comments = mockk<CommentRepository>()
    private val reader = MutableStateFlow<Account>(Account.Guest)
    private val changed = MutableSharedFlow<SuggestionDto>()
    private val sent = MutableSharedFlow<Unit>()
    private val commented = MutableSharedFlow<Commented>()
    private val asked = mutableListOf<SuggestionFilter>()
    private val first = SuggestionDto(id = "1", author = UserDto(id = "9", username = "wren"), body = "<p>Dark mode</p>", status = "open", createdAt = "2026-12-01T10:00:00Z")
    private val second = first.copy(id = "2", body = "<p>Bigger text</p>")

    @Before
    fun setUp() {
        every { account.reader } returns reader
        every { suggestions.changed } returns changed
        every { suggestions.sent } returns sent
        every { comments.commented } returns commented
        coEvery { suggestions.list(any(), any(), any()) } answers {
            asked += firstArg<SuggestionFilter>()
            Result.success(Page(listOf(first, second), 2))
        }
    }

    private fun model() = SuggestionsViewModel(suggestions, account, comments)

    @Test
    fun `a suggestion says who sent it and when, and when it was edited`() {
        assertEquals(words(R.string.suggestion_sent_by, writerName(first.author), shortDay(first.createdAt)), sentLine(first))
        assertEquals(
            words(R.string.suggestion_sent_by_edited, writerName(first.author), shortDay(first.createdAt), shortDay("2026-12-03T10:00:00Z")),
            sentLine(first.copy(editedAt = "2026-12-03T10:00:00Z")),
        )
    }

    @Test
    fun `comments are counted, or invited when there are none`() {
        assertEquals(words(R.string.suggestion_open_to_comment), commentsWord(0))
        assertEquals(pluralWords(R.plurals.comments, 1), commentsWord(1))
        assertEquals(pluralWords(R.plurals.comments, 12), commentsWord(12))
        assertEquals("Open to comment", english(commentsWord(0)))
        assertEquals("1 comment", english(commentsWord(1)))
        assertEquals("12 comments", english(commentsWord(12)))
    }

    @Test
    fun `an open suggestion can be marked done or archived, a done one only archived`() {
        assertEquals(listOf(SuggestionMark.Done, SuggestionMark.Archived), marksFor("open"))
        assertEquals(listOf(SuggestionMark.Archived), marksFor("done"))
        assertEquals(listOf(SuggestionMark.Done), marksFor("archived"))
    }

    @Test
    fun `a changed suggestion leaves a list it no longer belongs in, and is replaced in one it does`() {
        val done = first.copy(status = "done")

        assertEquals(listOf(second), afterChange(listOf(first, second), done, SuggestionFilter.Open))
        assertEquals(listOf(done, second), afterChange(listOf(first, second), done, SuggestionFilter.All))
        assertEquals(listOf(first.copy(body = "<p>New</p>"), second), afterChange(listOf(first, second), first.copy(body = "<p>New</p>"), SuggestionFilter.Open))
    }

    @Test
    fun `the list starts on open suggestions and asks again when the filter changes`() {
        val model = model()

        model.choose(SuggestionFilter.Open)
        model.choose(SuggestionFilter.Done)

        assertEquals(listOf(SuggestionFilter.Open, SuggestionFilter.Done), asked)
        assertEquals(listOf(first, second), model.rows.value.items)
    }

    @Test
    fun `an empty suggestion is not sent, and a refusal is shown`() {
        coEvery { suggestions.send("<p>Hi</p>") } returns Result.failure(ApiError.Other(400, null, "the suggestion is too long"))
        val model = model()

        model.send("<p></p>", "  ")
        coVerify(exactly = 0) { suggestions.send(any()) }

        model.send("<p>Hi</p>", "Hi")

        assertEquals(Said("The suggestion is too long."), model.state.value.sendProblem)
        assertEquals(0, model.state.value.sentRound)
    }

    @Test
    fun `sending a suggestion empties the box, and the open list loads it`() = runTest {
        coEvery { suggestions.send("<p>Hi</p>") } coAnswers {
            sent.emit(Unit)
            Result.success(Unit)
        }
        val model = model()

        model.send("<p>Hi</p>", "Hi")

        assertEquals(1, model.state.value.sentRound)
        assertEquals(listOf(SuggestionFilter.Open, SuggestionFilter.Open), asked)
    }

    @Test
    fun `the list follows changes made on a suggestion's own page and comments left on it`() = runTest {
        val model = model()

        commented.emit(Commented(CommentTarget(CommentKind.Suggestion, "2"), 1))
        changed.emit(first.copy(status = "archived"))

        assertEquals(listOf(second.copy(commentCount = 1)), model.rows.value.items)
    }

    @Test
    fun `only a logged-in member is offered the box to write in`() {
        val model = model()

        assertFalse(model.state.value.member)

        reader.value = Account.Member(UserDto(id = "9", username = "wren"))

        assertTrue(model.state.value.member)
    }
}
