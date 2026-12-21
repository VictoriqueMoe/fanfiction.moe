package moe.fanfiction.app.account

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.destinationOf
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FolderTabs
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.StatusBarCover

enum class AccountTab(val address: String, @StringRes val label: Int) {
    Profile("", R.string.account_tab_profile),
    SignIn("sign-in", R.string.account_tab_sign_in),
    Data("data", R.string.account_tab_data),
}

@HiltViewModel
class AccountViewModel @Inject constructor(account: AccountRepository) : ViewModel() {
    val reader: StateFlow<Account> = account.reader
    val deleted: SharedFlow<Unit> = account.deleted
}

@Composable
fun AccountScreen(
    first: AccountTab,
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onHome: () -> Unit,
    model: AccountViewModel = hiltViewModel(),
) {
    val reader by model.reader.collectAsStateWithLifecycle()
    var tab by rememberSaveable { mutableStateOf(first) }
    var wasMember by rememberSaveable { mutableStateOf(false) }
    val member = (reader as? Account.Member)?.user
    val page = rememberScrollState()
    val tabs = rememberSaveableStateHolder()

    LaunchedEffect(reader) {
        if (reader is Account.Member) {
            wasMember = true
        }
    }

    LaunchedEffect(Unit) {
        model.deleted.collect { onHome() }
    }

    Box(Modifier.fillMaxSize()) {
        Column(Modifier.fillMaxSize().imePadding().verticalScroll(page)) {
            PageHead(
                title = stringResource(R.string.account_your_account),
                fill = Site.colours.butter,
                onBack = onBack,
                crumb = member?.let { stringResource(R.string.account_logged_in_as, it.username) }.orEmpty(),
            ) {
                if (member != null) {
                    SiteButton(stringResource(R.string.account_see_your_profile), { onOpen(Destination.Profile(member.username)) }, primary = false)
                }
            }

            if (member == null) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(
                        stringResource(
                            when {
                                reader == Account.Unknown -> R.string.account_checking_login
                                wasMember -> R.string.account_logged_out_kept
                                else -> R.string.account_log_in_to_change
                            },
                        ),
                    )
                    if (reader == Account.Guest) {
                        SiteButton(stringResource(R.string.log_in), onLogIn)
                    }
                }
                return@Column
            }

            FolderTabs(AccountTab.entries.map { Choice(it, stringResource(it.label)) }, tab, { tab = it }, Modifier.padding(top = 12.dp))
            Column(
                verticalArrangement = Arrangement.spacedBy(20.dp),
                modifier = Modifier.navigationBarsPadding().padding(start = 16.dp, end = 16.dp, top = 16.dp, bottom = 28.dp),
            ) {
                AccountNotices()
                tabs.SaveableStateProvider(tab) {
                    when (tab) {
                        AccountTab.Profile -> ProfileSettings(onLogIn)
                        AccountTab.SignIn -> SignInSettings(onLogIn)
                        AccountTab.Data -> DataSettings(onRestore = { onOpen(destinationOf("/stories/import")) })
                    }
                }
            }
        }
        StatusBarCover(page, Site.colours.page)
    }
}
