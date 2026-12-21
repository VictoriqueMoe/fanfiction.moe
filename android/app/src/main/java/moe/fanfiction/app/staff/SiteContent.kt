package moe.fanfiction.app.staff

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.maxLengthReject
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.net.dto.BannedGifDto
import moe.fanfiction.app.paging.PagedList
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SiteTextArea
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.rememberField
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.world.WorldRepository
import moe.fanfiction.app.world.markdownHtml
import moe.fanfiction.app.write.WriteRepository

const val ANNOUNCEMENT_TITLE_LENGTH = 200
const val GENRE_LENGTH = 30

private const val CHANNEL = "user"
private val views = listOf(false to R.string.staff_site_view_write, true to R.string.staff_site_view_preview)

data class AnnouncingState(val busy: Boolean = false, val problem: Words? = null, val saveProblem: Words? = null, val saved: Int = 0)

@HiltViewModel
class StaffAnnouncementsViewModel @Inject constructor(private val staff: StaffRepository, world: WorldRepository) : ViewModel() {
    private val _state = MutableStateFlow(AnnouncingState())
    val list = PagedList(viewModelScope, AnnouncementDto::id, world::announcements)

    val state: StateFlow<AnnouncingState> = _state
    val announcements: StateFlow<PagedState<AnnouncementDto>> = list.state

    init {
        list.load()
    }

    private fun act(saving: Boolean, fallback: Words, call: suspend () -> Result<Unit>, done: () -> Unit) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, problem = null, saveProblem = null) }
        viewModelScope.launch {
            call()
                .onSuccess {
                    done()
                    _state.update { it.copy(busy = false, saved = if (saving) it.saved + 1 else it.saved) }
                }
                .onFailure { problem ->
                    val words = formProblem(problem, fallback)

                    _state.update { if (saving) it.copy(busy = false, saveProblem = words) else it.copy(busy = false, problem = words) }
                }
        }
    }

    fun save(id: String?, title: String, body: String) {
        val named = title.trim()

        act(saving = true, words(R.string.staff_site_announcement_not_saved), { staff.saveAnnouncement(id, named, body) }) {
            if (id == null) {
                list.load()
            } else {
                list.change { held -> held.map { if (it.id == id) it.copy(title = named, body = body) else it } }
            }
        }
    }

    fun pin(announcement: AnnouncementDto) {
        act(saving = false, words(R.string.staff_site_announcement_not_pinned), { staff.pinAnnouncement(announcement.id, !announcement.pinned) }, list::load)
    }

    fun delete(id: String) {
        act(saving = false, words(R.string.staff_site_announcement_not_deleted), { staff.deleteAnnouncement(id) }) {
            list.change { held -> held.filter { it.id != id } }
            list.siteListGrew(-1)
        }
    }

    fun forget() {
        _state.update { it.copy(saveProblem = null) }
    }
}

@Composable
fun StaffAnnouncementsScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: StaffAnnouncementsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val announcements by model.announcements.collectAsStateWithLifecycle()
    (val busy, val problem, val saveProblem, val saved) = state
    var writing by rememberSaveable { mutableStateOf(false) }
    var editing by rememberSaveable { mutableStateOf<String?>(null) }
    var deleting by remember { mutableStateOf<AnnouncementDto?>(null) }
    val empty = stringResource(R.string.staff_site_no_announcements)

    if (writing) {
        AnnouncementForm(editing, announcements.items.firstOrNull { it.id == editing }, busy, saveProblem, saved, model) {
            writing = false
            editing = null
            model.forget()
        }
    }
    deleting?.let { doomed ->
        ConfirmDialog(
            text = stringResource(R.string.staff_site_delete_announcement_question, doomed.title),
            yes = stringResource(R.string.staff_site_delete_announcement_yes),
            no = stringResource(R.string.keep_it),
            onYes = {
                deleting = null
                model.delete(doomed.id)
            },
            onNo = { deleting = null },
        )
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.staff_site_announcements), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(stringResource(R.string.staff_site_announcements_about))
                    SiteButton(stringResource(R.string.staff_site_write_announcement), { writing = true })
                    if (problem != null) {
                        Text(textOf(problem), color = Site.colours.danger)
                    }
                }
            }
            pagedItems(
                state = announcements,
                key = { it.id },
                empty = empty,
                onMore = model.list::loadMore,
                onRetry = model.list::retry,
                onLogIn = onLogIn,
            ) { announcement ->
                (val id, val author, val title, val pinned, val createdAt) = announcement

                Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    TextButton(if (pinned) stringResource(R.string.staff_site_announcement_pinned, title) else title, { onOpen(Destination.Announcement(id)) })
                    Text(
                        text = stringResource(R.string.staff_site_announcement_by, textOf(writerName(author)), shortDay(createdAt)),
                        style = SiteText.small,
                        color = Site.colours.muted,
                    )
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        SiteButton(stringResource(R.string.edit), {
                            editing = id
                            writing = true
                        }, primary = false, small = true, enabled = !busy)
                        SiteButton(stringResource(if (pinned) R.string.staff_site_unpin else R.string.staff_site_pin), { model.pin(announcement) }, primary = false, small = true, enabled = !busy)
                        SiteButton(stringResource(R.string.delete), { deleting = announcement }, primary = false, small = true, enabled = !busy)
                    }
                }
            }
        }
    }
}

