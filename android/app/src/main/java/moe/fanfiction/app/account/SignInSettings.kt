package moe.fanfiction.app.account

import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Context
import android.os.Build
import android.os.PersistableBundle
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.google.zxing.WriterException
import com.google.zxing.qrcode.decoder.ErrorCorrectionLevel
import com.google.zxing.qrcode.encoder.ByteMatrix
import com.google.zxing.qrcode.encoder.Encoder
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val QUIET = 4

@Composable
fun SignInSettings(onLogIn: () -> Unit, model: SignInSettingsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()

    Column(verticalArrangement = Arrangement.spacedBy(26.dp)) {
        EmailAddress(state, model)
        Password(state, model)
        TwoFactor(state, model, onLogIn)
    }
}

@Composable
private fun EmailAddress(state: SignInState, model: SignInSettingsViewModel) {
    (val email, val emailProblem, val emailEnabled, val emailBusy, val emailOutcome) = state

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.account_email_address))
        when {
            emailProblem != null -> {
                Text(textOf(formProblem(emailProblem, words(R.string.account_address_not_loaded))), color = Site.colours.danger)
                SiteButton(stringResource(R.string.try_again), model::load, primary = false, small = true)
            }
            email == null -> Text(stringResource(R.string.loading), color = Site.colours.muted)
            email.isEmpty() -> Text(stringResource(R.string.account_no_address))
            else -> Text(stringResource(R.string.account_letters_go_to, email))
        }
        if (!emailEnabled) {
            Text(stringResource(R.string.account_address_cannot_change))
            return@Column
        }
        SiteField(
            label = stringResource(R.string.account_new_address),
            state = model.newEmail,
            fills = ContentType.EmailAddress,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Email),
        )
        SiteField(
            label = stringResource(R.string.account_your_password),
            state = model.emailPassword,
            secret = true,
            fills = ContentType.Password,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
        )
        OutcomeLine(emailOutcome)
        SiteButton(
            text = stringResource(R.string.account_change_address),
            onClick = model::changeEmail,
            primary = false,
            enabled = !emailBusy && model.newEmail.text.isNotBlank() && model.emailPassword.text.isNotEmpty(),
        )
    }
}

@Composable
private fun Password(state: SignInState, model: SignInSettingsViewModel) {
    (val passwordBusy, val passwordOutcome) = state
    val new = model.newPassword.text.toString()
    val again = model.newPasswordAgain.text.toString()
    val differ = again.isNotEmpty() && again != new

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.account_password))
        SiteField(
            label = stringResource(R.string.account_current_password),
            state = model.currentPassword,
            secret = true,
            fills = ContentType.Password,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
        )
        SiteField(
            label = stringResource(R.string.account_new_password),
            state = model.newPassword,
            secret = true,
            fills = ContentType.NewPassword,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
        )
        SiteField(
            label = stringResource(R.string.account_new_password_again),
            state = model.newPasswordAgain,
            problem = if (differ) stringResource(R.string.account_new_passwords_differ) else null,
            secret = true,
            fills = ContentType.NewPassword,
            keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
        )
        OutcomeLine(passwordOutcome)
        SiteButton(
            text = stringResource(R.string.account_change_password),
            onClick = model::changePassword,
            primary = false,
            enabled = !passwordBusy && model.currentPassword.text.isNotEmpty() && new.isNotEmpty() && again == new,
        )
    }
}

@Composable
private fun TwoFactor(state: SignInState, model: SignInSettingsViewModel, onLogIn: () -> Unit) {
    (val siteName, val twoFactorOn, val twoFactorProblem, val step, val stepProblem, val stepBusy) = state

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.account_two_factor))

        if (twoFactorProblem != null) {
            ProblemView(twoFactorProblem, model::load, onLogIn)
            return@Column
        }

        if (twoFactorOn == null) {
            Text(stringResource(R.string.account_checking_two_factor), color = Site.colours.muted)
            return@Column
        }

        when (step) {
            null -> if (twoFactorOn) {
                Text(stringResource(R.string.account_two_factor_on))
                SiteButton(stringResource(R.string.account_turn_off), { model.begin(TwoFactorStep.TurnOff) }, primary = false)
            } else {
                Text(stringResource(R.string.account_two_factor_off))
                SiteButton(stringResource(R.string.account_turn_on), { model.begin(TwoFactorStep.Password) }, primary = false)
            }
            TwoFactorStep.Password -> {
                Text(stringResource(R.string.account_turn_on_two_factor), style = SiteText.body)
                SiteField(
                    label = stringResource(R.string.account_current_password),
                    state = model.stepInput,
                    problem = stepProblem?.let { textOf(it) },
                    secret = true,
                    fills = ContentType.Password,
                    keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
                    onDone = model::submitStep,
                )
                Hint(stringResource(R.string.account_two_factor_password_hint))
                StepButtons(stringResource(R.string.account_continue), stepBusy, model)
            }
            is TwoFactorStep.Code -> AddToAuthenticator(siteName, step, stepProblem?.let { textOf(it) }, stepBusy, model)
            is TwoFactorStep.Codes -> RecoveryCodes(siteName, step.codes, model)
            TwoFactorStep.TurnOff -> {
                Text(stringResource(R.string.account_turn_off_two_factor))
                SiteField(stringResource(R.string.account_code), model.stepInput, problem = stepProblem?.let { textOf(it) }, onDone = model::submitStep)
                Hint(stringResource(R.string.account_code_or_recovery_hint))
                StepButtons(stringResource(R.string.account_turn_off), stepBusy, model)
            }
        }
    }
}

