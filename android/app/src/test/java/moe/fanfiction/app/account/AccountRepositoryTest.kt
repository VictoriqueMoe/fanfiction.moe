package moe.fanfiction.app.account

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import java.io.IOException
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.LoginAnswerDto
import moe.fanfiction.app.net.dto.LoginDto
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class AccountRepositoryTest {
    private val api = mockk<AccountApi>()
    private val current = CurrentAccount()
    private val account = AccountRepository(api, SiteCalls(api, current), current)

    @Test
    fun `a login asks the site who signed in`() = runTest {
        coEvery { api.login(LoginDto("wren", "secret")) } returns LoginAnswerDto()
        coEvery { api.session() } returns """{"id":"1","username":"wren"}""".toResponseBody()

        val step = account.login(" wren ", "secret", null)

        assertEquals(LoginStep.Done, step.getOrNull())
        assertEquals("wren", (account.reader.value as Account.Member).user.username)
    }

    @Test
    fun `two-factor does not count as signed in`() = runTest {
        coEvery { api.login(any()) } returns LoginAnswerDto(twoFactorRequired = true)

        assertEquals(LoginStep.TwoFactor, account.login("wren", "secret", null).getOrNull())
        assertEquals(Account.Unknown, account.reader.value)
        coVerify(exactly = 0) { api.session() }
    }

    @Test
    fun `starting without a connection leaves the question open until the site can be asked`() = runTest {
        coEvery { api.session() } throws IOException() andThen """{"id":"1","username":"wren"}""".toResponseBody()

        assertTrue(account.known().isFailure)
        assertEquals(Account.Unknown, account.reader.value)

        assertTrue(account.known().getOrNull() is Account.Member)
        account.known()
        coVerify(exactly = 2) { api.session() }
    }

    @Test
    fun `nobody signed in is a guest`() = runTest {
        coEvery { api.session() } returns "null".toResponseBody()

        assertTrue(account.refresh().isSuccess)
        assertEquals(Account.Guest, account.reader.value)
    }
}