@Composable
private fun AnnouncementForm(
    id: String?,
    editing: AnnouncementDto?,
    busy: Boolean,
    problem: Words?,
    saved: Int,
    model: StaffAnnouncementsViewModel,
    onClose: () -> Unit,
) {
    val title = rememberField(id, text = editing?.title.orEmpty())
    val body = rememberField(id, text = editing?.body.orEmpty())
    val sent = rememberSaveable { saved }
    var previewing by rememberSaveable { mutableStateOf(false) }

    if (saved > sent) {
        onClose()
        return
    }

    FullPage(
        title = stringResource(if (id == null) R.string.staff_site_new_announcement else R.string.staff_site_edit_announcement),
        onClose = onClose,
        done = stringResource(R.string.cancel),
        scrolls = true,
    ) {
        SiteField(stringResource(R.string.staff_site_announcement_title), title, limit = InputTransformation.maxLengthReject(ANNOUNCEMENT_TITLE_LENGTH))
        SiteChoices(views.map { [value, label] -> Choice(value, stringResource(label)) }, previewing, { previewing = it })
        if (previewing) {
            val blocks = remember(body.text) { richText(markdownHtml(body.text.toString()), BuildConfig.BASE_URL, findLinks = true) }

            for (block in blocks) {
                BlockView(block, SiteText.body)
            }
            if (blocks.isEmpty()) {
                Text(stringResource(R.string.staff_site_nothing_to_preview), color = Site.colours.muted)
            }
        } else {
            SiteTextArea(stringResource(R.string.staff_site_announcement_body), body)
            Hint(stringResource(R.string.staff_site_markdown_hint))
        }
        if (problem != null) {
            Text(textOf(problem), color = Site.colours.danger)
        }
        SiteButton(
            text = stringResource(if (id == null) R.string.staff_site_publish else R.string.staff_site_save_the_changes),
            onClick = { model.save(id, title.text.toString(), body.text.toString()) },
            enabled = !busy && title.text.isNotBlank() && body.text.isNotBlank(),
        )
    }
}

data class GenresState(
    val genres: List<String>? = null,
    val problem: Throwable? = null,
    val busy: Boolean = false,
    val note: Words? = null,
    val failed: Words? = null,
    val added: Int = 0,
)

@HiltViewModel
class GenresViewModel @Inject constructor(private val staff: StaffRepository, private val write: WriteRepository) : ViewModel() {
    private val _state = MutableStateFlow(GenresState())

    val state: StateFlow<GenresState> = _state

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }
        viewModelScope.launch {
            write.genres()
                .onSuccess { genres -> _state.update { it.copy(genres = genres) } }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }

    fun add(name: String) {
        val genre = name.trim()

        if (_state.value.busy || genre.isEmpty()) {
            return
        }

        _state.update { it.copy(busy = true, note = null, failed = null) }
        viewModelScope.launch {
            staff.addGenre(genre)
                .onSuccess {
                    _state.update { it.copy(busy = false, note = words(R.string.staff_site_genre_added, genre), added = it.added + 1) }
                    load()
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, failed = formProblem(problem, words(R.string.staff_site_genre_not_added))) } }
        }
    }
}

