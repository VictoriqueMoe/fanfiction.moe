package moe.fanfiction.app.account

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.maxLengthReject
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.material3.rememberSliderState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.BiasAlignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil3.compose.AsyncImage
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset
import kotlin.math.roundToInt
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.editor.rememberEditor
import moe.fanfiction.app.net.dto.ProfileDto
import moe.fanfiction.app.people.BANNER_SHAPE
import moe.fanfiction.app.people.bornLine
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SitePickSeveral
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.pictureAddress
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val DEVICE_LANGUAGE = ""

@Composable
fun SectionTitle(text: String) {
    Text(text, style = SiteText.heading, modifier = Modifier.semantics { heading() })
}

@Composable
fun OutcomeLine(outcome: Outcome?) {
    if (outcome != null) {
        Text(
            text = textOf(outcome.text),
            color = if (outcome.failed) Site.colours.danger else Site.colours.ink,
            modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
        )
    }
}

@Composable
fun ProfileSettings(onLogIn: () -> Unit, model: ProfileSettingsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val profile, val loadProblem) = state

    if (profile == null) {
        if (loadProblem == null) {
            Text(stringResource(R.string.loading), color = Site.colours.muted)
        } else {
            ProblemView(loadProblem, model::load, onLogIn)
        }
        return
    }

    Column(verticalArrangement = Arrangement.spacedBy(26.dp)) {
        ProfileForm(profile, state, model)
        Pictures(profile, state, model)
    }
}

