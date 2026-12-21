package moe.fanfiction.app

import io.mockk.coEvery
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.SiteInfoDto
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class ReadCheckViewModelTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val site = mockk<SiteRepository>()

    @Before
    fun setUp() {
        every { site.info } returns MutableStateFlow(SiteInfoDto(turnstileSiteKey = "key"))
        coEvery { site.passReadCheck("good") } returns Result.success(Unit)
        coEvery { site.passReadCheck("bad") } returns Result.failure(ApiError.Offline())
    }

    @Test
    fun `a second check on the same page has to be answered again`() {
        val model = ReadCheckViewModel(site)
        model.answer("good")
        assertTrue(model.state.value.passed)
        val first = model.state.value.round

        model.passHandled()

        assertFalse(model.state.value.passed)
        assertNotEquals(first, model.state.value.round)
    }

    @Test
    fun `a refused answer asks again and says why`() {
        val model = ReadCheckViewModel(site)

        model.answer("bad")

        assertFalse(model.state.value.passed)
        assertEquals(1, model.state.value.round)
        assertEquals(words(R.string.app_check_not_confirmed), model.state.value.problem)
        assertEquals("The check could not be confirmed. Try again.", english(model.state.value.problem))
    }
}
