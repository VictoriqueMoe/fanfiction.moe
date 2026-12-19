package moe.fanfiction.app.account

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.SiteApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.SiteInfoDto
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

        assertEquals("Enter your username.", model.state.value.usernameProblem)
        assertEquals("Enter your password.", model.state.value.passwordProblem)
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

        assertEquals("Complete the verification check.", model.state.value.problem)
        coVerify(exactly = 0) { account.login(any(), any(), any()) }
    }

    @Test
    fun `the check's answer is sent once and then asked for again`() {
        coEvery { account.login("wren", "secret", "token") } returns Result.failure(ApiError.Other(401, null, ""))
        val model = model(checkOn = true)
        model.fillIn()
        model.checkPassed("token")

        model.submit()

        assertEquals("The username or password is wrong.", model.state.value.problem)
        assertEquals("", model.state.value.token)
        assertEquals(1, model.state.value.checkRound)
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
        assertEquals("Your account has been banned.", loginProblem(ApiError.Banned()))
        assertEquals("Too many tries. Wait a minute and try again.", loginProblem(ApiError.Other(429, null, "")))
    }
}
