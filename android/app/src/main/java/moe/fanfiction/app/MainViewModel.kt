package moe.fanfiction.app

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.LastMember
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.inbox.InboxRepository
import moe.fanfiction.app.letters.LettersRepository
import moe.fanfiction.app.net.LiveConnection
import moe.fanfiction.app.offline.DownloadRepository
import moe.fanfiction.app.offline.FileSaver
import moe.fanfiction.app.offline.ReadingPlaces
import moe.fanfiction.app.push.PushRegistration
import moe.fanfiction.app.settings.SHORT_CARDS
import moe.fanfiction.app.settings.SettingsRepository
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.update.UpdateNeed
import moe.fanfiction.app.update.updateNeed

@HiltViewModel
class MainViewModel @Inject constructor(
    private val account: AccountRepository,
    private val site: SiteRepository,
    private val stories: StoryRepository,
    private val live: LiveConnection,
    private val push: PushRegistration,
    private val inbox: InboxRepository,
    val visits: SiteVisits,
    val downloads: DownloadRepository,
    val saver: FileSaver,
    private val letters: LettersRepository,
    private val places: ReadingPlaces,
    private val lastMember: LastMember,
    settings: SettingsRepository,
) : ViewModel() {
    private val _tapped = MutableStateFlow<String?>(null)
    private val _loginUnchecked = MutableStateFlow(false)
    private val _unopened = MutableStateFlow<Words?>(null)

    val reader: StateFlow<Account> = account.reader
    val loginUnchecked: StateFlow<Boolean> = _loginUnchecked
    val unopened: StateFlow<Words?> = _unopened
    val unread: StateFlow<Int> = inbox.unread
    val tapped: StateFlow<String?> = _tapped
    val colourScheme: StateFlow<String> = settings.settings
        .map { it.colourScheme }
        .stateIn(viewModelScope, SharingStarted.Eagerly, "")
    val shortCards: StateFlow<Boolean> = settings.settings
        .map { it.listView == SHORT_CARDS }
        .stateIn(viewModelScope, SharingStarted.Eagerly, false)
    val update: StateFlow<UpdateNeed> = site.info
        .map { updateNeed(BuildConfig.VERSION_NAME, it) }
        .stateIn(viewModelScope, SharingStarted.Eagerly, UpdateNeed.None)
    val downloaded: StateFlow<Set<String>> = downloads.all
        .map { kept -> kept.map { it.story.id }.toSet() }
        .stateIn(viewModelScope, SharingStarted.Eagerly, emptySet())
    val downloadUrl: String
        get() = site.info.value?.appDownloadUrl.orEmpty()

    init {
        viewModelScope.launch {
            site.refresh()
            _loginUnchecked.value = account.known().isFailure
        }
        viewModelScope.launch {
            downloads.tidy()
            account.reader.collect { reader ->
                lastMember.keep(reader)

                if (reader is Account.Guest) {
                    downloads.removeMembersOnly()
                    downloads.removeWritersOwn()
                }

                if (reader is Account.Member) {
                    places.send()
                }
            }
        }
    }

    fun checkLogin() {
        _loginUnchecked.value = false
        viewModelScope.launch {
            _loginUnchecked.value = account.known().isFailure
        }
    }

    suspend fun stayLive() {
        coroutineScope {
            launch {
                if (account.reader.value != Account.Unknown) {
                    account.refresh()
                }
            }

            account.memberId.collectLatest { memberId ->
                if (memberId == null) {
                    letters.forget()
                    return@collectLatest
                }

                coroutineScope {
                    launch { letters.watch(memberId) }
                    inbox.refreshUnread()
                    live.stayConnected()
                }
            }
        }
    }

    fun registerPhone() {
        viewModelScope.launch { push.register() }
    }

    fun logOut() {
        viewModelScope.launch {
            push.forget()
            account.logout()
            inbox.setUnread(0)
        }
    }

    fun notificationTapped(path: String, notificationId: Long) {
        if (!path.startsWith("/") || path.startsWith("//")) {
            return
        }

        _tapped.value = path
        viewModelScope.launch {
            inbox.markRead(notificationId)
            inbox.refreshUnread()
        }
    }

    fun linkOpened(path: String) {
        if (opensInApp(path)) {
            _tapped.value = path
        }
    }

    fun tapHandled() {
        _tapped.value = null
    }

    suspend fun chapterOf(link: Destination.ChapterLink): Destination? =
        stories.chapterRef(link.chapterId).fold(
            onSuccess = { Destination.Chapter(it.storyId, it.chapterNumber) },
            onFailure = { problem ->
                _unopened.value = formProblem(problem, words(R.string.app_chapter_not_opened))
                null
            },
        )

    fun unopenedSeen() {
        _unopened.value = null
    }
}
