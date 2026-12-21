package moe.fanfiction.app.follow

import io.mockk.coEvery
import io.mockk.coJustRun
import io.mockk.coVerify
import io.mockk.mockk
import java.io.IOException
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.net.FollowApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.FollowingDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class FollowRepositoryTest {
    private val api = mockk<FollowApi>()
    private val current = CurrentAccount()
    private val shelf = ShelfChanges()
    private val follows = FollowRepository(api, SiteCalls(mockk(), current), current, shelf)
    private val harbour = Followed(FollowKind.Fandom, "harbour")

    private fun reading(id: String) {
        current.reader.value = Account.Member(UserDto(id = id))
    }

    @Test
    fun `following shows everywhere the same thing does`() = runTest {
        reading("1")
        coEvery { api.following("fandom", "harbour") } returns FollowingDto(false)
        coJustRun { api.follow("fandom", "harbour") }
        follows.refresh(harbour)
        assertEquals(false, follows.following(harbour).first())

        follows.change(harbour, follow = true)

        assertEquals(true, follows.following(harbour).first())
        assertEquals(1, shelf.version(ShelfPart.Following))
        coVerify { api.follow("fandom", "harbour") }
    }

    @Test
    fun `a follow that failed changes nothing`() = runTest {
        reading("1")
        follows.learned(harbour, following = true)
        coEvery { api.unfollow("fandom", "harbour") } throws IOException()

        assertTrue(follows.change(harbour, follow = false).isFailure)
        assertEquals(true, follows.following(harbour).first())
    }

    @Test
    fun `the next person to log in does not see who the last one followed`() = runTest {
        reading("1")
        follows.learned(harbour, following = true)

        reading("2")
        assertNull(follows.following(harbour).first())

        current.reader.value = Account.Guest
        assertNull(follows.following(harbour).first())
    }
}
