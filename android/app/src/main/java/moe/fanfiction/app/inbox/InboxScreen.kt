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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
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
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.story.timeAgo
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SpeechBubble
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.textOf

@Composable
fun InboxScreen(onOpen: (Destination) -> Unit, onLogIn: () -> Unit, model: InboxViewModel = hiltViewModel()) {
    val notifications by model.notifications.collectAsStateWithLifecycle()
    val onlyUnread by model.onlyUnread.collectAsStateWithLifecycle()
    val problem by model.problem.collectAsStateWithLifecycle()
    val unread by model.unread.collectAsStateWithLifecycle()
    val now = Instant.now()
    val empty = stringResource(if (onlyUnread) R.string.inbox_nothing_new else R.string.inbox_nothing_yet)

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
                Text(stringResource(R.string.inbox_title), style = SiteText.title, modifier = Modifier.semantics { heading() })
                if (unread > 0) {
                    TextButton(stringResource(R.string.inbox_mark_all_read), model::markAllRead)
                }
            }
        }
        item {
            SiteChoices(listOf(Choice(true, stringResource(R.string.inbox_unread, unread)), Choice(false, stringResource(R.string.inbox_all))), onlyUnread, model::show)
        }
        problem?.let { failed ->
            item { ProblemView(failed, model::load, onLogIn) }
        }
        pagedItems(
            state = notifications,
            key = { it.id },
            empty = empty,
            onMore = model.list::loadMore,
            onRetry = model.list::retry,
            onLogIn = onLogIn,
        ) { notification ->
            NotificationRow(notification, now) {
                model.opened(notification)
                onOpen(notificationDestination(notification))
            }
        }
    }
}

@Composable
private fun NotificationRow(notification: NotificationDto, now: Instant, onClick: () -> Unit) {
    (val ink, val muted, val radish, val taro, val butter, val mint, val ice) = Site.colours
    val sentence = textOf(notificationSentence(notification))
    val fills = listOf(taro, mint, radish, ice, butter)
    val detail = listOf(textOf(notificationDetail(notification)), textOf(timeAgo(notification.createdAt, now))).filter { it.isNotEmpty() }.joinToString(", ")

    Row(Modifier.fillMaxWidth().clickable(onClick = onClick), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .padding(top = 12.dp)
                .size(46.dp)
                .inkBorder(CircleShape, ink)
                .clip(CircleShape)
                .background(fills[Math.floorMod(sentence.substringBefore(' ').hashCode(), fills.size)])
                .clearAndSetSemantics {},
        ) {
            Text(sentence.take(1).uppercase(), style = SiteText.heading)
        }
        SpeechBubble(unread = !notification.read, Modifier.weight(1f)) {
            Text(sentence)
            Text(detail, style = SiteText.hand, color = muted, maxLines = 3, overflow = TextOverflow.Ellipsis)
        }
    }
}
