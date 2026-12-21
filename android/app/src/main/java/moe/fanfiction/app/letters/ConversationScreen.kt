package moe.fanfiction.app.letters

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.AttachedPicture
import moe.fanfiction.app.comment.LinkPreview
import moe.fanfiction.app.comment.pictureName
import moe.fanfiction.app.comment.previewLinks
import moe.fanfiction.app.net.dto.LetterDto
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.RoomDto
import moe.fanfiction.app.people.ReportSheet
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.BackPage
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.PictureViewer
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf

private const val SITE_LETTER_SHARE = 0.92f
private val letterShape = RoundedCornerShape(12.dp)

private sealed interface Asking {
    data class Delete(val letter: LetterDto) : Asking

    data object Leave : Asking
}

@Composable
fun ConversationScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: ConversationViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    (val opening, val viewerId, val room, val thread, val writing, val mostPictures, val failed, val left) = state

    LifecycleEventEffect(Lifecycle.Event.ON_START) {
        model.shown()
    }
    LifecycleEventEffect(Lifecycle.Event.ON_STOP) {
        model.hidden()
    }
    LaunchedEffect(left) {
        if (left) {
            onBack()
        }
    }
    ReportSheet(model.reporting)

    when (opening) {
        Opening.Loading -> BackPage(onBack) { Text(stringResource(R.string.loading), color = Site.colours.muted) }
        Opening.Missing -> BackPage(onBack) {
            Text(stringResource(R.string.letters_not_in_pigeonholes))
            SiteButton(stringResource(R.string.letters_back_to_letters), { onOpen(Destination.Letters) }, primary = false)
        }
        is Opening.Refused -> BackPage(onBack) {
            Text(textOf(opening.words))
            SiteButton(stringResource(R.string.letters_back_to_letters), { onOpen(Destination.Letters) }, primary = false)
        }
        is Opening.Failed -> BackPage(onBack) { ProblemView(opening.problem, model::load, onLogIn) }
        is Opening.First -> LetterWritePage(textOf(writerName(opening.recipient)), first = true, writing ?: LetterWriting(), mostPictures, model, onBack)
        is Opening.Open -> {
            val name = room?.let { textOf(roomName(it, viewerId)) }.orEmpty()

            if (writing != null) {
                LetterWritePage(name, first = false, writing, mostPictures, model, model::stopWriting)
            } else {
                Conversation(room, name, viewerId, thread, failed, model, onOpen, onBack, onLogIn)
            }
        }
    }
}

@Composable
private fun Conversation(
    room: RoomDto?,
    name: String,
    viewerId: String,
    thread: Thread,
    failed: Words?,
    model: ConversationViewModel,
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
) {
    (val letters, val hasEarlier, val loading, val problem) = thread
    val previews by model.previews.collectAsStateWithLifecycle()
    val list = rememberLazyListState()
    var chosen by rememberSaveable { mutableStateOf("") }
    var viewing by rememberSaveable { mutableStateOf("") }
    var asking by remember { mutableStateOf<Asking?>(null) }
    val other = room?.let { otherMember(it, viewerId) }
    val picked = letters.firstOrNull { it.id == chosen }
    val opened = letters.firstNotNullOfOrNull { letter -> letter.media.firstOrNull { it.mediaUrl == viewing } }
    val newest = letters.lastOrNull()?.id
    var followed by rememberSaveable { mutableStateOf("") }
    val nearNewest by remember(list) {
        derivedStateOf {
            (val visibleItemsInfo, val totalItemsCount) = list.layoutInfo

            val newestBefore = totalItemsCount - 2

            (visibleItemsInfo.lastOrNull()?.index ?: 0) >= newestBefore
        }
    }

    LaunchedEffect(newest) {
        if (newest != null && (followed.isEmpty() || nearNewest)) {
            list.scrollToItem(maxOf(0, list.layoutInfo.totalItemsCount - 1))
        }

        followed = newest.orEmpty()
    }

    when (val question = asking) {
        is Asking.Delete -> ConfirmDialog(
            text = stringResource(R.string.letters_delete_question),
            yes = stringResource(R.string.delete),
            no = stringResource(R.string.keep_it),
            onYes = {
                asking = null
                model.delete(question.letter)
            },
            onNo = { asking = null },
        )
        Asking.Leave -> ConfirmDialog(
            text = stringResource(R.string.letters_remove_question, name),
            yes = stringResource(R.string.remove),
            no = stringResource(R.string.keep_it),
            onYes = {
                asking = null
                model.leave()
            },
            onNo = { asking = null },
        )
        null -> {}
    }

    if (picked != null) {
        LetterChoices(
            mine = picked.sender.id == viewerId,
            canEdit = picked.body.isNotEmpty(),
            onReply = { model.write(replyTo = picked) },
            onEdit = { model.write(editing = picked) },
            onDelete = { asking = Asking.Delete(picked) },
            onReport = { model.report(picked) },
            onClose = { chosen = "" },
        )
    }

    if (opened != null) {
        PictureViewer(viewing, textOf(pictureName(opened))) { viewing = "" }
    }

    Column(Modifier.fillMaxSize().background(Site.colours.page)) {
        FlowRow(
            horizontalArrangement = Arrangement.SpaceBetween,
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth().background(Site.colours.paper).statusBarsPadding().padding(horizontal = 12.dp, vertical = 8.dp),
        ) {
            SiteButton(stringResource(R.string.letters_letters), { onOpen(Destination.Letters) }, primary = false, small = true)
            Text(
                text = name,
                style = SiteText.heading,
                modifier = Modifier
                    .semantics { heading() }
                    .clickable(enabled = other != null, role = Role.Button) { other?.let { onOpen(Destination.Profile(it.username)) } },
            )
            SiteButton(stringResource(R.string.remove), { asking = Asking.Leave }, primary = false, small = true)
        }
        LazyColumn(
            state = list,
            contentPadding = PaddingValues(horizontal = 12.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
            modifier = Modifier.weight(1f).fillMaxWidth(),
        ) {
            if (hasEarlier) {
                item(key = "earlier") {
                    Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
                        SiteButton(stringResource(if (loading) R.string.loading else R.string.letters_earlier), model::loadEarlier, primary = false, enabled = !loading, small = true)
                    }
                }
            }
            if (problem != null) {
                item(key = "problem") { ProblemView(problem, model::retry, onLogIn) }
            }
            if (letters.isEmpty() && problem == null) {
                item(key = "empty") { Text(stringResource(if (loading) R.string.loading else R.string.letters_none_here), color = Site.colours.muted) }
            }
            itemsIndexed(letters, key = { _, letter -> letter.id }) { index, letter ->
                if (startsDay(letters, index)) {
                    Text(
                        text = shortDay(letter.createdAt),
                        style = SiteText.hand,
                        color = Site.colours.muted,
                        modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
                    )
                }
                Letter(
                    letter = letter,
                    mine = letter.sender.id == viewerId,
                    foot = room?.let { textOf(letterFoot(it, letters, letter, viewerId)) }.orEmpty(),
                    previews = previews,
                    onPreview = model::preview,
                    onPicture = { viewing = it },
                    onChoose = { chosen = letter.id },
                )
            }
        }
        Column(
            verticalArrangement = Arrangement.spacedBy(6.dp),
            modifier = Modifier.fillMaxWidth().background(Site.colours.paper).navigationBarsPadding().padding(start = 16.dp, end = 19.dp, top = 10.dp, bottom = 10.dp),
        ) {
            if (failed != null) {
                Text(textOf(failed), color = Site.colours.danger)
            }
            SiteButton(stringResource(R.string.letters_write_a_letter), { model.write() }, Modifier.fillMaxWidth())
        }
    }
}

