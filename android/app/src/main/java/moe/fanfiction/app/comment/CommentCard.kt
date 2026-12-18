package moe.fanfiction.app.comment

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import java.time.Instant
import moe.fanfiction.app.net.dto.CommentDto
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.MediaDto
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.linked
import moe.fanfiction.app.story.timeAgo
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.pictureAddress

private const val INSET_LEVELS = 3
private const val YOUTUBE = "youtube"
private const val IMAGE = "image"
private const val LINK = "link"
private val inset = 14.dp
private val cardShape = RoundedCornerShape(10.dp)
private val pictureShape = RoundedCornerShape(8.dp)

class CommentActions(
    val onLike: (CommentDto) -> Unit,
    val onLikers: (CommentDto) -> Unit,
    val onReply: (CommentDto) -> Unit,
    val onEdit: (CommentDto) -> Unit,
    val onDelete: (CommentDto) -> Unit,
    val onReport: (CommentDto) -> Unit,
    val onPicture: (MediaDto) -> Unit,
    val onPreview: (String) -> Unit,
)

fun pictureName(media: MediaDto): String = media.filename.ifEmpty { "attached picture" }

@Composable
fun CommentCard(
    shown: Shown,
    now: Instant,
    memberId: String?,
    canWrite: Boolean,
    marked: Boolean,
    previews: Map<String, LinkPreviewDto>,
    actions: CommentActions,
    modifier: Modifier = Modifier,
) {
    (val reply, val blocks, val links) = shown
    (val comment, val depth, val answers) = reply
    (val paper, val rule, val butter, val muted) = Site.colours
    val levels = minOf(depth, INSET_LEVELS)

    Column(
        verticalArrangement = Arrangement.spacedBy(6.dp),
        modifier = modifier
            .fillMaxWidth()
            .drawBehind {
                for (level in 1..levels) {
                    val at = (inset * level - inset / 2).toPx()
                    val x = if (layoutDirection == LayoutDirection.Ltr) at else size.width - at - 2.dp.toPx()
                    drawRect(rule, Offset(x, 0f), Size(2.dp.toPx(), size.height))
                }
            }
            .padding(start = inset * levels)
            .background(if (marked) butter else paper, cardShape)
            .border(1.dp, rule, cardShape)
            .padding(start = 12.dp, end = 12.dp, top = 10.dp, bottom = 2.dp),
    ) {
        Byline(comment, now)
        if (depth > INSET_LEVELS) {
            Text("in reply to $answers", style = SiteText.small, color = muted)
        }
        for (block in blocks) {
            BlockView(block, SiteText.body)
        }
        for (url in links) {
            LaunchedEffect(url) { actions.onPreview(url) }
            previews[url]?.let { LinkPreview(url, it) }
        }
        if (comment.media.isNotEmpty()) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for (media in comment.media) {
                    AttachedPicture(media) { actions.onPicture(media) }
                }
            }
        }
        Buttons(comment, memberId, canWrite, actions)
    }
}

@Composable
private fun Byline(comment: CommentDto, now: Instant) {
    (val author, val isAuthor, val createdAt, val updatedAt) = comment
    (val muted, val mint) = Site.colours
    val name = Word(commenterName(author), author?.let { "/users/${it.username}" })

    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), itemVerticalAlignment = Alignment.CenterVertically) {
        Text(linked(listOf(name)))
        if (isAuthor && author != null) {
            Text("Writer", style = SiteText.small, modifier = Modifier.background(mint, RoundedCornerShape(6.dp)).padding(horizontal = 6.dp))
        }
        Text(timeAgo(createdAt, now), style = SiteText.hand, color = muted)
        if (updatedAt != null) {
            Text("edited", style = SiteText.hand, color = muted)
        }
    }
}

@Composable
private fun Buttons(comment: CommentDto, memberId: String?, canWrite: Boolean, actions: CommentActions) {
    (val author, val likeCount, val userLiked) = comment
    val member = memberId != null
    val mine = member && author?.id == memberId

    FlowRow(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
        if (member) {
            TextButton(if (userLiked) "Liked" else "Like", { actions.onLike(comment) })
        }
        if (likeCount > 0) {
            TextButton(countOf(likeCount, "like", "likes"), { actions.onLikers(comment) })
        }
        if (canWrite) {
            TextButton("Reply", { actions.onReply(comment) })
        }
        if (mine) {
            TextButton("Edit", { actions.onEdit(comment) })
            TextButton("Delete", { actions.onDelete(comment) })
        } else if (member) {
            TextButton("Report", { actions.onReport(comment) })
        }
    }
}

@Composable
private fun AttachedPicture(media: MediaDto, onOpen: () -> Unit) {
    var failed by remember(media.mediaUrl) { mutableStateOf(false) }

    if (failed) {
        Text("A picture could not be loaded.", style = SiteText.small, color = Site.colours.muted)
        return
    }

    AsyncImage(
        model = pictureAddress(media.mediaUrl),
        contentDescription = "Open ${pictureName(media)}",
        contentScale = ContentScale.Crop,
        onError = { failed = true },
        modifier = Modifier
            .size(96.dp)
            .inkBorder(pictureShape, Site.colours.ink)
            .clip(pictureShape)
            .clickable(role = Role.Button, onClick = onOpen),
    )
}

@Composable
private fun LinkPreview(url: String, preview: LinkPreviewDto) {
    (val type, val title, val description, val image, val siteName, val videoId) = preview
    val links = LocalUriHandler.current

    when {
        type == YOUTUBE && videoId.isNotEmpty() -> PreviewCard("YouTube", "A video on YouTube", "It opens outside the app.", "") { links.openUri(url) }
        type == IMAGE -> LinkedPicture(url) { links.openUri(url) }
        type == LINK -> PreviewCard(siteName, title, description, image) { links.openUri(url) }
    }
}

@Composable
private fun LinkedPicture(url: String, onOpen: () -> Unit) {
    var failed by remember(url) { mutableStateOf(false) }

    if (!failed) {
        AsyncImage(
            model = url,
            contentDescription = "Open the linked picture",
            contentScale = ContentScale.FillWidth,
            onError = { failed = true },
            modifier = Modifier.fillMaxWidth().clip(pictureShape).clickable(role = Role.Button, onClick = onOpen),
        )
    }
}

@Composable
private fun PreviewCard(site: String, title: String, description: String, image: String, onOpen: () -> Unit) {
    (val sunken, val rule, val muted) = Site.colours
    var failed by remember(image) { mutableStateOf(false) }

    Row(
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .fillMaxWidth()
            .clip(pictureShape)
            .background(sunken)
            .border(1.dp, rule, pictureShape)
            .clickable(role = Role.Button, onClick = onOpen)
            .padding(10.dp),
    ) {
        if (image.isNotEmpty() && !failed) {
            AsyncImage(
                model = image,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                onError = { failed = true },
                modifier = Modifier.size(64.dp).clip(pictureShape),
            )
        }
        Column(Modifier.weight(1f)) {
            if (site.isNotEmpty()) {
                Text(site, style = SiteText.small, color = muted)
            }
            if (title.isNotEmpty()) {
                Text(title, style = SiteText.small.copy(fontWeight = FontWeight.Bold))
            }
            if (description.isNotEmpty()) {
                Text(description, style = SiteText.small, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}
