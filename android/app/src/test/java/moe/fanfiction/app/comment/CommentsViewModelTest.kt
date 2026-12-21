package moe.fanfiction.app.comment

import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.CommentsRoute
import moe.fanfiction.app.english
import moe.fanfiction.app.Destination
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.gif.GifTools
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.ChapterRefDto
import moe.fanfiction.app.net.dto.ChapterSummaryDto
import moe.fanfiction.app.net.dto.CommentDto
import moe.fanfiction.app.net.dto.SiteInfoDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.PAGE_SIZE
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.people.ReportTools
import moe.fanfiction.app.story.AdultAnswer
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.words
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"
private const val STORY = "story-1"

class CommentsViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val me = UserDto(id = "me", username = "me")
    private val reader = MutableStateFlow<Account>(Account.Member(me))
    private val memberId = MutableStateFlow<String?>("me")
    private val held = MutableStateFlow<StoryDetailDto?>(story())
    private val asked = mutableListOf<Pair<Int, Int>>()
    private val comments = mockk<CommentRepository>()
    private val stories = mockk<StoryRepository>()
    private val account = mockk<AccountRepository>()
    private val site = mockk<SiteRepository>()
    private var threads = (1..3).map { comment("c$it") }

    private fun story(rating: String = "general", blocked: Boolean = false) = StoryDetailDto(
        id = STORY,
        title = "The Lamplighter",
        rating = rating,
        viewerBlocked = blocked,
        chapters = listOf(ChapterSummaryDto("chapter-2", 2)),
    )

    private fun comment(id: String, vararg replies: CommentDto, likes: Int = 0) =
        CommentDto(id = id, author = me, body = "<p>$id</p>", replies = replies.toList(), likeCount = likes)

    private fun model(route: CommentsRoute = CommentsRoute(CommentKind.Story, STORY)): CommentsViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<CommentsRoute>() } returns route

        return CommentsViewModel(saved, comments, stories, account, AdultAnswer(), mockk<BrowseRepository>(), mockk<PictureFiles>(), site, ReportTools(mockk()), GifTools(mockk()))
    }

    private fun showing(model: CommentsViewModel) = model.state.value as CommentsState.Showing

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { account.reader } returns reader
        every { account.memberId } returns memberId
        coEvery { account.known() } answers { Result.success(reader.value) }
        every { site.info } returns MutableStateFlow(SiteInfoDto(maxAttachments = 4))
        every { stories.open(STORY) } returns held
        every { stories.held(STORY) } answers { held.value }
        coEvery { comments.threads(any(), any(), any()) } answers {
            val limit = secondArg<Int>()
            val offset = thirdArg<Int>()

            asked += limit to offset
            Result.success(Page(threads.drop(offset).take(limit), threads.size))
        }
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `a story's comments open with its title, and a member may write`() {
        val model = model()

        assertEquals(Said("The Lamplighter"), showing(model).crumb)
        assertEquals(Destination.Story(STORY), showing(model).page)
        assertTrue(showing(model).canWrite)
        assertEquals(listOf("c1", "c2", "c3"), model.threads.value.items.map { it.id })
        coVerify(exactly = 0) { stories.story(any()) }
    }

    @Test
    fun `a guest and someone the writer has a block with cannot write`() {
        reader.value = Account.Guest
        memberId.value = null
        assertFalse(showing(model()).canWrite)
        assertNull(showing(model()).memberId)

        reader.value = Account.Member(me)
        held.value = story(blocked = true)
        assertFalse(showing(model()).canWrite)
    }

    @Test
    fun `a guest is asked about adult stories before their comments show`() {
        reader.value = Account.Guest
        held.value = story(rating = "explicit")
        val model = model()

        assertEquals(CommentsState.AskAdult("explicit"), model.state.value)
        model.answerAdult()
        assertEquals(CommentKind.Story, showing(model).kind)
    }

    @Test
    fun `a chapter's comments opened from a note find their story and chapter number`() {
        coEvery { stories.chapterRef("chapter-2") } returns Result.success(ChapterRefDto(STORY, 2))
        val model = model(CommentsRoute(CommentKind.Chapter, "chapter-2"))

        assertEquals(words(R.string.comment_story_chapter, "The Lamplighter", 2), showing(model).crumb)
        assertEquals("The Lamplighter, chapter 2", english(showing(model).crumb))
        assertEquals(Destination.Chapter(STORY, 2), showing(model).page)
        coVerify { comments.threads(CommentTarget(CommentKind.Chapter, "chapter-2", STORY), PAGE_SIZE, 0) }
    }

    @Test
    fun `a chapter opened by its number finds which chapter that is`() {
        val model = model(CommentsRoute(CommentKind.Chapter, "", storyId = STORY, number = 2))

        assertEquals(Destination.Chapter(STORY, 2), showing(model).page)
        coVerify { comments.threads(CommentTarget(CommentKind.Chapter, "chapter-2", STORY), PAGE_SIZE, 0) }
    }

    @Test
    fun `a like shows once the site has it, and a failed one says so`() {
        val model = model()
        coEvery { comments.like(CommentKind.Story, "c1", true) } returns Result.success(Unit)
        coEvery { comments.like(CommentKind.Story, "c2", true) } returns Result.failure(ApiError.Offline())

        model.toggleLike(model.threads.value.items[0])
        model.toggleLike(model.threads.value.items[1])

        assertEquals(listOf(1, 0, 0), model.threads.value.items.map { it.likeCount })
        assertTrue(model.threads.value.items[0].userLiked)
        assertEquals(words(R.string.comment_like_not_left), model.action.value.problem?.what)
        assertEquals("Your like could not be left.", english(model.action.value.problem?.what))
        assertEquals(emptySet<String>(), model.action.value.busy)
    }

    @Test
    fun `a deleted thread leaves the list and the count, also when it was already gone`() {
        val model = model()
        coEvery { comments.delete(any(), match { it.id == "c1" }) } returns Result.success(Unit)
        coEvery { comments.delete(any(), match { it.id == "c2" }) } returns Result.failure(ApiError.NotFound())

        model.delete(model.threads.value.items[0])
        model.delete(model.threads.value.items[0])

        assertEquals(listOf("c3"), model.threads.value.items.map { it.id })
        assertEquals(1, model.threads.value.total)
        assertNull(model.action.value.problem)
    }

    @Test
    fun `a reply reloads only its own thread and is shown`() {
        val model = model()
        coEvery { comments.post(any(), "<p>Same.</p>", "c2", emptyList()) } answers {
            threads = listOf(comment("c1"), comment("c2", comment("new")), comment("c3"))
            Result.success("new")
        }

        model.write(model.threads.value.items[1])
        model.send("<p>Same.</p>")

        assertEquals(listOf(PAGE_SIZE to 0, 1 to 1), asked)
        assertEquals(listOf("new"), model.threads.value.items[1].replies.map { it.id })
        assertNull(model.writing.value)
        assertEquals("new", model.marked.value)
        assertEquals("new", model.scrollTo.value)
    }

    @Test
    fun `a new comment reloads from the top, and a refused one keeps what was written`() {
        val model = model()
        coEvery { comments.post(any(), "<p>Hello</p>", null, emptyList()) } returns Result.failure(ApiError.Offline()) andThen Result.success("new")

        model.write()
        model.send("<p>Hello</p>")
        assertTrue(model.writing.value?.problem is ApiError.Offline)
        assertFalse(model.writing.value?.busy ?: true)

        model.send("<p>Hello</p>")
        assertNull(model.writing.value)
        assertEquals(listOf(PAGE_SIZE to 0, PAGE_SIZE to 0), asked)
    }

    @Test
    fun `an edit is saved under the comment's own id and its thread reloaded`() {
        val model = model()
        coEvery { comments.edit(CommentKind.Story, "c3", "<p>Better</p>") } returns Result.success(Unit)

        model.edit(model.threads.value.items[2])
        model.send("<p>Better</p>")

        assertEquals(listOf(PAGE_SIZE to 0, 1 to 2), asked)
        assertEquals("c3", model.marked.value)
    }

    @Test
    fun `a comment opened from a note is looked for page after page`() {
        threads = (1..45).map { comment("c$it") }
        val model = model(CommentsRoute(CommentKind.Story, STORY, comment = "c44"))

        assertEquals(listOf(0, 20, 40), asked.map { it.second })
        assertEquals(Looking.No, model.looking.value)
        assertEquals("c44", model.scrollTo.value)
        assertEquals("c44", model.marked.value)
    }

    @Test
    fun `a comment that is no longer there is said to be missing`() {
        val model = model(CommentsRoute(CommentKind.Story, STORY, comment = "gone"))

        assertEquals(Looking.Missing, model.looking.value)
        assertNull(model.scrollTo.value)
    }

    @Test
    fun `a comment opened on a page with no comments left is said to be missing`() {
        threads = emptyList()
        val model = model(CommentsRoute(CommentKind.Story, STORY, comment = "gone"))

        assertEquals(Looking.Missing, model.looking.value)
    }

    @Test
    fun `a comment past the end of what the site lists is not called deleted`() {
        threads = (1..1100).map { comment("c$it") }
        val model = model(CommentsRoute(CommentKind.Story, STORY, comment = "c1090"))

        assertEquals(Looking.TooFar, model.looking.value)
    }

    @Test
    fun `deleting reloads the list when replies were shown on their own, since they may have gone too`() {
        threads = listOf(comment("c1"), comment("c2"), CommentDto(id = "stray", parentId = "hidden", author = me))
        val model = model()
        coEvery { comments.delete(any(), match { it.id == "c1" }) } answers {
            threads = listOf(comment("c2"))
            Result.success(Unit)
        }

        model.delete(model.threads.value.items[0])

        assertEquals(listOf("c2"), model.threads.value.items.map { it.id })
        assertEquals(listOf(PAGE_SIZE to 0, PAGE_SIZE to 0), asked)
    }

    @Test
    fun `a chapter posted since the story was opened is found by asking the site again`() {
        coEvery { stories.story(STORY) } returns Result.success(story().copy(chapters = listOf(ChapterSummaryDto("chapter-2", 2), ChapterSummaryDto("chapter-3", 3))))
        val model = model(CommentsRoute(CommentKind.Chapter, "chapter-3", storyId = STORY))

        assertEquals(Destination.Chapter(STORY, 3), showing(model).page)
    }

    @Test
    fun `being logged out while writing keeps the page, and what was being written, in place`() {
        val model = model()
        coEvery { comments.post(any(), "<p>Hello</p>", null, emptyList()) } answers {
            reader.value = Account.Guest
            memberId.value = null
            held.value = null
            Result.failure(ApiError.SignedOut())
        }
        coEvery { stories.story(STORY) } returns Result.failure(ApiError.Offline())

        model.write()
        model.send("<p>Hello</p>")

        assertTrue(model.writing.value?.problem is ApiError.SignedOut)
        assertEquals(Said("The Lamplighter"), showing(model).crumb)
        assertFalse(showing(model).canWrite)
    }

    @Test
    fun `the page says how many pictures the site takes`() {
        assertEquals(4, showing(model()).mostPictures)
    }
}
