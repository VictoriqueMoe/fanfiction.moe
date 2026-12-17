package moe.fanfiction.app.inbox

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import java.time.Instant
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.story.timeAgo
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SpeechBubble
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.inkBorder

private val tabShape = RoundedCornerShape(12.dp)

@Composable
fun InboxScreen(onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: InboxViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val unread by model.unread.collectAsStateWithLifecycle()
    val now = Instant.now()

    LazyColumn(
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
        modifier = Modifier.fillMaxSize(),
    ) {
        item {
            FlowRow(
                horizontalArrangement = Arrangement.SpaceBetween,
                itemVerticalAlignment = Alignment.CenterVertically,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text("Inbox", style = SiteText.title, modifier = Modifier.semantics { heading() })
                if (unread > 0) {
                    TextButton("Mark all as read", model::markAllRead)
                }
            }
        }
        item {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Tab("Unread ($unread)", state.onlyUnread) { model.show(onlyUnread = true) }
                Tab("All", !state.onlyUnread) { model.show(onlyUnread = false) }
            }
        }
        items(state.notifications, key = { it.id }) { notification ->
            NotificationRow(notification, now) {
                model.opened(notification)
                onOpen(notificationDestination(notification))
            }
        }
        item(key = "end") {
            val problem = state.problem

            when {
                problem != null -> ProblemView(problem, model::load, onLogIn)
                state.loading -> Text("Loading…", color = Site.colours.muted)
                state.notifications.isEmpty() && state.onlyUnread -> Text("Nothing new.")
                state.notifications.isEmpty() -> Text("Nothing here yet. Comments, replies and mentions will show up here.")
                state.notifications.size < state.total -> LaunchedEffect(state.notifications.size) { model.loadMore() }
            }
        }
    }
}

@Composable
private fun Tab(text: String, chosen: Boolean, onClick: () -> Unit) {
    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier
            .inkBorder(tabShape, Site.colours.ink)
            .clip(tabShape)
            .background(if (chosen) Site.colours.butter else Site.colours.page)
            .selectable(selected = chosen, role = Role.Tab, onClick = onClick)
            .padding(horizontal = 18.dp, vertical = 13.dp),
    ) {
        Text(text, style = SiteText.small)
    }
}

@Composable
private fun NotificationRow(notification: NotificationDto, now: Instant, onClick: () -> Unit) {
    val colours = Site.colours
    val sentence = notificationSentence(notification)
    val fills = listOf(colours.taro, colours.mint, colours.radish, colours.ice, colours.butter)
    val detail = listOf(notificationDetail(notification), timeAgo(notification.createdAt, now)).filter { it.isNotEmpty() }.joinToString(", ")

    Row(Modifier.fillMaxWidth().clickable(onClick = onClick), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .padding(top = 12.dp)
                .size(46.dp)
                .inkBorder(CircleShape, colours.ink)
                .clip(CircleShape)
                .background(fills[Math.floorMod(sentence.substringBefore(' ').hashCode(), fills.size)])
                .clearAndSetSemantics {},
        ) {
            Text(sentence.take(1).uppercase(), style = SiteText.heading)
        }
        SpeechBubble(unread = !notification.read, Modifier.weight(1f)) {
            Text(sentence)
            Text(detail, style = SiteText.hand, color = colours.muted, maxLines = 3, overflow = TextOverflow.Ellipsis)
        }
    }
}
