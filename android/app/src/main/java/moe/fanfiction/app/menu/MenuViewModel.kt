package moe.fanfiction.app.menu

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.settings.FULL_CARDS
import moe.fanfiction.app.settings.SettingsRepository
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.world.WorldRepository

const val MATCH_PHONE = "system"

val colourChoices = listOf(Choice(MATCH_PHONE, "Match phone"), Choice("light", "Light"), Choice("dark", "Dark"))

@HiltViewModel
class MenuViewModel @Inject constructor(
    account: AccountRepository,
    private val settings: SettingsRepository,
    private val world: WorldRepository,
) : ViewModel() {
    private val _problem = MutableStateFlow<Throwable?>(null)
    private val _newAnnouncement = MutableStateFlow(false)

    val reader: StateFlow<Account> = account.reader
    val problem: StateFlow<Throwable?> = _problem
    val newAnnouncement: StateFlow<Boolean> = _newAnnouncement
    val colours: StateFlow<String> = settings.settings
        .map { it.colourScheme.ifEmpty { MATCH_PHONE } }
        .stateIn(viewModelScope, SharingStarted.Eagerly, MATCH_PHONE)

    val cards: StateFlow<String> = settings.settings
        .map { it.listView.ifEmpty { FULL_CARDS } }
        .stateIn(viewModelScope, SharingStarted.Eagerly, FULL_CARDS)

    fun shown() {
        viewModelScope.launch {
            world.hasNewAnnouncement().onSuccess { _newAnnouncement.value = it }
        }
    }

    fun chooseColours(scheme: String) {
        save(SettingsDto(colourScheme = scheme))
    }

    fun chooseCards(cards: String) {
        save(SettingsDto(listView = cards))
    }

    private fun save(changed: SettingsDto) {
        _problem.value = null
        viewModelScope.launch {
            settings.change(changed).onFailure { _problem.value = it }
        }
    }
}
