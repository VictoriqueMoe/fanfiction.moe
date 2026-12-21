package moe.fanfiction.app.letters

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.dto.RoomDto
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.textOf

private val envelope = RoundedCornerShape(10.dp)

data class LettersListState(
    val rooms: List<RoomDto>? = null,
    val viewerId: String = "",
    val loading: Boolean = true,
    val problem: Throwable? = null,
)

private data class Loading(val loading: Boolean = true, val problem: Throwable? = null)

@HiltViewModel
class LettersViewModel @Inject constructor(private val letters: LettersRepository, account: AccountRepository) : ViewModel() {
    private val loading = MutableStateFlow(Loading())

    val state: StateFlow<LettersListState> = combine(letters.state, account.reader, loading) { all, reader, (val busy = loading, val problem) ->
        LettersListState(all.rooms, (reader as? Account.Member)?.user?.id.orEmpty(), busy, problem)
    }.stateIn(viewModelScope, SharingStarted.Eagerly, LettersListState())

    fun load() {
        loading.update { it.copy(loading = true, problem = null) }

        viewModelScope.launch {
            val problem = letters.refreshRooms().exceptionOrNull()

            letters.refreshUnread()
            loading.value = Loading(loading = false, problem = problem)
        }
    }
}

@Composable
fun LettersScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: LettersViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val rooms, val viewerId, val loading, val problem) = state
    val list = rememberLazyListState()

    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        model.load()
    }

    Box(Modifier.fillMaxSize()) {
        PullToRefreshBox(isRefreshing = loading && rooms != null, onRefresh = model::load, modifier = Modifier.fillMaxSize()) {
            LazyColumn(Modifier.fillMaxSize(), list, contentPadding = PaddingValues(bottom = 24.dp)) {
                item {
                    PageHead(stringResource(R.string.letters_letters), Site.colours.mint, onBack) {
                        SiteButton(stringResource(R.string.letters_write_a_letter), { onOpen(Destination.NewLetter) })
                    }
                }
                item {
                    Text(
                        text = stringResource(R.string.letters_about),
                        modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 6.dp),
                    )
                }
                if (problem != null) {
                    item { ProblemView(problem, model::load, onLogIn, Modifier.padding(16.dp)) }
                }
                if (rooms == null && problem == null) {
                    item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = Modifier.padding(16.dp)) }
                }
                if (rooms != null && rooms.isEmpty() && problem == null) {
                    item {
                        Text(stringResource(R.string.letters_none), color = Site.colours.muted, modifier = Modifier.padding(16.dp))
                    }
                }
                items(rooms.orEmpty(), key = { it.id }) { room ->
                    Envelope(room, viewerId) { onOpen(Destination.Conversation(room.id)) }
                }
            }
        }
        StatusBarCover(list, Site.colours.page)
    }
}

@Composable
private fun Envelope(room: RoomDto, viewerId: String, onOpen: () -> Unit) {
    (val paper, val ink, val muted, val accent) = Site.colours
    val other = otherMember(room, viewerId)
    val name = textOf(roomName(room, viewerId))

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        modifier = Modifier
            .padding(horizontal = 16.dp, vertical = 6.dp)
            .fillMaxWidth()
            .inkBorder(envelope, ink, 1.5.dp)
            .clip(envelope)
            .background(paper)
            .clickable(role = Role.Button, onClick = onOpen)
            .padding(12.dp),
    ) {
        Portrait(other?.avatarUrl, name, 46.dp, tilt = 0f)
        Column(Modifier.weight(1f)) {
            Text(name, fontWeight = if (room.unread) FontWeight.Bold else FontWeight.Normal, color = if (room.unread) accent else ink)
            if (other != null) {
                Text("@${other.username}", style = SiteText.small, color = muted)
            }
            Text(textOf(roomDate(room)), style = SiteText.hand, color = muted)
        }
        if (room.unread) {
            Stamp(stringResource(R.string.letters_new))
        }
    }
}
