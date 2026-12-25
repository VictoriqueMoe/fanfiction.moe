package moe.fanfiction.app.account

import android.net.Uri
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import java.time.LocalDate
import java.time.ZoneOffset
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.sizeWords
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

data class Outcome(val text: Words, val failed: Boolean = false)

data class ProfileSettingsState(
    val profile: ProfileDto? = null,
    val about: String = "",
    val loadProblem: Throwable? = null,
    val choices: ProfileChoices = ProfileChoices(),
    val languages: List<LanguageDto> = emptyList(),
    val languagesProblem: Throwable? = null,
    val saving: Boolean = false,
    val outcome: Outcome? = null,
    val pictureBusy: Boolean = false,
    val pictureOutcome: Outcome? = null,
    val focus: Float = 50f,
)

fun tooLarge(picture: Picture, largest: Long): Words? =
    words(R.string.account_picture_too_large, picture.name, sizeWords(picture.size), sizeWords(largest)).takeIf { largest in 1..<picture.size }

fun aboutTooLong(length: Int): Words? = words(R.string.account_about_too_long, length, ABOUT_LENGTH).takeIf { length > ABOUT_LENGTH }

@HiltViewModel
class ProfileSettingsViewModel @Inject constructor(
    private val account: AccountRepository,
    private val site: SiteRepository,
    private val pictures: PictureFiles,
) : ViewModel() {
    private val _state = MutableStateFlow(ProfileSettingsState())

    val displayName = TextFieldState()
    val customGender = TextFieldState()
    val pronounSubject = TextFieldState()
    val pronounPossessive = TextFieldState()
    val website = TextFieldState()
    val bluesky = TextFieldState()
    val fediverse = TextFieldState()
    val tumblr = TextFieldState()
    val twitter = TextFieldState()
    val github = TextFieldState()
    val discord = TextFieldState()

    val state: StateFlow<ProfileSettingsState> = _state

    init {
        loadLanguages()
        viewModelScope.launch {
            account.memberId.filterNotNull().collect { memberId ->
                if (_state.value.profile?.id != memberId) {
                    _state.update { ProfileSettingsState(languages = it.languages, languagesProblem = it.languagesProblem) }
                    load()
                }
            }
        }
    }

    fun loadLanguages() {
        _state.update { it.copy(languagesProblem = null) }

        viewModelScope.launch {
            site.languages()
                .onSuccess { languages -> _state.update { it.copy(languages = languages) } }
                .onFailure { problem -> _state.update { it.copy(languagesProblem = problem) } }
        }
    }

    fun load() {
        _state.update { it.copy(loadProblem = null) }

        viewModelScope.launch {
            account.ownProfile()
                .onSuccess(::show)
                .onFailure { problem -> _state.update { it.copy(loadProblem = problem) } }
        }
    }

    private fun show(profile: ProfileDto) {
        (val gender, val subject = pronounSubject, val possessive = pronounPossessive) = profile

        displayName.setTextAndPlaceCursorAtEnd(profile.displayName)
        customGender.setTextAndPlaceCursorAtEnd(if (genderChoiceOf(gender) == CUSTOM) gender.trim() else "")
        pronounSubject.setTextAndPlaceCursorAtEnd(subject)
        pronounPossessive.setTextAndPlaceCursorAtEnd(possessive)
        website.setTextAndPlaceCursorAtEnd(profile.website)
        bluesky.setTextAndPlaceCursorAtEnd(profile.socialBluesky)
        fediverse.setTextAndPlaceCursorAtEnd(profile.socialFediverse)
        tumblr.setTextAndPlaceCursorAtEnd(profile.socialTumblr)
        twitter.setTextAndPlaceCursorAtEnd(profile.socialTwitter)
        github.setTextAndPlaceCursorAtEnd(profile.socialGithub)
        discord.setTextAndPlaceCursorAtEnd(profile.socialDiscord)
        _state.update { it.copy(profile = profile, about = profile.bio, choices = choicesOf(profile), focus = profile.bannerPosition) }
    }

    fun choose(change: ProfileChoices.() -> ProfileChoices) {
        _state.update { it.copy(choices = it.choices.change(), outcome = null) }
    }

    fun setDob(dob: String, today: LocalDate = LocalDate.now(ZoneOffset.UTC)) {
        choose { copy(dob = dob, hideMature = hideMature || isUnder18(dob, today)) }
    }

    fun texts(bio: String) = ProfileTexts(
        displayName = displayName.text.toString(),
        customGender = customGender.text.toString(),
        pronounSubject = pronounSubject.text.toString(),
        pronounPossessive = pronounPossessive.text.toString(),
        bio = bio,
        website = website.text.toString(),
        bluesky = bluesky.text.toString(),
        fediverse = fediverse.text.toString(),
        tumblr = tumblr.text.toString(),
        twitter = twitter.text.toString(),
        github = github.text.toString(),
        discord = discord.text.toString(),
    )

    fun save(bio: String, bioLength: Int) {
        (val profile, val choices, val saving) = _state.value
        val tooLong = aboutTooLong(bioLength)

        if (profile == null || saving) {
            return
        }

        if (tooLong != null) {
            _state.update { it.copy(outcome = Outcome(tooLong, failed = true)) }
            return
        }

        _state.update { it.copy(saving = true, outcome = null) }

        viewModelScope.launch {
            val error = account.saveProfile(profileSave(profile, choices, texts(bio))).exceptionOrNull()

            _state.update {
                it.copy(
                    saving = false,
                    outcome = if (error == null) Outcome(words(R.string.saved)) else Outcome(formProblem(error, words(R.string.account_profile_not_saved)), failed = true),
                )
            }

            if (error == null) {
                account.ownProfile().onSuccess { fresh -> _state.update { it.copy(profile = fresh) } }
            }
        }
    }

    fun setFocus(focus: Float) {
        _state.update { it.copy(focus = focus, pictureOutcome = null) }
    }

    fun saveFocus() {
        (val profile, val pictureBusy, val focus) = _state.value

        if (profile == null || pictureBusy) {
            return
        }

        changePicture { account.saveProfile(withBannerFocus(profile, focus)) }
    }

    fun changeAvatar(address: Uri) {
        upload(address) { account.changeAvatar(it).map { } }
    }

    fun changeBanner(address: Uri) {
        upload(address) { account.changeBanner(it).map { } }
    }

    private fun upload(address: Uri, send: suspend (Picture) -> Result<Unit>) {
        val picture = pictures.describe(address)
        val refusal = tooLarge(picture, site.info.value?.maxImageSize ?: 0)

        if (refusal != null) {
            _state.update { it.copy(pictureOutcome = Outcome(refusal, failed = true)) }
            return
        }

        if (!_state.value.pictureBusy) {
            changePicture { send(picture) }
        }
    }

    private fun changePicture(change: suspend () -> Result<Unit>) {
        _state.update { it.copy(pictureBusy = true, pictureOutcome = null) }

        viewModelScope.launch {
            val error = change().exceptionOrNull()

            _state.update {
                it.copy(
                    pictureBusy = false,
                    pictureOutcome = if (error == null) Outcome(words(R.string.saved)) else Outcome(formProblem(error, words(R.string.account_picture_not_saved)), failed = true),
                )
            }

            if (error == null) {
                account.ownProfile().onSuccess { fresh ->
                    _state.update { it.copy(profile = it.profile?.copy(avatarUrl = fresh.avatarUrl, bannerUrl = fresh.bannerUrl, bannerPosition = fresh.bannerPosition)) }
                }
            }
        }
    }
}
