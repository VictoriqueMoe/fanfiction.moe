package moe.fanfiction.app.staff

import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import coil3.compose.AsyncImage
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.editor.fitting
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pictureAddress
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.FormField

private const val BUILT_IN_IMAGE = "/Featherine.jpg"
private const val JPEG = "image/jpeg"
private val numbers = KeyboardOptions(keyboardType = KeyboardType.Number)
private val secrets = KeyboardOptions(keyboardType = KeyboardType.Password, autoCorrectEnabled = false)

data class SiteSettingsState(
    val saved: Map<String, String>? = null,
    val draft: Map<String, String> = emptyMap(),
    val problem: Throwable? = null,
    val loads: Int = 0,
    val busy: Boolean = false,
    val uploading: Boolean = false,
    val note: Words? = null,
    val saveProblem: Words? = null,
    val imageProblem: Words? = null,
    val emailing: Boolean = false,
    val emailNote: Words? = null,
    val emailProblem: Words? = null,
)

@HiltViewModel
class SiteSettingsViewModel @Inject constructor(
    private val staff: StaffRepository,
    private val site: SiteRepository,
    private val pictures: PictureFiles,
) : ViewModel() {
    private val _state = MutableStateFlow(SiteSettingsState())
    private var sent: Map<String, String>? = null

    val state: StateFlow<SiteSettingsState> = _state

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }
        viewModelScope.launch {
            val answer = staff.settings()
            val before = sent

            sent = null
            answer
                .onSuccess { settings ->
                    _state.update {
                        val typedSince = if (before == null) emptyMap() else it.draft.filter { [key, value] -> before[key] != value }

                        it.copy(saved = settings, draft = settings + typedSince, loads = it.loads + 1)
                    }
                }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }

    fun set(key: String, value: String) {
        _state.update { it.copy(draft = it.draft + (key to value), note = null, saveProblem = null) }
    }

    fun save() {
        (val saved, val draft, val busy) = _state.value
        val changed = changedSettings(saved.orEmpty(), draft)

        if (busy || changed.isEmpty() || missingNumbers(draft).isNotEmpty()) {
            return
        }

        _state.update { it.copy(busy = true, note = null, saveProblem = null) }
        viewModelScope.launch {
            staff.saveSettings(changed)
                .onSuccess {
                    _state.update { it.copy(busy = false, note = words(R.string.staff_site_settings_saved), saved = it.saved.orEmpty() + changed) }
                    sent = draft
                    load()
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, saveProblem = formProblem(problem, words(R.string.staff_site_settings_not_saved))) } }
        }
    }

    fun uploadImage(key: String, address: Uri) {
        val largest = site.info.value?.maxImageSize?.takeIf { it > 0 } ?: Long.MAX_VALUE
        (val pictures, val refusals) = fitting(emptyList(), listOf(pictures.describe(address)), most = 1, largest = largest)
        val picture = pictures.firstOrNull()

        if (picture == null || _state.value.uploading) {
            _state.update { it.copy(imageProblem = refusals.firstOrNull()) }
            return
        }

        _state.update { it.copy(uploading = true, imageProblem = null) }
        viewModelScope.launch {
            staff.previewImage(picture)
                .onSuccess { url ->
                    _state.update { it.copy(uploading = false) }
                    set(key, url)
                }
                .onFailure { problem -> _state.update { it.copy(uploading = false, imageProblem = formProblem(problem, words(R.string.staff_site_image_not_uploaded))) } }
        }
    }

    fun testEmail() {
        if (_state.value.emailing) {
            return
        }

        _state.update { it.copy(emailing = true, emailNote = null, emailProblem = null) }
        viewModelScope.launch {
            staff.testEmail()
                .onSuccess { _state.update { it.copy(emailing = false, emailNote = words(R.string.staff_site_test_email_sent)) } }
                .onFailure { problem ->
                    _state.update { it.copy(emailing = false, emailProblem = formProblem(problem, words(R.string.staff_site_test_email_not_sent))) }
                }
        }
    }
}

@Composable
fun SiteSettingsScreen(onBack: () -> Unit, onLogIn: () -> Unit, model: SiteSettingsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val saved, val draft, val problem, val busy, val note, val saveProblem) = state
    val page = rememberScrollState()
    val changes = changedSettings(saved.orEmpty(), draft).size
    val missing = missingNumbers(draft)

    Column(Modifier.fillMaxSize().imePadding()) {
        Box(Modifier.weight(1f)) {
            Column(Modifier.fillMaxSize().verticalScroll(page)) {
                PageHead(stringResource(R.string.staff_site_settings), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
                Column(Modifier.padding(horizontal = 16.dp, vertical = 14.dp), verticalArrangement = Arrangement.spacedBy(26.dp)) {
                    when {
                        problem != null && saved == null -> ProblemView(problem, model::load, onLogIn)
                        saved == null -> Text(stringResource(R.string.staff_site_loading_settings), color = Site.colours.muted)
                        else -> for (section in settingSections) {
                            Section(section, state, model)
                        }
                    }
                }
            }
            StatusBarCover(page, Site.colours.page)
        }
        if (saved != null) {
            Column(
                verticalArrangement = Arrangement.spacedBy(8.dp),
                modifier = Modifier
                    .fillMaxWidth()
                    .background(Site.colours.paper)
                    .dashedLine(Site.colours.rule)
                    .navigationBarsPadding()
                    .padding(horizontal = 16.dp, vertical = 10.dp),
            ) {
                Text(textOf(note ?: unsavedWords(changes)))
                for (words in missing) {
                    Text(textOf(words), color = Site.colours.danger)
                }
                if (saveProblem != null) {
                    Text(textOf(saveProblem), color = Site.colours.danger)
                }
                SiteButton(if (busy) stringResource(R.string.saving) else textOf(saveWords(changes)), model::save, enabled = !busy && changes > 0 && missing.isEmpty())
            }
        }
    }
}

