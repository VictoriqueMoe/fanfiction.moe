package moe.fanfiction.app.story

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.rememberGraphicsLayer
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.isAltPressed
import androidx.compose.ui.input.key.isCtrlPressed
import androidx.compose.ui.input.key.isMetaPressed
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.times
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.people.ReportSheet
import moe.fanfiction.app.people.ReportTarget
import moe.fanfiction.app.ui.BackPage
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.ReadingWave
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.StateScreen
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.hardShadow
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.ruledPaper
import moe.fanfiction.app.ui.textOf

private const val ARROW_BOX = 14
private val arrowSize = 16.dp
private val labelShape = RoundedCornerShape(12.dp)

private fun LazyListState.fractionSeen(): Float {
    val total = layoutInfo.totalItemsCount
    val last = layoutInfo.visibleItemsInfo.lastOrNull()

    if (total == 0 || last == null) {
        return 0f
    }

    val shown = (layoutInfo.viewportEndOffset - last.offset).toFloat() / maxOf(1, last.size)

    return ((last.index + shown.coerceIn(0f, 1f)) / total).coerceIn(0f, 1f)
}

@Composable
fun windowWidth(): Dp = with(LocalDensity.current) { LocalWindowInfo.current.containerSize.width.toDp() }

@Composable
fun ReaderScreen(
    onChapter: (Int, Boolean) -> Unit,
    onStory: () -> Unit,
    onOpen: (Destination) -> Unit,
    onLogIn: () -> Unit,
    model: ReaderViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()

    when (val now = state) {
        ReaderState.Loading -> BackPage(onStory) { Text(stringResource(R.string.story_loading_chapter), color = Site.colours.muted) }
        is ReaderState.Failed -> if (now.problem is ApiError.NotFound) {
            StateScreen(stringResource(R.string.story_chapter_not_found), stringResource(R.string.story_chapter_not_found_text)) {
                SiteButton(stringResource(R.string.story_see_the_story), onStory)
            }
        } else {
            BackPage(onStory) { ProblemView(now.problem, model::load, onLogIn) }
        }
        is ReaderState.AskAdult -> AdultQuestion(now.rating, model::answerAdult, onStory)
        is ReaderState.Showing -> ChapterPage(now, model, onChapter, onStory, onOpen)
    }

    ReportSheet(model.reporting)
}

@Composable
private fun ChapterPage(
    showing: ReaderState.Showing,
    model: ReaderViewModel,
    onChapter: (Int, Boolean) -> Unit,
    onStory: () -> Unit,
    onOpen: (Destination) -> Unit,
) {
    (val story, val number, val open, val settings, val memberId) = showing
    val unsaved by model.unsaved.collectAsStateWithLifecycle()
    val look = lookOf(settings)
    val style = readingStyle(look, windowWidth() > WIDE_SCREEN.dp)
    val listed = story.chapters.firstOrNull { it.chapterNumber == number }
    val chapter = open?.chapter
    val title = chapter?.title ?: listed?.title.orEmpty()
    val chapterId = chapter?.id ?: listed?.id
    val named = textOf(chapterTitle(number, title))
    val parts = remember(open, named) { open?.let { partsOf(it, named) } }
    val lineWidth = lineWidthOf(look)?.let { ems -> with(LocalDensity.current) { (ems * style.fontSize).toDp() } }
    val member = memberId != null
    val mine = member && story.author?.id == memberId
    val comments = ReaderComments(stringResource(CommentKind.Chapter.heading), listed?.commentCount ?: 0) {
        onOpen(Destination.Comments(CommentKind.Chapter, chapterId.orEmpty(), storyId = story.id, number = number))
    }
    val turns = Turns(
        words = chapter?.wordCount ?: listed?.wordCount ?: 0,
        hasPrev = chapter?.hasPrev ?: (number > 1),
        hasNext = chapter?.hasNext ?: (number < story.chapterCount),
    )
    var sheet by rememberSaveable { mutableStateOf(ReaderSheet.None) }
    var part by rememberSaveable(number) { mutableIntStateOf(0) }

    Column(Modifier.fillMaxSize().background(Site.colours.page)) {
        ReaderBar(story.title, textOf(chapterLabel(number, title)), onStory) { sheet = ReaderSheet.Menu }

        if (story.status == DRAFT) {
            DraftNote()
        }

        if (look.layout == PAGES) {
            PagedBody(story, number, parts, style, lineWidth, turns, part, { part = it }, model, onChapter)
        } else {
            ScrolledBody(story, number, parts, style, lineWidth, turns, part, { part = it }, comments, model::reachedEnd, onChapter, onStory)
        }
    }

    ReaderSheets(
        sheet = sheet,
        onSheet = { sheet = it },
        story = story,
        current = number,
        settings = settings,
        member = member,
        unsaved = unsaved,
        comments = comments,
        onChapter = { chosen ->
            if (chosen != number) {
                onChapter(chosen, false)
            }
        },
        onChoose = model::choose,
        onReport = if (member && !mine && chapterId != null) {
            { model.reporting.open(ReportTarget("chapter", chapterId, R.string.people_what_chapter)) }
        } else {
            null
        },
        onOpen = onOpen,
    )
}

