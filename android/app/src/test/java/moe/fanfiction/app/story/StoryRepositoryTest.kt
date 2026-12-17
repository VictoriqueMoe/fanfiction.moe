package moe.fanfiction.app.story

import io.mockk.coEvery
import io.mockk.mockk
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.account.CurrentReader
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.StoryApi
import moe.fanfiction.app.net.dto.PlaceDto
import moe.fanfiction.app.net.dto.ReadingStateDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test

class StoryRepositoryTest {
    private val api = mockk<StoryApi>()
    private val stories = StoryRepository(api, SiteCalls(mockk(), CurrentReader()))

    @Before
    fun setUp() {
        coEvery { api.story(any()) } answers { StoryDetailDto(id = firstArg(), title = "Story ${firstArg<String>()}") }
    }

    @Test
    fun `opening a second story leaves the first one there to go back to`() = runTest {
        stories.story("a")
        stories.story("b")

        assertEquals("Story a", stories.open("a").first()?.title)
        assertEquals("Story b", stories.open("b").first()?.title)
    }

    @Test
    fun `saving a place changes only that story`() = runTest {
        stories.story("a")
        stories.story("b")
        coEvery { api.savePlace("a", PlaceDto(4)) } returns ReadingStateDto(chapterNumber = 4, readThrough = 3)

        stories.savePlace("a", 4)

        assertEquals(4, stories.held("a")?.readingProgress)
        assertEquals(3, stories.held("a")?.readThrough)
        assertEquals(0, stories.held("b")?.readingProgress)
    }

    @Test
    fun `a place saved in a story that is not open opens nothing`() = runTest {
        coEvery { api.savePlace("c", PlaceDto(1)) } returns ReadingStateDto(chapterNumber = 1)

        stories.savePlace("c", 1)

        assertNull(stories.held("c"))
    }
}
