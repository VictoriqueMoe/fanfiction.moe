package moe.fanfiction.app.story

import android.text.format.Formatter
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemDialog
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.follow.FollowButton
import moe.fanfiction.app.net.dto.InspirationDto
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.offline.Download
import moe.fanfiction.app.offline.DownloadedMark
import moe.fanfiction.app.offline.DownloadedSign
import moe.fanfiction.app.offline.ExportFormat
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.offline.anyoneMayDownload
import moe.fanfiction.app.offline.downloadButton
import moe.fanfiction.app.offline.downloadedOn
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countLine
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.people.ReportSheet
import moe.fanfiction.app.people.ReportTarget
import moe.fanfiction.app.shelf.BookmarkSheet
import moe.fanfiction.app.shelf.BookmarkTarget
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.ui.BackPage
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.Polaroid
import moe.fanfiction.app.ui.RatingStamp
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SiteToggle
import moe.fanfiction.app.ui.Stamp
import moe.fanfiction.app.ui.StateScreen
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.TapedNote
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.write.SeriesPicker
import moe.fanfiction.app.write.SeriesToolsViewModel
import moe.fanfiction.app.write.StoryRemovalDialog
import moe.fanfiction.app.write.removalButton
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.ratingNames
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

const val DRAFT = "draft"
const val MEMBERS_ONLY = "registered"
private const val LINK_ONLY = "unlisted"
private val sides = Modifier.padding(horizontal = 16.dp)

@Composable
fun StoryScreen(
    onOpen: (Destination) -> Unit,
    onRead: (Int) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onRemoved: (String?) -> Unit,
    model: StoryViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()

    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        model.shown()
    }

    when (val now = state) {
        StoryState.Loading -> BackPage(onBack) { Text(stringResource(R.string.story_loading_story), color = Site.colours.muted) }
        is StoryState.Failed -> BackPage(onBack) { ProblemView(now.problem, model::load, onLogIn) }
        is StoryState.AskAdult -> AdultQuestion(now.rating, model::answerAdult, onBack)
        is StoryState.Showing -> {
            StoryPage(now.story, now.memberId, model, onOpen, onRead, onBack, onLogIn)
            StoryRemovalDialog(model.removal, now.story, now.memberId != null && now.story.author?.id == now.memberId, onRemoved)
        }
    }
}

@Composable
fun AdultQuestion(rating: String, onYes: () -> Unit, onBack: () -> Unit) {
    StateScreen(
        title = stringResource(R.string.story_rated, ratingNames[rating]?.let { stringResource(it) }.orEmpty()),
        text = stringResource(R.string.story_adult_warning),
    ) {
        SiteButton(stringResource(R.string.story_adult_yes), onYes)
        SiteButton(stringResource(R.string.story_go_back), onBack, primary = false)
    }
}