private data class Turns(val words: Int, val hasPrev: Boolean, val hasNext: Boolean)

@Composable
fun ReaderBar(title: String, label: String, onStory: () -> Unit, onMenu: () -> Unit) {
    (val page, val muted, val rule) = Site.colours

    Row(
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .background(page)
            .statusBarsPadding()
            .dashedLine(rule, below = true)
            .padding(horizontal = 12.dp, vertical = 8.dp),
    ) {
        SiteButton(stringResource(R.string.story_story), onStory, primary = false, small = true)
        Column(Modifier.weight(1f)) {
            Text(title, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(label, style = SiteText.hand, color = muted, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        SiteButton(stringResource(R.string.menu), onMenu, primary = false, small = true)
    }
}

@Composable
fun DraftNote() {
    Text(
        text = stringResource(R.string.story_draft_note),
        style = SiteText.small,
        modifier = Modifier.fillMaxWidth().background(Site.colours.ice).padding(horizontal = 16.dp, vertical = 10.dp),
    )
}

@Composable
fun PartView(part: Part, style: TextStyle, modifier: Modifier = Modifier) {
    when (part) {
        is Part.Title -> Text(part.text, style = titleStyle(style), modifier = modifier.fillMaxWidth().semantics { heading() })
        is Part.Notes -> TapedNote(modifier, tilt = 0.8f) {
            Text(stringResource(part.label), style = SiteText.hand)
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for (block in part.blocks) {
                    BlockView(block, SiteText.small)
                }
            }
        }
        is Part.Text -> BlockView(part.block, style, modifier)
    }
}

@Composable
private fun ColumnScope.PagedBody(
    story: StoryDetailDto,
    number: Int,
    parts: List<Part>?,
    style: TextStyle,
    lineWidth: Dp?,
    turns: Turns,
    part: Int,
    onPart: (Int) -> Unit,
    model: ReaderViewModel,
    onChapter: (Int, Boolean) -> Unit,
) {
    (val words, val hasPrev, val hasNext) = turns
    val pager = rememberPager(number, model.startsAtEnd, model::entering)
    val snapshot = rememberGraphicsLayer()
    val scope = rememberCoroutineScope()
    val keys = remember { FocusRequester() }
    var jumping by rememberSaveable { mutableStateOf(false) }
    var leaving by remember { mutableStateOf(false) }
    val ready = pager.set != null
    val shown = pager.shown
    val pages = pager.pages
    val fraction = if (ready) (shown + 1f) / pages else 0f

    val ends by rememberUpdatedState(turns)
    val change by rememberUpdatedState(onChapter)
    val turn = remember(pager, number) {
        { by: Int ->
            val forward = by > 0
            val beyond = pager.set != null && !pager.turn(by)

            if (beyond && !leaving && (if (forward) ends.hasNext else ends.hasPrev)) {
                leaving = true
                scope.launch {
                    if (snapshot.size.width > 0 && snapshot.size.height > 0) {
                        model.leave(snapshot.toImageBitmap(), forward)
                    }

                    change(number + if (forward) 1 else -1, !forward)
                }
            }
        }
    }

    LaunchedEffect(Unit) {
        keys.requestFocus()
    }
    DisposableEffect(Unit) {
        onDispose(model::placed)
    }
    LaunchedEffect(pager.atEnd) {
        if (!pager.atEnd) {
            model.placed()
        }
    }
    LaunchedEffect(pager.part) {
        pager.part?.let(onPart)
    }
    LaunchedEffect(pager.set, shown) {
        if (ready && shown == pages - 1) {
            model.reachedEnd()
        }
    }

    PagedPaper(
        pager = pager,
        parts = parts,
        style = style,
        lineWidth = lineWidth,
        part = part,
        snapshot = snapshot,
        onTurn = turn,
        modifier = Modifier
            .weight(1f)
            .focusRequester(keys)
            .focusable()
            .onKeyEvent { pressed ->
                val plain = pressed.type == KeyEventType.KeyDown && !pressed.isAltPressed && !pressed.isCtrlPressed && !pressed.isMetaPressed
                val by = when (pressed.key) {
                    Key.DirectionRight, Key.PageDown -> 1
                    Key.DirectionLeft, Key.PageUp -> -1
                    else -> 0
                }

                if (plain && by != 0) {
                    turn(by)
                }

                plain && by != 0
            },
    )
    PageFooter(
        ready = ready,
        progress = storyProgress(number, story.chapterCount, fraction),
        page = shown + 1,
        pages = pages,
        words = words,
        fraction = fraction,
        canBack = ready && (shown > 0 || hasPrev),
        canOn = ready && (shown < pages - 1 || hasNext),
        onTurn = turn,
        onJump = { jumping = true },
    )

    if (jumping) {
        PageJump(pages, { jumping = false }) { page ->
            jumping = false
            pager.goTo(page)
        }
    }
}

@Composable
private fun PageFooter(
    ready: Boolean,
    progress: Float,
    page: Int,
    pages: Int,
    words: Int,
    fraction: Float,
    canBack: Boolean,
    canOn: Boolean,
    onTurn: (Int) -> Unit,
    onJump: () -> Unit,
) {
    val ink = Site.colours.ink
    val jump = stringResource(R.string.story_go_to_a_page)

    Row(
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .background(Site.colours.page)
            .drawBehind { drawLine(ink, Offset.Zero, Offset(size.width, 0f), 2.dp.toPx()) }
            .navigationBarsPadding()
            .padding(horizontal = 12.dp, vertical = 8.dp),
    ) {
        TurnButton(false, stringResource(if (page == 1) R.string.story_previous_chapter else R.string.story_previous_page), canBack) { onTurn(-1) }
        Column(Modifier.weight(1f), horizontalAlignment = Alignment.CenterHorizontally) {
            ReadingWave(progress)
            Box(
                contentAlignment = Alignment.Center,
                modifier = Modifier
                    .clip(labelShape)
                    .clickable(enabled = ready, onClickLabel = jump, role = Role.Button, onClick = onJump)
                    .defaultMinSize(minHeight = 48.dp)
                    .padding(horizontal = 8.dp),
            ) {
                Text(if (ready) textOf(pageLabel(page, pages)) else stringResource(R.string.story_loading_chapter), style = SiteText.small, textAlign = TextAlign.Center)
            }
            if (ready) {
                TimeLeft(words, fraction)
            }
        }
        TurnButton(true, stringResource(if (page == pages) R.string.story_next_chapter else R.string.story_next_page), canOn) { onTurn(1) }
    }
}

@Composable
private fun TimeLeft(words: Int, fraction: Float) {
    val longest = textOf(minutesLeft(words, 0f)).replaceFirstChar { it.uppercase() }
    val left = textOf(minutesLeft(words, fraction)).replaceFirstChar { it.uppercase() }

    Box(contentAlignment = Alignment.TopCenter) {
        Text(longest, style = SiteText.hand, textAlign = TextAlign.Center, modifier = Modifier.alpha(0f).clearAndSetSemantics {})
        Text(left, style = SiteText.hand, color = Site.colours.muted, textAlign = TextAlign.Center)
    }
}

@Composable
private fun TurnButton(forward: Boolean, label: String, enabled: Boolean, onClick: () -> Unit) {
    (val paper, val ink, val hardShadow, val radish) = Site.colours
    val raised = if (forward && enabled) Modifier.hardShadow(CircleShape, hardShadow) else Modifier

    Canvas(
        raised
            .size(48.dp)
            .alpha(if (enabled) 1f else 0.55f)
            .inkBorder(CircleShape, ink)
            .clip(CircleShape)
            .background(if (forward) radish else paper)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .semantics { contentDescription = label },
    ) {
        val unit = arrowSize.toPx() / ARROW_BOX
        val corner = Offset(center.x - arrowSize.toPx() / 2, center.y - arrowSize.toPx() / 2)
        val from = if (forward) 5 else 9
        val tip = if (forward) 10 else 4
        val arrow = Path().apply {
            moveTo(corner.x + from * unit, corner.y + 2 * unit)
            lineTo(corner.x + tip * unit, corner.y + 7 * unit)
            lineTo(corner.x + from * unit, corner.y + 12 * unit)
        }

        drawPath(arrow, ink, style = Stroke(2 * unit, cap = StrokeCap.Round, join = StrokeJoin.Round))
    }
}

@Composable
private fun PageJump(pages: Int, onClose: () -> Unit, onGo: (Int) -> Unit) {
    val typed = rememberTextFieldState()
    val field = remember { FocusRequester() }
    var refused by remember { mutableStateOf<String?>(null) }

    LaunchedEffect(Unit) {
        field.requestFocus()
    }

    fun go() {
        val page = typed.text.toString().trim().toIntOrNull()

        if (page == null || page !in 1..pages) {
            refused = typed.text.toString()
        } else {
            onGo(page)
        }
    }

    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton(stringResource(R.string.story_go), ::go) },
        dismissButton = { SiteButton(stringResource(R.string.cancel), onClose, primary = false) },
        text = {
            SiteField(
                label = stringResource(R.string.story_go_to_page, pages),
                state = typed,
                modifier = Modifier.focusRequester(field),
                problem = if (refused == typed.text.toString()) stringResource(R.string.story_pick_a_page, pages) else null,
                keyboard = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = ImeAction.Go),
                onDone = ::go,
            )
        },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}