@Composable
private fun Section(section: SettingSection, state: SiteSettingsState, model: SiteSettingsViewModel) {
    (val title, val about, val fields) = section
    (val draft, val emailing, val emailNote, val emailProblem) = state

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(title))
        Hint(stringResource(about))
        for (field in fields.filter { isShown(it, draft) }) {
            key(field.key) {
                Field(field, state, model)
            }
        }
        if (title == R.string.staff_site_section_email) {
            SiteButton(stringResource(if (emailing) R.string.sending else R.string.staff_site_send_test_email), model::testEmail, primary = false, enabled = !emailing)
            if (emailNote != null) {
                Text(textOf(emailNote))
            }
            if (emailProblem != null) {
                Text(textOf(emailProblem), color = Site.colours.danger)
            }
        }
    }
}

@Composable
private fun Field(field: SettingField, state: SiteSettingsState, model: SiteSettingsViewModel) {
    (val key, val label, val kind, val hint, val options) = field
    val value = state.draft[key].orEmpty()
    val name = stringResource(label)

    when (kind) {
        SettingKind.Tick -> SiteCheckbox(name, value == "true", { on -> model.set(key, "$on") }, hint = hint?.let { stringResource(it) })
        SettingKind.Pick -> {
            SitePickOne(name, options.map { [choice, text] -> Choice(choice, stringResource(text)) }, value, { chosen -> model.set(key, chosen) })
            Words(hint)
        }
        SettingKind.Megabytes -> {
            FormField(name, bytesToMegabytes(value), { typed -> model.set(key, megabytesToBytes(typed)) }, restored = state.loads, keyboard = numbers)
            Words(hint)
        }
        SettingKind.Secret -> {
            FormField(name, value, { typed -> model.set(key, typed) }, restored = state.loads, secret = true, keyboard = secrets)
            Words(if (value == SECRET_MASK) R.string.staff_site_secret_saved else hint)
        }
        SettingKind.Image -> ImageField(field, state, model)
        SettingKind.Limit -> LimitField(field, state, model)
        SettingKind.Number -> {
            FormField(name, value, { typed -> model.set(key, typed) }, restored = state.loads, keyboard = numbers)
            Words(hint)
        }
        else -> {
            FormField(name, value, { typed -> model.set(key, typed) }, restored = state.loads, lines = kind == SettingKind.Area)
            Words(hint)
        }
    }
}

@Composable
private fun Words(@StringRes hint: Int?) {
    if (hint != null) {
        Hint(stringResource(hint))
    }
}

@Composable
private fun LimitField(field: SettingField, state: SiteSettingsState, model: SiteSettingsViewModel) {
    (val key, val label, val hint) = field
    val value = state.draft[key].orEmpty()
    val name = stringResource(label)
    val on = value != LIMIT_OFF
    var last by rememberSaveable(key, state.loads) { mutableStateOf(if (on) value else "") }

    if (on) {
        FormField(name, value, { typed ->
            last = typed
            model.set(key, typed)
        }, restored = state.loads, keyboard = numbers)
    } else {
        Text(stringResource(R.string.staff_site_limit_off, name))
    }
    Words(hint)
    SiteCheckbox(stringResource(R.string.staff_site_limit_on, name), on, { ticked -> model.set(key, if (ticked) last else LIMIT_OFF) })
}

@Composable
private fun ImageField(field: SettingField, state: SiteSettingsState, model: SiteSettingsViewModel) {
    (val key, val label, val hint) = field
    (val uploading, val imageProblem) = state
    val value = state.draft[key].orEmpty()
    val name = stringResource(label)
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { picked ->
        if (picked != null) {
            model.uploadImage(key, picked)
        }
    }

    Text(name)
    AsyncImage(
        model = pictureAddress(value.ifEmpty { BUILT_IN_IMAGE }),
        contentDescription = name,
        contentScale = ContentScale.Fit,
        modifier = Modifier.size(160.dp),
    )
    Words(hint)
    if (imageProblem != null) {
        Text(textOf(imageProblem), color = Site.colours.danger)
    }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(stringResource(if (uploading) R.string.staff_site_uploading else R.string.staff_site_upload_image), { picker.launch(JPEG) }, primary = false, enabled = !uploading)
        if (value.isNotEmpty()) {
            SiteButton(stringResource(R.string.staff_site_use_built_in_image), { model.set(key, "") }, primary = false)
        }
    }
}