@Composable
private fun Letter(
    letter: LetterDto,
    mine: Boolean,
    foot: String,
    previews: Map<String, LinkPreviewDto>,
    onPreview: (String) -> Unit,
    onPicture: (String) -> Unit,
    onChoose: () -> Unit,
) {
    (val body, val media, val replyTo) = letter
    (val paper, val ink, val muted, val mint, val butter) = Site.colours
    val blocks = remember(body) { richText(body, BuildConfig.BASE_URL, findLinks = true) }
    val links = remember(body) { previewLinks(body) }
    val widest = with(LocalDensity.current) { (LocalWindowInfo.current.containerSize.width * SITE_LETTER_SHARE).toDp() }
    val choices = stringResource(R.string.letters_choices_label)

    Box(Modifier.fillMaxWidth(), contentAlignment = if (mine) Alignment.CenterEnd else Alignment.CenterStart) {
        Column(
            verticalArrangement = Arrangement.spacedBy(6.dp),
            modifier = Modifier
                .widthIn(max = widest)
                .inkBorder(letterShape, ink, 1.5.dp)
                .clip(letterShape)
                .background(if (mine) mint else paper)
                .clickable(onClickLabel = choices, role = Role.Button, onClick = onChoose)
                .padding(horizontal = 12.dp, vertical = 8.dp),
        ) {
            if (replyTo != null) {
                Text(
                    text = "${replyTo.senderName}: ${replyTo.body}",
                    style = SiteText.small,
                    maxLines = 2,
                    modifier = Modifier.background(butter, RoundedCornerShape(6.dp)).padding(horizontal = 8.dp, vertical = 4.dp),
                )
            }
            for (block in blocks) {
                BlockView(block, SiteText.body)
            }
            for (url in links) {
                LaunchedEffect(url) { onPreview(url) }
                previews[url]?.let { LinkPreview(url, it) }
            }
            if (media.isNotEmpty()) {
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    for (picture in media) {
                        AttachedPicture(picture) { onPicture(picture.mediaUrl) }
                    }
                }
            }
            FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), itemVerticalAlignment = Alignment.CenterVertically) {
                Text(foot, style = SiteText.hand, color = muted)
                Text(stringResource(R.string.letters_choices), style = SiteText.small, color = Site.colours.accent)
            }
        }
    }
}

@Composable
private fun LetterChoices(
    mine: Boolean,
    canEdit: Boolean,
    onReply: () -> Unit,
    onEdit: () -> Unit,
    onDelete: () -> Unit,
    onReport: () -> Unit,
    onClose: () -> Unit,
) {
    fun choose(action: () -> Unit) {
        onClose()
        action()
    }

    SiteSheet(stringResource(R.string.letters_this_letter), onClose) {
        Column {
            MenuRow(stringResource(R.string.letters_reply)) { choose(onReply) }
            if (mine) {
                if (canEdit) {
                    MenuRow(stringResource(R.string.edit)) { choose(onEdit) }
                }
                MenuRow(stringResource(R.string.delete)) { choose(onDelete) }
            } else {
                MenuRow(stringResource(R.string.report)) { choose(onReport) }
            }
        }
    }
}
