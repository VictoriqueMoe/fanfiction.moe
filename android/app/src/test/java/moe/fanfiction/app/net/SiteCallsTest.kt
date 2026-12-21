package moe.fanfiction.app.net

import io.mockk.coEvery
import io.mockk.mockk
import java.io.IOException
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.net.dto.UserDto
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response

class SiteCallsTest {
    private val accountApi = mockk<AccountApi>()
    private val current = CurrentAccount()
    private val calls = SiteCalls(accountApi, current)

    @Before
    fun setUp() {
        current.reader.value = Account.Member(UserDto(id = "1"))
    }

    private fun refused(): Nothing =
        throw HttpException(Response.error<Unit>(401, """{"error":"invalid or expired session"}""".toResponseBody()))

    @Test
    fun `a refusal means signed out when the site no longer knows the person`() = runTest {
        coEvery { accountApi.session() } returns "null".toResponseBody()

        val error = calls.call { refused() }.exceptionOrNull()

        assertTrue(error is ApiError.SignedOut)
        assertEquals(Account.Guest, current.reader.value)
    }

    @Test
    fun `a refusal while the login still works does not sign the person out`() = runTest {
        coEvery { accountApi.session() } returns """{"id":"1","username":"wren"}""".toResponseBody()

        val error = calls.call { refused() }.exceptionOrNull()

        assertEquals(401, (error as ApiError.Other).status)
    }

    @Test
    fun `a refusal does not sign the person out when the site cannot be asked`() = runTest {
        coEvery { accountApi.session() } throws IOException()

        val error = calls.call { refused() }.exceptionOrNull()

        assertEquals(401, (error as ApiError.Other).status)
        assertTrue(current.reader.value is Account.Member)
    }

    @Test
    fun `being told no brings what the person may do up to date, and stays a refusal`() = runTest {
        coEvery { accountApi.session() } returns """{"id":"1","username":"wren","role":"member"}""".toResponseBody()

        val error = calls.call<Unit> {
            throw HttpException(Response.error<Unit>(403, """{"error":"insufficient permissions"}""".toResponseBody()))
        }.exceptionOrNull()

        assertEquals(403, (error as ApiError.Other).status)
        assertEquals("wren", (current.reader.value as Account.Member).user.username)
    }

    @Test
    fun `nobody signed in is an answer, not an error`() = runTest {
        coEvery { accountApi.session() } returns "null".toResponseBody()

        val session = calls.session()

        assertTrue(session.isSuccess)
        assertNull(session.getOrNull())
    }

    @Test
    fun `no connection is told apart from an error`() = runTest {
        assertTrue(calls.call { throw IOException() }.exceptionOrNull() is ApiError.Offline)
    }
}
