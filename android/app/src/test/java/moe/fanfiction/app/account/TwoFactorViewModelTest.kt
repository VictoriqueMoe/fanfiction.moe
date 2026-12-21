package moe.fanfiction.app.account

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import io.mockk.coEvery
import io.mockk.mockk
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.english
import moe.fanfiction.app.R
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

class TwoFactorViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val account = mockk<AccountRepository>()

    @Test
    fun `a wrong code can be tried again`() {
        coEvery { account.verify("123456", false) } returns Result.failure(ApiError.Other(400, "invalid_code", ""))
        val model = TwoFactorViewModel(account)
        model.code.setTextAndPlaceCursorAtEnd("123456")

        model.submit()

        assertEquals(words(R.string.account_code_wrong), model.state.value.problem)
        assertEquals("That code is wrong. Check it and try again.", english(model.state.value.problem))
        assertFalse(model.state.value.expired)
    }

    @Test
    fun `an expired login has to start again`() {
        coEvery { account.verify(any(), any()) } returns Result.failure(ApiError.Other(401, "two_factor_expired", ""))
        val model = TwoFactorViewModel(account)
        model.code.setTextAndPlaceCursorAtEnd("123456")

        model.submit()

        assertTrue(model.state.value.expired)
    }

    @Test
    fun `the right code finishes the login and can trust the phone`() {
        coEvery { account.verify("123456", true) } returns Result.success(LoginStep.Done)
        val model = TwoFactorViewModel(account)
        model.code.setTextAndPlaceCursorAtEnd("123456")
        model.setTrustDevice(true)

        model.submit()

        assertTrue(model.state.value.done)
    }

    @Test
    fun `switching to a recovery code clears what was typed`() {
        val model = TwoFactorViewModel(account)
        model.code.setTextAndPlaceCursorAtEnd("123")

        model.switchMode()

        assertEquals("", model.code.text.toString())
        assertTrue(model.state.value.recovering)
    }
}
