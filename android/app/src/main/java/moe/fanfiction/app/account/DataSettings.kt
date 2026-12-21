package moe.fanfiction.app.account

import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.clearText
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import java.time.LocalDate
import java.time.ZoneOffset
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.offline.FileSaver
import moe.fanfiction.app.offline.backupName
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private const val ZIP = "application/zip"

data class DataState(
    val backingUp: Boolean = false,
    val deleting: Boolean = false,
    val deleteProblem: Words? = null,
    val busy: Boolean = false,
)

private data class Deleting(val asking: Boolean = false, val problem: Words? = null, val busy: Boolean = false)

@HiltViewModel
class DataSettingsViewModel @Inject constructor(
    private val account: AccountRepository,
    private val site: SiteRepository,
    saver: FileSaver,
) : ViewModel() {
    private val deleting = MutableStateFlow(Deleting())

    val password = TextFieldState()

    val state: StateFlow<DataState> = combine(saver.saving, deleting) { saving, (val asking, val problem, val busy) ->
        DataState(BACKUP_KEY in saving, asking, problem, busy)
    }.stateIn(viewModelScope, SharingStarted.Eagerly, DataState())

    fun backupName(): String = backupName(site.info.value?.siteName.orEmpty(), LocalDate.now(ZoneOffset.UTC))

    fun saveBackup(target: Uri) {
        account.saveBackup(target)
    }

    fun askToDelete(asking: Boolean) {
        password.clearText()
        deleting.update { it.copy(asking = asking, problem = null) }
    }

    fun delete() {
        val typed = password.text.toString()

        if (deleting.value.busy || typed.isEmpty()) {
            return
        }

        deleting.update { it.copy(busy = true, problem = null) }

        viewModelScope.launch {
            val error = account.deleteAccount(typed).exceptionOrNull()

            password.clearText()
            deleting.update { it.copy(busy = false, problem = error?.let { failed -> formProblem(failed, words(R.string.account_not_deleted)) }) }
        }
    }
}

@Composable
fun DataSettings(onRestore: () -> Unit, model: DataSettingsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val backingUp, val deleting, val deleteProblem, val busy) = state
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument(ZIP)) { target -> target?.let(model::saveBackup) }

    Column(verticalArrangement = Arrangement.spacedBy(26.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            SectionTitle(stringResource(R.string.account_your_backup))
            Text(stringResource(R.string.account_backup_about))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SiteButton(
                    text = stringResource(if (backingUp) R.string.account_saving_backup else R.string.account_download_backup),
                    onClick = { picker.launch(model.backupName()) },
                    enabled = !backingUp,
                )
                SiteButton(stringResource(R.string.account_restore_backup), onRestore, primary = false)
            }
        }
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            SectionTitle(stringResource(R.string.account_delete_your_account))
            Text(stringResource(R.string.account_delete_about))
            if (!deleting) {
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    SiteButton(stringResource(R.string.account_download_backup_first), { picker.launch(model.backupName()) }, primary = false, enabled = !backingUp)
                    SiteButton(stringResource(R.string.account_delete_my_account), { model.askToDelete(true) }, primary = false)
                }
                return@Column
            }

            Text(stringResource(R.string.account_delete_question), color = Site.colours.danger)
            SiteField(
                label = stringResource(R.string.account_your_password),
                state = model.password,
                problem = deleteProblem?.let { textOf(it) },
                secret = true,
                fills = ContentType.Password,
                keyboard = KeyboardOptions(keyboardType = KeyboardType.Password),
            )
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SiteButton(stringResource(R.string.account_keep_my_account), { model.askToDelete(false) })
                SiteButton(stringResource(R.string.account_delete_everything), model::delete, primary = false, enabled = !busy && model.password.text.isNotEmpty())
            }
        }
    }
}