@Composable
private fun ProfileForm(profile: ProfileDto, state: ProfileSettingsState, model: ProfileSettingsViewModel) {
    (val loaded = about, val choices, val languages, val languagesProblem, val saving, val outcome) = state
    val nameLocked = profile.private?.displayNameLocked == true
    val about = rememberEditor(loaded)
    val focus = LocalFocusManager.current
    val languageChoices = languages.map { (val code, val name) -> Choice(code, name) }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.account_your_profile))
        SiteField(
            label = stringResource(R.string.account_display_name),
            state = model.displayName,
            limit = InputTransformation.maxLengthReject(DISPLAY_NAME_LENGTH),
            enabled = !nameLocked,
        )
        Hint(stringResource(if (nameLocked) R.string.account_display_name_locked else R.string.account_display_name_hint))
        SitePickOne(
            label = stringResource(R.string.account_gender),
            choices = genderChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = choices.gender,
            onChoose = { model.choose { copy(gender = it) } },
        )
        if (choices.gender == CUSTOM) {
            SiteField(stringResource(R.string.account_your_gender), model.customGender, limit = InputTransformation.maxLengthReject(GENDER_LENGTH))
        }
        DateOfBirth(choices.dob, model::setDob)
        SiteCheckbox(stringResource(R.string.account_dob_public), choices.dobPublic, { model.choose { copy(dobPublic = it) } })
        SiteCheckbox(
            label = stringResource(R.string.account_custom_pronouns),
            checked = choices.customPronouns,
            onChange = { model.choose { copy(customPronouns = it) } },
            hint = textOf(pronounHint(choices, model.texts(""))),
        )
        if (choices.customPronouns) {
            SiteField(stringResource(R.string.account_pronoun), model.pronounSubject, limit = InputTransformation.maxLengthReject(PRONOUN_LENGTH))
            Hint(stringResource(R.string.account_pronoun_hint))
            SiteField(stringResource(R.string.account_possessive), model.pronounPossessive, limit = InputTransformation.maxLengthReject(PRONOUN_LENGTH))
            Hint(stringResource(R.string.account_possessive_hint))
        }
        TextEditor(
            label = stringResource(R.string.account_about_you),
            editor = about,
            hint = stringResource(R.string.account_about_hint),
            below = { Hint(stringResource(R.string.account_about_length, about.draft.text.length, ABOUT_LENGTH)) },
        )
        SiteField(stringResource(R.string.account_website), model.website, keyboard = KeyboardOptions(keyboardType = KeyboardType.Uri))
        Hint(stringResource(R.string.account_website_hint))
        SiteField(stringResource(R.string.account_bluesky), model.bluesky)
        SiteField(stringResource(R.string.account_fediverse), model.fediverse)
        Hint(stringResource(R.string.account_fediverse_hint))
        SiteField(stringResource(R.string.account_tumblr), model.tumblr)
        SiteField(stringResource(R.string.account_x), model.twitter)
        SiteField(stringResource(R.string.account_github), model.github)
        SiteField(stringResource(R.string.account_discord), model.discord)

        SectionTitle(stringResource(R.string.account_who_may_write))
        Hint(stringResource(R.string.account_who_may_write_hint))
        for ([value, label] in letterChoices) {
            SiteRadio(stringResource(label), choices.dmsFrom == value, { model.choose { copy(dmsFrom = value) } })
        }

        SectionTitle(stringResource(R.string.account_email))
        SiteCheckbox(stringResource(R.string.account_email_public), choices.emailPublic, { model.choose { copy(emailPublic = it) } })
        SiteCheckbox(stringResource(R.string.account_email_notifications), choices.emailNotifications, { model.choose { copy(emailNotifications = it) } })

        SectionTitle(stringResource(R.string.account_what_you_see))
        SiteCheckbox(
            label = stringResource(R.string.account_hide_mature),
            checked = choices.hideMature,
            onChange = { model.choose { copy(hideMature = it) } },
            hint = stringResource(R.string.account_hide_mature_hint),
        )
        if (languagesProblem != null) {
            Text(textOf(formProblem(languagesProblem, words(R.string.account_languages_not_loaded))), color = Site.colours.danger)
            SiteButton(stringResource(R.string.try_again), model::loadLanguages, primary = false, small = true)
        } else {
            SitePickOne(
                label = stringResource(R.string.account_default_language),
                choices = listOf(Choice(DEVICE_LANGUAGE, stringResource(R.string.account_phone_language))) + languageChoices,
                chosen = choices.defaultLanguage,
                onChoose = { model.choose { copy(defaultLanguage = it) } },
            )
            Hint(stringResource(R.string.account_default_language_hint))
            SitePickSeveral(
                label = stringResource(R.string.account_only_show_stories_in),
                choices = languageChoices,
                chosen = choices.storyLanguages,
                most = languageChoices.size,
                none = stringResource(R.string.account_every_language),
                onChoose = { model.choose { copy(storyLanguages = it) } },
            )
            Hint(stringResource(if (choices.storyLanguages.isEmpty()) R.string.account_every_language_hint else R.string.account_other_languages_hidden))
        }

        SectionTitle(stringResource(R.string.account_your_stories))
        SiteCheckbox(
            label = stringResource(R.string.account_allow_kudos),
            checked = choices.allowKudos,
            onChange = { model.choose { copy(allowKudos = it) } },
            hint = stringResource(R.string.account_allow_kudos_hint),
        )
        SitePickOne(
            label = stringResource(R.string.account_open_profile_on),
            choices = profileTabChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = choices.defaultProfileTab,
            onChoose = { model.choose { copy(defaultProfileTab = it) } },
        )
        Hint(stringResource(R.string.account_open_profile_on_hint))

        OutcomeLine(outcome)
        SiteButton(
            text = stringResource(R.string.account_save_your_profile),
            onClick = {
                focus.clearFocus()
                model.save(about.html, about.draft.text.length)
            },
            modifier = Modifier.fillMaxWidth(),
            enabled = !saving && model.displayName.text.isNotBlank(),
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun DateOfBirth(dob: String, onChange: (String) -> Unit) {
    var picking by rememberSaveable { mutableStateOf(false) }
    val today = LocalDate.now(ZoneOffset.UTC)

    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(stringResource(R.string.account_date_of_birth), style = SiteText.small)
        Text(if (dob.isEmpty()) stringResource(R.string.account_dob_not_given) else textOf(bornLine(dob, today)))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(stringResource(if (dob.isEmpty()) R.string.account_choose_date else R.string.account_change_date), { picking = true }, primary = false, small = true)
            if (dob.isNotEmpty()) {
                SiteButton(stringResource(R.string.account_clear_date), { onChange("") }, primary = false, small = true)
            }
        }
        Hint(stringResource(R.string.account_dob_hint))
    }

    if (picking) {
        val start = dateOf(dob)?.atStartOfDay(ZoneOffset.UTC)?.toInstant()?.toEpochMilli()
        val picker = rememberDatePickerState(initialSelectedDateMillis = start)

        DatePickerDialog(
            onDismissRequest = { picking = false },
            confirmButton = {
                SiteButton(stringResource(R.string.account_use_this_date), {
                    picker.selectedDateMillis?.let { onChange(Instant.ofEpochMilli(it).atZone(ZoneOffset.UTC).toLocalDate().toString()) }
                    picking = false
                })
            },
            dismissButton = { SiteButton(stringResource(R.string.cancel), { picking = false }, primary = false) },
        ) {
            DatePicker(picker)
        }
    }
}