@Composable
fun GenresScreen(onBack: () -> Unit, onLogIn: () -> Unit, model: GenresViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val genres, val problem, val busy, val note, val failed, val added) = state
    val typed = rememberField(added)

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        PageHead(stringResource(R.string.staff_site_genres), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        Column(Modifier.padding(horizontal = 16.dp, vertical = 14.dp).navigationBarsPadding(), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(stringResource(R.string.staff_site_genres_about))
            SiteField(stringResource(R.string.staff_site_new_genre), typed, limit = InputTransformation.maxLengthReject(GENRE_LENGTH))
            Hint(textOf(pluralWords(R.plurals.staff_site_genre_length, GENRE_LENGTH)))
            SiteButton(stringResource(R.string.staff_site_add_genre), { model.add(typed.text.toString()) }, enabled = !busy && typed.text.isNotBlank())
            if (note != null) {
                Text(textOf(note))
            }
            if (failed != null) {
                Text(textOf(failed), color = Site.colours.danger)
            }
            when {
                problem != null && genres == null -> ProblemView(problem, model::load, onLogIn)
                genres == null -> Text(stringResource(R.string.staff_site_loading_genres), color = Site.colours.muted)
                else -> for (genre in genres) {
                    Text(genre, modifier = Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 8.dp))
                }
            }
        }
    }
}

data class BannedGifsState(
    val bans: List<BannedGifDto>? = null,
    val problem: Throwable? = null,
    val busy: Boolean = false,
    val failed: Words? = null,
    val banned: Int = 0,
)

fun banWords(ban: BannedGifDto): Words = words(if (ban.kind == CHANNEL) R.string.staff_site_banned_channel else R.string.staff_site_banned_gif, ban.value)

@HiltViewModel
class BannedGifsViewModel @Inject constructor(private val staff: StaffRepository) : ViewModel() {
    private val _state = MutableStateFlow(BannedGifsState())

    val state: StateFlow<BannedGifsState> = _state

    init {
        load()
    }

    fun load() {
        _state.update { it.copy(problem = null) }
        viewModelScope.launch {
            staff.bannedGifs()
                .onSuccess { bans -> _state.update { it.copy(bans = bans) } }
                .onFailure { problem -> _state.update { it.copy(problem = problem) } }
        }
    }

    private fun act(adding: Boolean, fallback: Words, call: suspend () -> Result<Unit>) {
        if (_state.value.busy) {
            return
        }

        _state.update { it.copy(busy = true, failed = null) }
        viewModelScope.launch {
            call()
                .onSuccess {
                    _state.update { it.copy(busy = false, banned = if (adding) it.banned + 1 else it.banned) }
                    load()
                }
                .onFailure { problem -> _state.update { it.copy(busy = false, failed = formProblem(problem, fallback)) } }
        }
    }

    fun ban(input: String, reason: String) {
        act(adding = true, words(R.string.staff_site_ban_not_added)) { staff.banGif(input.trim(), reason.trim()) }
    }

    fun lift(ban: BannedGifDto) {
        act(adding = false, words(R.string.staff_site_ban_not_lifted)) { staff.liftGifBan(ban) }
    }
}

@Composable
fun BannedGifsScreen(onBack: () -> Unit, onLogIn: () -> Unit, model: BannedGifsViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val bans, val problem, val busy, val failed, val banned) = state
    val input = rememberField(banned)
    val reason = rememberField(banned)

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        PageHead(stringResource(R.string.staff_site_banned_gifs), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        Column(Modifier.padding(horizontal = 16.dp, vertical = 14.dp).navigationBarsPadding(), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(stringResource(R.string.staff_site_banned_gifs_about))
            SiteField(stringResource(R.string.staff_site_gif_or_channel), input)
            Hint(stringResource(R.string.staff_site_gif_or_channel_hint))
            SiteField(stringResource(R.string.staff_site_ban_reason), reason)
            SiteButton(stringResource(R.string.staff_site_ban_it), { model.ban(input.text.toString(), reason.text.toString()) }, enabled = !busy && input.text.isNotBlank())
            if (failed != null) {
                Text(textOf(failed), color = Site.colours.danger)
            }
            when {
                problem != null && bans == null -> ProblemView(problem, model::load, onLogIn)
                bans == null -> Text(stringResource(R.string.staff_site_loading_bans), color = Site.colours.muted)
                bans.isEmpty() -> Text(stringResource(R.string.staff_site_nothing_banned))
                else -> for (ban in bans) {
                    Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text(textOf(banWords(ban)))
                        Text(
                            text = if (ban.reason.isEmpty()) shortDay(ban.createdAt) else stringResource(R.string.staff_site_ban_day_and_reason, shortDay(ban.createdAt), ban.reason),
                            style = SiteText.small,
                            color = Site.colours.muted,
                        )
                        SiteButton(stringResource(R.string.staff_site_lift_ban), { model.lift(ban) }, primary = false, small = true, enabled = !busy)
                    }
                }
            }
        }
    }
}
