package moe.fanfiction.app.account

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.english
import moe.fanfiction.app.R
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.SiteApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.SiteInfoDto
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test

class LoginViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val account = mockk<AccountRepository>()
    private val siteApi = mockk<SiteApi>()

    private fun model(checkOn: Boolean = false): LoginViewModel {
        coEvery { siteApi.info() } returns SiteInfoDto(turnstileEnabled = checkOn, turnstileSiteKey = "key")

        return LoginViewModel(account, siteApi, SiteCalls(mockk<AccountApi>(), CurrentAccount()))
    }

    private fun LoginViewModel.fillIn() {
        username.setTextAndPlaceCursorAtEnd("wren")
        password.setTextAndPlaceCursorAtEnd("secret")
    }

    @Test
    fun `empty fields are named and nothing is sent`() {
        val model = model()

        model.submit()

        assertEquals(words(R.string.account_needs_username), model.state.value.usernameProblem)
        assertEquals(words(R.string.account_needs_password), model.state.value.passwordProblem)
        assertEquals("Enter your username.", english(model.state.value.usernameProblem))
        assertEquals("Enter your password.", english(model.state.value.passwordProblem))
        coVerify(exactly = 0) { account.login(any(), any(), any()) }
    }

    @Test
    fun `the check is asked for only when the site has it on`() {
        assertNull(model(checkOn = false).state.value.siteKey)
        assertEquals("key", model(checkOn = true).state.value.siteKey)
    }

    @Test
    fun `logging in waits for the check`() {
        val model = model(checkOn = true)
        model.fillIn()

        model.submit()

        assertEquals(words(R.string.account_check_needed), model.state.value.problem)
        assertEquals("Complete the verification check.", english(model.state.value.problem))
        coVerify(exactly = 0) { account.login(any(), any(), any()) }
    }

    @Test
    fun `the check's answer is sent once and then asked for again`() {
        coEvery { account.login("wren", "secret", "token") } returns Result.failure(ApiError.Other(401, null, ""))
        val model = model(checkOn = true)
        model.fillIn()
        model.checkPassed("token")

        model.submit()

        assertEquals(words(R.string.account_login_wrong), model.state.value.problem)
        assertEquals("The username or password is wrong.", english(model.state.value.problem))
        assertEquals("", model.state.value.token)
        assertEquals(1, model.state.value.checkRound)
    }

    @Test
    fun `a refusal stays on show when the next check passes, and a check that could not load is cleared by one that does`() {
        coEvery { account.login("wren", "secret", "token") } returns Result.failure(ApiError.Other(401, null, ""))
        val model = model(checkOn = true)
        model.fillIn()
        model.checkPassed("token")
        model.submit()

        model.checkPassed("again")
        assertEquals(words(R.string.account_login_wrong), model.state.value.problem)
        assertEquals("The username or password is wrong.", english(model.state.value.problem))

        model.checkFailed()
        assertEquals(words(R.string.account_check_failed), model.state.value.problem)

        model.checkPassed("third")
        assertNull(model.state.value.problem)
    }

    @Test
    fun `the page says when the site takes no new accounts`() {
        coEvery { siteApi.info() } returns SiteInfoDto(registrationType = REGISTRATION_CLOSED)

        assertEquals(true, LoginViewModel(account, siteApi, SiteCalls(mockk<AccountApi>(), CurrentAccount())).state.value.closed)
        assertEquals(false, model().state.value.closed)
    }

    @Test
    fun `two-factor leads to the code screen`() {
        coEvery { account.login("wren", "secret", null) } returns Result.success(LoginStep.TwoFactor)
        val model = model()
        model.fillIn()

        model.submit()

        assertEquals(LoginStep.TwoFactor, model.state.value.next)
    }

    @Test
    fun `a ban and too many tries are told apart`() {
        assertEquals(words(R.string.problem_banned), loginProblem(ApiError.Banned()))
        assertEquals(words(R.string.account_login_too_many_tries), loginProblem(ApiError.Other(429, null, "")))
        assertEquals("Your account has been banned.", english(loginProblem(ApiError.Banned())))
        assertEquals("Too many tries. Wait a minute and try again.", english(loginProblem(ApiError.Other(429, null, ""))))
        assertEquals("The site answered with error 502.", english(loginProblem(ApiError.Other(502, null, "status 502", explained = false))))
    }
}