@Composable
private fun Pictures(profile: ProfileDto, state: ProfileSettingsState, model: ProfileSettingsViewModel) {
    (val avatarUrl, val bannerUrl, val bannerPosition) = profile
    (val pictureBusy, val pictureOutcome, val focus) = state
    val images = PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)
    val avatarPicker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { picked -> picked?.let(model::changeAvatar) }
    val bannerPicker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { picked -> picked?.let(model::changeBanner) }
    val slider = rememberSliderState(value = focus, trackRange = 0f..100f)
    val focusLabel = stringResource(R.string.account_banner_focus)

    LaunchedEffect(focus) {
        if (slider.value != focus) {
            slider.value = focus
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.account_picture_and_banner))
        if (avatarUrl.isNullOrEmpty()) {
            Text(stringResource(R.string.account_no_picture))
        } else {
            Portrait(avatarUrl, profile.displayName, 110.dp)
        }
        SiteButton(
            text = stringResource(if (avatarUrl.isNullOrEmpty()) R.string.account_add_picture else R.string.account_change_picture),
            onClick = { avatarPicker.launch(images) },
            primary = false,
            enabled = !pictureBusy,
        )
        if (bannerUrl.isNotEmpty()) {
            AsyncImage(
                model = pictureAddress(bannerUrl),
                contentDescription = null,
                contentScale = ContentScale.Crop,
                alignment = BiasAlignment(0f, focus / 50f - 1f),
                modifier = Modifier.fillMaxWidth().aspectRatio(BANNER_SHAPE),
            )
            Text(focusLabel, style = SiteText.small)
            Slider(
                state = slider,
                onValueChange = {
                    val whole = it.roundToInt().toFloat()

                    slider.value = whole
                    model.setFocus(whole)
                },
                colors = SliderDefaults.colors(thumbColor = Site.colours.accent, activeTrackColor = Site.colours.accent, inactiveTrackColor = Site.colours.rule),
                modifier = Modifier.semantics { contentDescription = focusLabel },
            )
            Hint(stringResource(R.string.account_banner_focus_hint))
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(
                text = stringResource(if (bannerUrl.isEmpty()) R.string.account_add_banner else R.string.account_change_banner),
                onClick = { bannerPicker.launch(images) },
                primary = false,
                enabled = !pictureBusy,
            )
            if (bannerUrl.isNotEmpty()) {
                SiteButton(stringResource(R.string.account_save_focus), model::saveFocus, primary = false, enabled = !pictureBusy && focus != bannerPosition)
            }
        }
        OutcomeLine(pictureOutcome)
    }
}
