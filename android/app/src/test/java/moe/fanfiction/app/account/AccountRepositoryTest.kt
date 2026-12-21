package moe.fanfiction.app.account

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import java.io.IOException
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.PeopleApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.LoginAnswerDto
import moe.fanfiction.app.net.dto.LoginDto
import moe.fanfiction.app.net.dto.PasswordDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.RegisterDto
import moe.fanfiction.app.net.dto.ResetPasswordDto
import moe.fanfiction.app.net.dto.TokenDto
import moe.fanfiction.app.net.dto.UserDto
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class AccountRepositoryTest {
    private val api = mockk<AccountApi>()
    private val people = mockk<PeopleApi>()
    private val current = CurrentAccount()
    private val account = AccountRepository(api, people, SiteCalls(api, current), current, mockk(), mockk())
    private val wren = """{"id":"1","username":"wren"}"""

    private fun loggedIn() {
        current.reader.value = Account.Member(UserDto(id = "1", username = "wren"))
    }

    @Test
    fun `a new account is logged in straight away`() = runTest {
        val form = RegisterDto("wren", "secret", "wren@x.example")
        coEvery { api.register(form) } returns Unit
        coEvery { api.session() } returns wren.toResponseBody()

        assertTrue(account.register(form).isSuccess)
        assertTrue(account.reader.value is Account.Member)
    }

    @Test
    fun `a password reset asks the site who is still logged in, so resetting another account keeps this one`() = runTest {
        loggedIn()
        coEvery { api.resetPassword(ResetPasswordDto("code", "new secret")) } returns Unit
        coEvery { api.session() } returns wren.toResponseBody()

        assertTrue(account.resetPassword("code", "new secret").isSuccess)
        assertTrue(account.reader.value is Account.Member)

        coEvery { api.session() } returns "null".toResponseBody()
        account.resetPassword("code", "new secret")
        assertEquals(Account.Guest, account.reader.value)
    }

    @Test
    fun `verifying an address re-reads a logged-in member, and asks nothing for a guest`() = runTest {
        coEvery { api.verifyEmail(TokenDto("code")) } returns Unit
        coEvery { api.session() } returns """{"id":"1","username":"wren","email_verified":true}""".toResponseBody()

        account.verifyEmail("code")
        coVerify(exactly = 0) { api.session() }

        loggedIn()
        account.verifyEmail("code")
        coVerify(exactly = 1) { api.session() }
    }

    @Test
    fun `your own profile cannot be asked for while logged out`() = runTest {
        assertTrue(account.ownProfile().exceptionOrNull() is ApiError.SignedOut)

        loggedIn()
        coEvery { people.profile("wren") } returns ProfileDto(id = "1", username = "wren")
        assertEquals("1", account.ownProfile().getOrNull()?.id)
    }

    @Test
    fun `saving the profile re-reads the member and tells the open profile page`() = runTest(UnconfinedTestDispatcher()) {
        loggedIn()
        coEvery { api.saveProfile(any()) } returns Unit
        coEvery { api.session() } returns """{"id":"1","username":"wren","display_name":"Wren"}""".toResponseBody()
        var told = 0
        val listening = backgroundScope.launch { account.profileChanged.collect { told++ } }

        account.saveProfile(withBannerFocus(ProfileDto(), 40f))

        assertEquals("Wren", (account.reader.value as Account.Member).user.displayName)
        assertEquals(1, told)
        listening.cancel()
    }

    @Test
    fun `deleting the account logs the phone out and says it was deleted`() = runTest(UnconfinedTestDispatcher()) {
        loggedIn()
        coEvery { api.deleteAccount(PasswordDto("secret")) } returns Unit
        var deleted = 0
        val listening = backgroundScope.launch { account.deleted.collect { deleted++ } }

        assertTrue(account.deleteAccount("secret").isSuccess)

        assertEquals(Account.Guest, account.reader.value)
        assertEquals(1, deleted)
        listening.cancel()
    }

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