@Composable
private fun StepButtons(go: String, busy: Boolean, model: SignInSettingsViewModel) {
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(go, model::submitStep, enabled = !busy)
        SiteButton(stringResource(R.string.cancel), model::closeStep, primary = false)
    }
}

@Composable
private fun AddToAuthenticator(siteName: String, step: TwoFactorStep.Code, problem: String?, busy: Boolean, model: SignInSettingsViewModel) {
    (val secret, val otpauthUri) = step.setup
    val links = LocalUriHandler.current
    val context = LocalContext.current
    val keyLabel = stringResource(R.string.account_authenticator_key)

    Text(stringResource(R.string.account_add_to_authenticator, siteName))
    Text(stringResource(R.string.account_scan_qr))
    QrCode(otpauthUri)
    SelectionContainer {
        Text(stringResource(R.string.account_key, secret), fontFamily = FontFamily.Monospace)
    }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(stringResource(R.string.account_open_authenticator), { links.openUri(otpauthUri) }, primary = false, small = true)
        SiteButton(stringResource(R.string.account_copy_key), { copySecret(context, keyLabel, secret) }, primary = false, small = true)
    }
    SiteField(
        label = stringResource(R.string.account_code),
        state = model.stepInput,
        problem = problem,
        keyboard = KeyboardOptions(keyboardType = KeyboardType.Number),
        onDone = model::submitStep,
    )
    Hint(stringResource(R.string.account_code_hint))
    StepButtons(stringResource(R.string.account_turn_on), busy, model)
}

@Composable
private fun RecoveryCodes(siteName: String, codes: List<String>, model: SignInSettingsViewModel) {
    val context = LocalContext.current
    val codesLabel = stringResource(R.string.account_recovery_codes)
    val codesText = textOf(recoveryCodesText(siteName, codes))
    var copied by rememberSaveable { mutableStateOf(false) }

    Text(stringResource(R.string.account_save_recovery_codes))
    Text(text = stringResource(R.string.account_recovery_codes_only_time), color = Site.colours.danger)
    Text(stringResource(R.string.account_recovery_codes_about))
    SelectionContainer {
        Column {
            for ([index, code] in codes.withIndex()) {
                Text("${index + 1}. $code", fontFamily = FontFamily.Monospace)
            }
        }
    }
    Text(stringResource(R.string.account_other_devices_logged_out))
    if (copied) {
        Text(stringResource(R.string.account_codes_copied))
    }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(stringResource(R.string.account_copy_codes), {
            copySecret(context, codesLabel, codesText)
            copied = true
        }, primary = false)
        SiteButton(stringResource(R.string.account_saved_my_codes), model::closeStep)
    }
}

fun copySecret(context: Context, label: String, text: String) {
    val clip = ClipData.newPlainText(label, text)

    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
        clip.description.extras = PersistableBundle().apply { putBoolean(ClipDescription.EXTRA_IS_SENSITIVE, true) }
    }

    context.getSystemService(ClipboardManager::class.java).setPrimaryClip(clip)
}

fun qrOf(text: String): Result<ByteMatrix> = try {
    Result.success(Encoder.encode(text, ErrorCorrectionLevel.M).matrix)
} catch (failure: WriterException) {
    Result.failure(failure)
}

@Composable
private fun QrCode(text: String) {
    val drawn = remember(text) { qrOf(text) }
    val squares = drawn.getOrNull()
    val description = stringResource(R.string.account_qr_description)

    if (squares == null) {
        val reason = drawn.exceptionOrNull()?.message ?: stringResource(R.string.account_qr_library_failed)

        Text(stringResource(R.string.account_qr_not_drawn, reason))
        return
    }

    Canvas(
        Modifier
            .size(220.dp)
            .background(Color.White)
            .clearAndSetSemantics { contentDescription = description },
    ) {
        val side = size.width / (squares.width + QUIET * 2)

        for (y in 0 until squares.height) {
            for (x in 0 until squares.width) {
                if (squares.get(x, y).toInt() == 1) {
                    drawRect(Color.Black, Offset((x + QUIET) * side, (y + QUIET) * side), Size(side + 0.5f, side + 0.5f))
                }
            }
        }
    }
}