@Composable
private fun StoryPage(
    story: StoryDetailDto,
    memberId: String?,
    model: StoryViewModel,
    onOpen: (Destination) -> Unit,
    onRead: (Int) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
) {
    val action by model.action.collectAsStateWithLifecycle()
    val inspired by model.inspired.collectAsStateWithLifecycle()
    val languages by model.languages.collectAsStateWithLifecycle()
    val saved by model.saved.collectAsStateWithLifecycle()
    var marking by rememberSaveable { mutableStateOf(false) }
    val list = rememberLazyListState()
    val member = memberId != null
    val mine = member && story.author?.id == memberId
    val place = remember(story) { placeIn(story) }
    val language = languages.firstOrNull { it.code == story.language }?.name.orEmpty()
    val facts = remember(story, language) { storyFacts(story, language) }
    (val busy, val problem) = action

    if (problem != null) {
        ProblemDialog(textOf(problem.what), problem.error, model::problemSeen)
    }
    (val download, val downloadProblem = problem, val fromPhone = shown) = saved

    if (downloadProblem != null) {
        ProblemDialog(stringResource(R.string.story_not_downloaded), downloadProblem, model::downloadProblemSeen)
    }
    BookmarkSheet(model.bookmarking)
    ReportSheet(model.reporting)

    Column(Modifier.fillMaxSize()) {
        Box(Modifier.weight(1f)) {
            LazyColumn(Modifier.fillMaxSize(), list, contentPadding = PaddingValues(bottom = 24.dp)) {
                item(key = "top") { StoryTop(story, place, member, mine, busy, model, onOpen, onRead, onBack) }
                if (download != null && fromPhone) {
                    item(key = "offline") {
                        TapedNote(Modifier.padding(start = 16.dp, end = 16.dp, bottom = 14.dp)) {
                            Text(stringResource(R.string.story_offline_copy, downloadedOn(download.downloadedAt)), style = SiteText.small)
                        }
                    }
                }
                item(key = "about") { StoryAbout(story, facts) }
                if (member && !story.viewerBlocked && !mine && !fromPhone) {
                    item(key = "shelf") { ShelfButtons(story, busy, model) }
                }
                if (story.status != DRAFT) {
                    item(key = "comments") {
                        val onChapters = story.chapters.sumOf { it.commentCount }

                        Column(sides.padding(top = 16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            CommentsLink(stringResource(R.string.story_comments), maxOf(0, story.commentCount - onChapters), { onOpen(Destination.Comments(CommentKind.Story, story.id)) })
                            if (onChapters > 0) {
                                Text(textOf(words(R.string.story_comments_on_chapters, pluralWords(R.plurals.comments, onChapters))), style = SiteText.hand, color = Site.colours.muted)
                            }
                        }
                    }
                }
                item(key = "chapters") { ChaptersHead(story, place, member, marking) { marking = !marking } }
                chapterRows(story, place, marking && member, busy, onRead, model::markRead, model::markUnread) { number ->
                    onOpen(Destination.EditChapter(story.id, number))
                }
                afterChapters(story, inspired, model, onLogIn)
            }
            StatusBarCover(list, Site.colours.page)
        }
        ReadBar(story, place, saved, mine, model, onOpen, onRead)
    }
}

@Composable
private fun StoryTop(
    story: StoryDetailDto,
    place: Place,
    member: Boolean,
    mine: Boolean,
    busy: Boolean,
    model: StoryViewModel,
    onOpen: (Destination) -> Unit,
    onRead: (Int) -> Unit,
    onBack: () -> Unit,
) {
    val address = story.coverThumbnailUrl ?: story.coverImageUrl
    var cover by remember(address) { mutableStateOf(address) }
    val shown = cover

    Column(Modifier.statusBarsPadding().padding(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        FlowRow(horizontalArrangement = Arrangement.SpaceBetween, modifier = Modifier.fillMaxWidth()) {
            SiteButton(stringResource(R.string.back), onBack, primary = false)
            MoreButton(story, place, member, mine, busy, model, onOpen, onRead)
        }
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Column(Modifier.weight(1f)) {
                Text(linked(fandomWords(story)), style = SiteText.hand, color = Site.colours.muted)
                Text(story.title, style = SiteText.title, modifier = Modifier.semantics { heading() })
                Text(linked(byWords(story.author, story.anonymous)))
                if (story.visibility == MEMBERS_ONLY) {
                    Text(stringResource(R.string.story_members_only), style = SiteText.hand, color = Site.colours.muted)
                }
            }
            if (shown == null) {
                RatingStamp(story.rating, Modifier.padding(top = 10.dp), large = true)
            } else {
                Box {
                    Polaroid(shown, 100.dp, Modifier.padding(start = 24.dp, end = 4.dp, top = 4.dp, bottom = 14.dp), onFailed = { cover = null })
                    RatingStamp(story.rating, Modifier.align(Alignment.BottomStart), large = true)
                }
            }
        }
        if (story.status == DRAFT) {
            Stamp(stringResource(R.string.story_draft_stamp))
        } else if (mine && story.visibility == LINK_ONLY) {
            Stamp(stringResource(R.string.story_link_only))
        }
        if (story.id in LocalDownloaded.current) {
            DownloadedMark()
        }
    }
}

private fun fandomWords(story: StoryDetailDto): List<Word> {
    val fandoms = story.categories.map { (val id, val name) -> Word(name, "/categories/$id") }

    return if (fandoms.isEmpty()) {
        listOf(Word(words(R.string.story_no_fandom), Destination.NoFandom.path))
    } else {
        fandoms.flatMapIndexed { index, fandom -> if (index == 0) listOf(fandom) else listOf(Word(words(R.string.story_fandoms_between)), fandom) }
    }
}

private fun byWords(author: UserDto?, anonymous: Boolean): List<Word> {
    val writer = Word(writerName(author), author?.let { "/users/${it.username}" })

    return listOf(Word(words(R.string.story_by)), writer, Word(if (anonymous && author != null) words(R.string.story_posted_anonymously_after) else Said("")))
}

@Composable
private fun MoreButton(
    story: StoryDetailDto,
    place: Place,
    member: Boolean,
    mine: Boolean,
    busy: Boolean,
    model: StoryViewModel,
    onOpen: (Destination) -> Unit,
    onRead: (Int) -> Unit,
) {
    var open by rememberSaveable { mutableStateOf(false) }
    var forgetting by rememberSaveable { mutableStateOf(false) }
    var adding by rememberSaveable { mutableStateOf(false) }
    val canStartAgain = place.next > 1
    val canFinish = member && story.chapters.isNotEmpty() && !place.finished
    val canForget = member && place.readThrough > 0

    val canReport = member && !mine
    val canReadWhole = story.chapters.size > 1
    val removesAny by model.removesAny.collectAsStateWithLifecycle()
    val canRemove = mine || removesAny

    if (!canStartAgain && !canReadWhole && !canFinish && !canForget && !canReport && !story.canEdit && !story.canAddChapter && !canRemove) {
        return
    }

    fun choose(act: () -> Unit) {
        open = false
        if (!busy) {
            act()
        }
    }

    if (adding) {
        SeriesPicker(story.id, hiltViewModel<SeriesToolsViewModel>()) { adding = false }
    }
    if (forgetting) {
        ConfirmDialog(
            text = stringResource(R.string.story_unread_question),
            yes = stringResource(R.string.story_mark_as_unread),
            no = stringResource(R.string.story_keep_my_place),
            onYes = {
                forgetting = false
                model.forgetReading()
            },
            onNo = { forgetting = false },
        )
    }
    if (open) {
        SiteSheet(stringResource(R.string.more), { open = false }) {
            Column {
                if (canStartAgain) {
                    MenuRow(stringResource(R.string.story_start_from_first)) { choose { onRead(1) } }
                }
                if (canReadWhole) {
                    MenuRow(stringResource(R.string.story_read_on_one_page)) { choose { onOpen(Destination.WholeStory(story.id)) } }
                }
                if (canFinish) {
                    MenuRow(stringResource(R.string.story_mark_as_read)) { choose { model.markRead(story.chapterCount) } }
                }
                if (canForget) {
                    MenuRow(stringResource(R.string.story_mark_as_unread)) { choose { forgetting = true } }
                }
                if (story.canEdit) {
                    MenuRow(stringResource(R.string.story_edit_story_info)) { choose { onOpen(Destination.EditStory(story.id)) } }
                }
                if (story.canAddChapter) {
                    MenuRow(stringResource(R.string.story_add_chapter)) { choose { onOpen(Destination.AddChapter(story.id)) } }
                }
                if (canReport) {
                    MenuRow(stringResource(R.string.report)) { choose { model.reporting.open(ReportTarget("fanfic", story.id, R.string.people_what_story)) } }
                }
                if (mine && !story.anonymous) {
                    MenuRow(stringResource(R.string.story_add_to_series)) { choose { adding = true } }
                }
                if (canRemove) {
                    MenuRow(textOf(removalButton(mine))) { choose { model.removal.ask(true) } }
                }
            }
        }
    }

    SiteButton(stringResource(R.string.more), { open = true }, primary = false)
}

@Composable
private fun StoryAbout(story: StoryDetailDto, facts: List<Fact>) {
    val summary = remember(story.summary) { richText(story.summary, BuildConfig.BASE_URL, findLinks = true) }

    Column(sides, verticalArrangement = Arrangement.spacedBy(14.dp)) {
        for (block in summary) {
            BlockView(block, SiteText.body)
        }
        StoryFacts(facts)
    }
}

@Composable
private fun ShelfButtons(story: StoryDetailDto, busy: Boolean, model: StoryViewModel) {
    (val id, val title, val allowKudos, val viewerKudos, val kudosCount, val viewerBookmark) = story

    FlowRow(
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = sides.padding(top = 16.dp),
    ) {
        if (allowKudos) {
            SiteToggle(
                text = stringResource(if (viewerKudos) R.string.story_kudos_left else R.string.story_kudos, counted(kudosCount)),
                on = viewerKudos,
                onToggle = model::toggleKudos,
                enabled = !busy,
            )
        }
        SiteToggle(
            text = stringResource(if (viewerBookmark == null) R.string.story_bookmark else R.string.story_bookmarked),
            on = viewerBookmark != null,
            onToggle = { model.bookmarking.open(BookmarkTarget(id, title, viewerBookmark)) },
        )
        FollowButton(model.follow)
    }
}

@Composable
private fun ChaptersHead(story: StoryDetailDto, place: Place, member: Boolean, marking: Boolean, onMarking: () -> Unit) {
    Column(sides.padding(top = 18.dp, bottom = 8.dp)) {
        FlowRow(
            horizontalArrangement = Arrangement.SpaceBetween,
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Text(stringResource(R.string.story_chapters), style = SiteText.heading, modifier = Modifier.semantics { heading() })
            if (place.started) {
                Stamp(if (place.finished) stringResource(R.string.story_mark_read) else stringResource(R.string.story_up_to_of, place.next, story.chapterCount))
            }
        }
        if (story.chapters.isEmpty()) {
            Text(stringResource(R.string.story_no_chapters))
        } else if (member) {
            TextButton(stringResource(if (marking) R.string.story_done_marking else R.string.story_mark_chapters), onMarking)
        }
    }
}

private fun LazyListScope.afterChapters(
    story: StoryDetailDto,
    inspired: PagedState<InspirationDto>,
    model: StoryViewModel,
    onLogIn: () -> Unit,
) {
    if (story.notes.isNotEmpty()) {
        item(key = "note") { WriterNote(story) }
    }
    if (story.inspiredBy.isNotEmpty()) {
        item(key = "related") {
            Column(sides.padding(top = 20.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(stringResource(R.string.story_related), style = SiteText.heading, modifier = Modifier.semantics { heading() })
                for (source in story.inspiredBy) {
                    Text(linked(listOf(Word(words(R.string.story_inspired_by))) + inspirationWords(source)))
                }
            }
        }
    }
    if (inspired.total + inspired.hidden > 0 || inspired.problem != null) {
        item(key = "inspired") {
            Column(sides.padding(top = 20.dp, bottom = 4.dp)) {
                Text(stringResource(R.string.story_inspired_by_this), style = SiteText.heading, modifier = Modifier.semantics { heading() })
                if (inspired.next > 0) {
                    Text(textOf(countLine(inspired, R.plurals.stories)), style = SiteText.hand)
                }
            }
        }
        items(inspired.items, key = { "inspired ${it.id}" }) { found ->
            Text(linked(inspirationWords(found)), modifier = sides.padding(vertical = 5.dp))
        }
        listEnd(inspired, empty = "", onMore = model.inspiredList::loadMore, onRetry = model.inspiredList::retry, onLogIn = onLogIn, modifier = sides)
    }
}

private fun inspirationWords(story: InspirationDto): List<Word> {
    (val id, val title, val author, val anonymous) = story

    return listOf(Word(title, "/stories/$id"), Word(" ")) + byWords(author, anonymous)
}

@Composable
private fun WriterNote(story: StoryDetailDto) {
    val notes = remember(story.notes) { richText(story.notes, BuildConfig.BASE_URL, findLinks = true) }

    TapedNote(Modifier.padding(16.dp)) {
        Text(stringResource(R.string.story_writer_note), style = SiteText.hand)
        for (block in notes) {
            BlockView(block, SiteText.small)
        }
    }
}

@Composable
private fun ReadBar(
    story: StoryDetailDto,
    place: Place,
    saved: Saved,
    mine: Boolean,
    model: StoryViewModel,
    onOpen: (Destination) -> Unit,
    onRead: (Int) -> Unit,
) {
    (val started, val finished, val next) = place
    (val download, val downloading = busy, val fromPhone = shown, val exporting) = saved
    var choosing by rememberSaveable(download != null) { mutableStateOf(false) }
    val canDownload = (mine || anyoneMayDownload(story)) && !fromPhone
    val pickers = ExportFormat.entries.associateWith { format ->
        key(format) {
            rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument(format.mime)) { target ->
                if (target != null) {
                    model.export(story.title, format, target)
                }
            }
        }
    }

    fun pick(format: ExportFormat) {
        pickers.getValue(format).launch(model.exportName(story.title, format))
    }

    if (choosing && download == null && canDownload) {
        DownloadChoices(model, ::pick, onClose = { choosing = false })
    }

    if (choosing && download != null) {
        DownloadedSheet(
            download = download,
            canDownload = canDownload,
            model = model,
            onShowAll = { onOpen(Destination.Shelf(ShelfTab.Downloads.address)) },
            onExport = ::pick,
            onClose = { choosing = false },
        )
    }

    BarButtons(Modifier.background(Site.colours.paper).navigationBarsPadding().padding(start = 16.dp, end = 19.dp, top = 12.dp, bottom = 12.dp)) {
        SiteButton(
            text = when {
                finished -> stringResource(R.string.story_read_again)
                started -> stringResource(R.string.story_read_chapter, next)
                else -> stringResource(R.string.story_start_reading)
            },
            onClick = { onRead(next) },
            enabled = story.chapters.isNotEmpty(),
        )
        if (download != null || canDownload) {
            SiteButton(
                text = textOf(downloadButton(download, downloading, exporting, canDownload)),
                onClick = { choosing = true },
                primary = false,
                enabled = !downloading && !exporting,
                fill = Site.colours.mint.takeIf { download != null },
                sign = if (download == null) null else ({ DownloadedSign() }),
            )
        }
    }
}

@Composable
private fun BarButtons(modifier: Modifier, content: @Composable () -> Unit) {
    Layout(content, modifier.fillMaxWidth()) { buttons, constraints ->
        val across = 10.dp.roundToPx()
        val down = 8.dp.roundToPx()
        val wanted = buttons.drop(1).sumOf { it.maxIntrinsicWidth(constraints.maxHeight) + across }
        val inOneRow = buttons.first().maxIntrinsicWidth(constraints.maxHeight) + wanted <= constraints.maxWidth
        val placed = buttons.mapIndexed { index, button ->
            val width = when {
                !inOneRow -> constraints.maxWidth
                index == 0 -> constraints.maxWidth - wanted
                else -> button.maxIntrinsicWidth(constraints.maxHeight)
            }

            button.measure(Constraints.fixedWidth(width))
        }
        val height = if (inOneRow) placed.maxOf { it.height } else placed.sumOf { it.height } + down * (placed.size - 1)

        layout(constraints.maxWidth, height) {
            var x = 0
            var y = 0

            for (button in placed) {
                if (inOneRow) {
                    button.placeRelative(x, (height - button.height) / 2)
                    x += button.width + across
                } else {
                    button.placeRelative(0, y)
                    y += button.height + down
                }
            }
        }
    }
}

@Composable
private fun DownloadChoices(model: StoryViewModel, onExport: (ExportFormat) -> Unit, onClose: () -> Unit) {
    SiteSheet(stringResource(R.string.story_download), onClose) {
        Column {
            MenuRow(stringResource(R.string.story_download), stringResource(R.string.story_download_detail)) {
                onClose()
                model.download()
            }
            ExportRows(onExport, onClose)
        }
    }
}

@Composable
private fun DownloadedSheet(
    download: Download,
    canDownload: Boolean,
    model: StoryViewModel,
    onShowAll: () -> Unit,
    onExport: (ExportFormat) -> Unit,
    onClose: () -> Unit,
) {
    (val notice, val bytes, val downloadedAt, val changed) = download
    val size = Formatter.formatShortFileSize(LocalContext.current, bytes)

    SiteSheet(stringResource(R.string.story_downloaded), onClose) {
        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(stringResource(R.string.story_kept_since, downloadedOn(downloadedAt), size))
            if (changed) {
                Text(stringResource(R.string.story_changed_since), color = Site.colours.stamp)
            }
            Column {
                if (canDownload) {
                    MenuRow(stringResource(if (changed) R.string.story_update else R.string.story_download_again)) {
                        onClose()
                        model.download()
                    }
                }
                MenuRow(stringResource(R.string.story_remove_download)) {
                    onClose()
                    model.removeDownload()
                }
                MenuRow(stringResource(R.string.story_show_all_downloads)) {
                    onClose()
                    onShowAll()
                }
                if (canDownload) {
                    ExportRows(onExport, onClose)
                }
            }
            Text(notice, style = SiteText.small, color = Site.colours.muted)
        }
    }
}

@Composable
private fun ExportRows(onExport: (ExportFormat) -> Unit, onClose: () -> Unit) {
    for (format in ExportFormat.entries) {
        MenuRow(stringResource(R.string.story_export_as, format.label), stringResource(R.string.story_export_detail)) {
            onClose()
            onExport(format)
        }
    }
}
