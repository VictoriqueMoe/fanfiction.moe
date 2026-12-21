package moe.fanfiction.app.account

import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.english
import moe.fanfiction.app.R
import moe.fanfiction.app.ResetPasswordRoute
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.VerifyEmailRoute
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.net.dto.SiteInfoDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.offline.FileSaver
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.words
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"

class AccountViewModelsTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val account = mockk<AccountRepository>()
    private val site = mockk<SiteRepository>()
    private val reader = MutableStateFlow<Account>(Account.Guest)
    private val memberId = MutableStateFlow<String?>(null)
    private val info = MutableStateFlow<SiteInfoDto?>(null)
    private val wren = ProfileDto(id = "1", username = "wren", displayName = "Wren", email = "wren@x.example", bio = "<p>Hi</p>")

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        every { account.reader } returns reader
        every { account.memberId } returns memberId
        every { site.info } returns info
        coEvery { site.refresh() } returns Result.success(SiteInfoDto(registrationType = "open", emailEnabled = true))
        coEvery { site.languages() } returns Result.success(listOf(LanguageDto("en", "English")))
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    private fun logIn(id: String = "1") {
        reader.value = Account.Member(UserDto(id = id, username = "wren", private = PrivateDto(emailVerified = false)))
        memberId.value = id
    }

    private fun RegisterViewModel.fillIn() {
        username.setTextAndPlaceCursorAtEnd(" wren ")
        email.setTextAndPlaceCursorAtEnd("wren@x.example")
        password.setTextAndPlaceCursorAtEnd("one two three")
        confirm.setTextAndPlaceCursorAtEnd("one two three")
        setAgreed(true)
    }

    @Test
    fun `a new account is not sent while a field is empty`() {
        val model = RegisterViewModel(account, site)

        model.submit()

        assertEquals(words(R.string.account_needs_new_username), model.state.value.problems.username)
        assertEquals("Choose a username.", english(model.state.value.problems.username))
        coVerify(exactly = 0) { account.register(any()) }
    }

    @Test
    fun `a new account is sent trimmed, with no invite on an open site`() {
        coEvery { account.register(any()) } returns Result.success(Unit)
        val model = RegisterViewModel(account, site)
        model.fillIn()

        model.submit()

        assertTrue(model.state.value.done)
        coVerify { account.register(match { it.username == "wren" && it.inviteCode == null && it.turnstileToken == null }) }
    }

    @Test
    fun `the site's refusal of a new account is shown and the form stays`() {
        coEvery { account.register(any()) } returns Result.failure(ApiError.Other(409, null, "that username is taken"))
        val model = RegisterViewModel(account, site)
        model.fillIn()

        model.submit()

        assertFalse(model.state.value.done)
        assertEquals(Said("That username is taken."), model.state.value.problem)
    }

    @Test
    fun `the sign-up form says so when it cannot load, and passing the check keeps that on show`() {
        coEvery { site.refresh() } returns Result.failure(ApiError.Offline())
        val model = RegisterViewModel(account, site)

        assertFalse(model.state.value.loaded)

        model.checkPassed("token")

        assertEquals(words(R.string.problem_offline), model.state.value.problem)
        assertEquals("No connection. Check your internet and try again.", english(model.state.value.problem))
    }

    @Test
    fun `passing the check clears only what the check itself said`() {
        assertNull(afterCheckPassed(words(R.string.account_check_failed)))
        assertNull(afterCheckPassed(words(R.string.account_check_needed)))
        assertEquals(Said("That username is taken."), afterCheckPassed(Said("That username is taken.")))
        assertNull(afterCheckPassed(null))
    }

    @Test
    fun `a different member logging in gets their own profile and an empty sign-in page, never the last member's`() {
        coEvery { account.ownProfile() } returns Result.success(wren) andThen Result.failure(ApiError.Offline())
        coEvery { account.twoFactorOn() } returns Result.success(true)
        logIn()
        val profile = ProfileSettingsViewModel(account, site, mockk<PictureFiles>())
        val signIn = SignInSettingsViewModel(account, site)
        signIn.newEmail.setTextAndPlaceCursorAtEnd("typed@x.example")

        memberId.value = null
        memberId.value = "2"

        assertNull(profile.state.value.profile)
        assertTrue(profile.state.value.loadProblem is ApiError.Offline)
        assertEquals("", signIn.newEmail.text.toString())
        assertNull(signIn.state.value.email)
    }

    @Test
    fun `a reset link is asked for by username, and only once the check has passed`() {
        coEvery { site.refresh() } returns Result.success(SiteInfoDto(emailEnabled = true, turnstileEnabled = true, turnstileSiteKey = "key"))
        coEvery { account.forgotPassword("wren", "token") } returns Result.success(Unit)
        val model = ForgotPasswordViewModel(account, site)
        model.username.setTextAndPlaceCursorAtEnd("wren")

        model.submit()
        assertEquals(words(R.string.account_check_needed), model.state.value.problem)
        assertEquals("Complete the verification check.", english(model.state.value.problem))

        model.checkPassed("token")
        model.submit()

        assertTrue(model.state.value.sent)
    }

    @Test
    fun `a new password must be typed twice the same before it is sent`() {
        val saved = SavedStateHandle()
        every { saved.toRoute<ResetPasswordRoute>() } returns ResetPasswordRoute("code")
        val model = ResetPasswordViewModel(saved, account)
        model.new.setTextAndPlaceCursorAtEnd("one")
        model.confirm.setTextAndPlaceCursorAtEnd("two")

        model.submit()

        assertEquals(words(R.string.account_passwords_differ), model.state.value.confirmProblem)
        assertEquals("The passwords do not match.", english(model.state.value.confirmProblem))
        coVerify(exactly = 0) { account.resetPassword(any(), any()) }
    }

    @Test
    fun `a finished reset is remembered, so coming back does not offer the used link again`() {
        val saved = SavedStateHandle()
        every { saved.toRoute<ResetPasswordRoute>() } returns ResetPasswordRoute("code")
        coEvery { account.resetPassword("code", "one two") } returns Result.success(Unit)
        val model = ResetPasswordViewModel(saved, account)
        model.new.setTextAndPlaceCursorAtEnd("one two")
        model.confirm.setTextAndPlaceCursorAtEnd("one two")

        model.submit()

        assertTrue(model.state.value.done)
        assertTrue(ResetPasswordViewModel(saved, account).state.value.done)
    }

    @Test
    fun `a verify link is sent once, even when the page is built again`() {
        val saved = SavedStateHandle()
        every { saved.toRoute<VerifyEmailRoute>() } returns VerifyEmailRoute("code")
        coEvery { account.verifyEmail("code") } returns Result.success(Unit)

        assertEquals(Verifying.Verified, VerifyEmailViewModel(saved, account).state.value)
        assertEquals(Verifying.Verified, VerifyEmailViewModel(saved, account).state.value)
        coVerify(exactly = 1) { account.verifyEmail("code") }
    }

    @Test
    fun `a verify link with no code is not sent, and a refused one says why`() {
        val empty = SavedStateHandle()
        every { empty.toRoute<VerifyEmailRoute>() } returns VerifyEmailRoute("")
        val used = SavedStateHandle()
        every { used.toRoute<VerifyEmailRoute>() } returns VerifyEmailRoute("old")
        coEvery { account.verifyEmail("old") } returns Result.failure(ApiError.Other(400, null, "verification link is invalid or has expired"))

        assertEquals(Verifying.NoCode, VerifyEmailViewModel(empty, account).state.value)
        assertEquals(Verifying.Failed(Said("Verification link is invalid or has expired."), canRetry = false), VerifyEmailViewModel(used, account).state.value)
    }

    @Test
    fun `the profile form fills in from the member's own profile`() {
        coEvery { account.ownProfile() } returns Result.success(wren)
        logIn()

        val model = ProfileSettingsViewModel(account, site, mockk<PictureFiles>())

        assertEquals("Wren", model.displayName.text.toString())
        assertEquals("<p>Hi</p>", model.state.value.about)
        assertEquals(listOf(LanguageDto("en", "English")), model.state.value.languages)
    }

    @Test
    fun `the profile form keeps what was typed when the same member logs in again, and reloads for another`() {
        coEvery { account.ownProfile() } returns Result.success(wren) andThen Result.success(wren.copy(id = "2", displayName = "Robin"))
        logIn()
        val model = ProfileSettingsViewModel(account, site, mockk<PictureFiles>())
        model.displayName.setTextAndPlaceCursorAtEnd("Wren the Second")

        memberId.value = null
        memberId.value = "1"
        assertEquals("Wren the Second", model.displayName.text.toString())

        memberId.value = null
        memberId.value = "2"
        assertEquals("Robin", model.displayName.text.toString())
    }

    @Test
    fun `a list of languages that cannot load is said, and loads on the next try`() {
        coEvery { account.ownProfile() } returns Result.success(wren)
        coEvery { site.languages() } returns Result.failure(ApiError.Offline()) andThen Result.success(listOf(LanguageDto("ja", "Japanese")))
        logIn()
        val model = ProfileSettingsViewModel(account, site, mockk<PictureFiles>())

        assertTrue(model.state.value.languagesProblem is ApiError.Offline)

        model.loadLanguages()

        assertNull(model.state.value.languagesProblem)
        assertEquals(listOf(LanguageDto("ja", "Japanese")), model.state.value.languages)
    }

    @Test
    fun `about you over the site's length is refused before it is sent`() {
        coEvery { account.ownProfile() } returns Result.success(wren)
        logIn()
        val model = ProfileSettingsViewModel(account, site, mockk<PictureFiles>())

        model.save("<p>long</p>", ABOUT_LENGTH + 1)

        assertTrue(model.state.value.outcome?.failed == true)
        coVerify(exactly = 0) { account.saveProfile(any()) }
    }

    @Test
    fun `the sign-in page tells an address still loading from one that could not load`() {
        coEvery { account.ownProfile() } returns Result.failure(ApiError.Offline()) andThen Result.success(wren)
        coEvery { account.twoFactorOn() } returns Result.success(false)
        val model = SignInSettingsViewModel(account, site)

        assertNull(model.state.value.email)
        assertNull(model.state.value.emailProblem)

        logIn()
        assertTrue(model.state.value.emailProblem is ApiError.Offline)

        model.load()
        assertEquals("wren@x.example", model.state.value.email)
        assertNull(model.state.value.emailProblem)
    }

    @Test
    fun `deleting the account with the wrong password says so and clears the box`() {
        coEvery { account.deleteAccount("nope") } returns Result.failure(ApiError.Other(401, null, "password is incorrect"))
        val saver = mockk<FileSaver>()
        every { saver.saving } returns MutableStateFlow(emptySet())
        val model = DataSettingsViewModel(account, site, saver)
        model.askToDelete(true)
        model.password.setTextAndPlaceCursorAtEnd("nope")

        model.delete()

        assertEquals(Said("Password is incorrect."), model.state.value.deleteProblem)
        assertEquals("", model.password.text.toString())
        assertTrue(model.state.value.deleting)
    }

    @Test
    fun `a member with an unverified address can send themselves a new link`() {
        coEvery { account.resendVerification() } returns Result.success(Unit)
        logIn()
        val model = AccountNoticesViewModel(account, site)

        assertEquals(listOf(words(R.string.account_verify_your_email)), model.state.value.notices.map { it.title })

        model.resend()

        assertEquals(Outcome(words(R.string.account_new_link_sent)), model.state.value.sent)
    }
}
