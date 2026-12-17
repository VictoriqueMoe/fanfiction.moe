package moe.fanfiction.app.settings

import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import moe.fanfiction.app.account.CurrentReader
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.dto.UserDto
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test

class SettingsRepositoryTest {
    private val saved = MutableStateFlow(SettingsDto())
    private val device = mockk<DeviceSettings>()
    private val api = mockk<AccountApi>()
    private val current = CurrentReader()
    private val settings by lazy { SettingsRepository(device, api, SiteCalls(api, current), current) }

    private fun member(settings: SettingsDto) = Reader.Member(UserDto(id = "1", private = PrivateDto(settings = settings)))

    @Before
    fun setUp() {
        every { device.saved } returns saved
        every { device.save(any()) } answers { saved.value = firstArg() }
        coEvery { api.saveSettings(any()) } returns Unit
    }

    @Test
    fun `a guest's choice stays on the phone`() = runTest {
        current.reader.value = Reader.Guest

        settings.change(SettingsDto(readerSize = "large"))
        settings.change(SettingsDto(colourScheme = "dark"))

        assertEquals(SettingsDto(readerSize = "large", colourScheme = "dark"), settings.settings.first())
        coVerify(exactly = 0) { api.saveSettings(any()) }
    }

    @Test
    fun `the account wins over the phone, one setting at a time`() = runTest {
        saved.value = SettingsDto(readerSize = "huge", readerLeading = "airy")
        current.reader.value = member(SettingsDto(readerSize = "small"))

        assertEquals(SettingsDto(readerSize = "small", readerLeading = "airy"), settings.settings.first())
    }

    @Test
    fun `a member's choice shows at once and only that one is sent`() = runTest {
        current.reader.value = member(SettingsDto(readerSize = "small", readerTypeface = "hand"))

        settings.change(SettingsDto(readerSize = "large"))

        assertEquals(SettingsDto(readerSize = "large", readerTypeface = "hand"), settings.settings.first())
        coVerify(exactly = 1) { api.saveSettings(SettingsDto(readerSize = "large")) }
    }
}