@Composable
private fun ColumnScope.ScrolledBody(
    story: StoryDetailDto,
    number: Int,
    parts: List<Part>?,
    style: TextStyle,
    lineWidth: Dp?,
    turns: Turns,
    part: Int,
    onPart: (Int) -> Unit,
    comments: ReaderComments,
    onEnd: () -> Unit,
    onChapter: (Int, Boolean) -> Unit,
    onStory: () -> Unit,
) {
    (val words, val hasPrev, val hasNext) = turns
    val paper = Modifier.weight(1f).fillMaxWidth().ruledPaper(margin = paperMargin, top = false, bottom = false)

    if (parts == null) {
        Box(paper.padding(start = paperStart, top = paperTop, end = paperEnd)) {
            Text(stringResource(R.string.story_loading_chapter), color = Site.colours.muted)
        }
        ScrollFooter(storyProgress(number, story.chapterCount, 0f), words, 0f)
        return
    }

    val list = rememberLazyListState(initialFirstVisibleItemIndex = part)
    val fraction by remember(list) { derivedStateOf { list.fractionSeen() } }
    val column = if (lineWidth == null) Modifier else Modifier.widthIn(max = lineWidth)

    LaunchedEffect(list) {
        snapshotFlow { list.firstVisibleItemIndex }.collect(onPart)
    }
    LaunchedEffect(list) {
        snapshotFlow { !list.canScrollForward && list.layoutInfo.totalItemsCount > 0 }.filter { it }.collect { onEnd() }
    }

    LazyColumn(
        state = list,
        contentPadding = PaddingValues(start = paperStart, top = paperTop, end = paperEnd, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        modifier = paper,
    ) {
        items(parts) { item ->
            PartView(item, style, column)
        }
        if (story.status != DRAFT) {
            item {
                (val row, val count, val open) = comments

                CommentsLink(row, count, open, column)
            }
        }
        item {
            FlowRow(
                horizontalArrangement = Arrangement.spacedBy(12.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
                modifier = column.fillMaxWidth().padding(vertical = 12.dp),
            ) {
                if (hasNext) {
                    SiteButton(stringResource(R.string.story_next_chapter), { onChapter(number + 1, false) })
                } else {
                    SiteButton(stringResource(R.string.story_back_to_the_story), onStory)
                }
                if (hasPrev) {
                    SiteButton(stringResource(R.string.story_previous_chapter), { onChapter(number - 1, false) }, primary = false)
                }
            }
        }
    }
    ScrollFooter(storyProgress(number, story.chapterCount, fraction), words, fraction)
}

@Composable
private fun ScrollFooter(progress: Float, words: Int, fraction: Float) {
    (val page, val ink) = Site.colours

    Column(
        horizontalAlignment = Alignment.CenterHorizontally,
        modifier = Modifier
            .fillMaxWidth()
            .background(page)
            .drawBehind { drawLine(ink, Offset.Zero, Offset(size.width, 0f), 2.dp.toPx()) }
            .navigationBarsPadding()
            .padding(horizontal = 16.dp, vertical = 10.dp),
    ) {
        ReadingWave(progress)
        TimeLeft(words, fraction)
    }
}
