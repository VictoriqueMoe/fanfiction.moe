package moe.fanfiction.app.world

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import moe.fanfiction.app.ui.SiteSheet
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import java.time.Instant
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemDialog
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.browse.storyCards
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.CommentsLink
import moe.fanfiction.app.follow.FollowButton
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.PairingRowDto
import moe.fanfiction.app.net.dto.StoryDto
import moe.fanfiction.app.paging.PagedState
import moe.fanfiction.app.paging.countLine
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.people.ReportSheet
import moe.fanfiction.app.people.ReportTarget
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.joinerOf
import moe.fanfiction.app.story.linked
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.SiteToggle
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.ruledPaper
import moe.fanfiction.app.ui.textOf

private val sides = Modifier.padding(horizontal = 14.dp)
private val spaced = sides.padding(bottom = 16.dp)

@Composable
fun CharacterScreen(
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onMoved: (Destination) -> Unit,
    model: CharacterViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    val stories by model.appearsIn.collectAsStateWithLifecycle()
    val pairings by model.pairings.collectAsStateWithLifecycle()
    (val character, val backstory, val fandom, val memberId, val follow, val hasPairings, val pairingSearch, val busy, val actionProblem, val problem) = state
    (val canonAsked, val canonProblem, val movedTo) = state
    val member = memberId != null
    val showsPairings = member && (hasPairings || pairingSearch.isNotEmpty() || pairings.problem != null)
    val noStories = stringResource(R.string.world_no_stories)

    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        model.shown()
    }

    LaunchedEffect(movedTo) {
        movedTo?.let { onMoved(Destination.Character(it)) }
    }

    if (actionProblem != null) {
        ProblemDialog(stringResource(R.string.world_not_changed), actionProblem, model::problemSeen)
    }
    ReportSheet(model.reporting)
    if (canonAsked && character != null) {
        MakeCanon(character.name, fandom?.name ?: stringResource(R.string.world_the_fandom), busy, canonProblem, model)
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(character?.name ?: stringResource(R.string.world_character), Site.colours.mint, onBack, crumb = fandom?.name.orEmpty()) {
            follow?.let { FollowButton(it) }
            if (member && character?.canEdit == true) {
                SiteButton(stringResource(R.string.world_edit_profile), { onOpen(Destination.EditCharacter(character.id)) }, primary = false, small = true)
            }
            if (member && character?.canMakeCanon == true) {
                SiteButton(stringResource(R.string.world_is_canon), { model.askCanon(true) }, primary = false, small = true)
            }
        }
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            when {
                problem != null && character == null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                character == null -> item { Text(stringResource(R.string.loading), color = Site.colours.muted, modifier = sides) }
                else -> {
                    item(key = "about") { About(character, fandom, member) }
                    backstorySheet(character, backstory)
                    relationshipSheet(character)
                    if (showsPairings) {
                        pairingSheet(character.name, pairings, pairingSearch, busy, model)
                    }
                    if (backstory.isEmpty() && character.relationships.isEmpty() && !character.detailsLoading && !showsPairings) {
                        item(key = "nothing") {
                            Text(
                                text = stringResource(if (character.canEdit) R.string.world_no_profile_owner else R.string.world_no_profile),
                                color = Site.colours.muted,
                                modifier = spaced,
                            )
                        }
                    }
                    item(key = "comments") {
                        CommentsLink(stringResource(R.string.world_comments), null, { onOpen(Destination.Comments(CommentKind.Character, character.id, title = character.name)) }, spaced)
                    }
                    if (member && !character.canEdit) {
                        item(key = "report") {
                            TextButton(stringResource(R.string.world_report_character), { model.reporting.open(ReportTarget("character", character.id, R.string.people_what_character)) }, spaced)
                        }
                    }
                    appearsIn(stories, noStories, model, onOpen, onLogIn)
                }
            }
        }
    }
}

@Composable
private fun MakeCanon(name: String, fandom: String, busy: Boolean, problem: Words?, model: CharacterViewModel) {
    SiteSheet(stringResource(R.string.world_make_canon_question, name), { model.askCanon(false) }) {
        Text(stringResource(R.string.world_make_canon_what, name, fandom))
        Text(stringResource(R.string.world_make_canon_checked, fandom, name))
        if (problem != null) {
            Text(textOf(problem), color = Site.colours.danger)
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(stringResource(R.string.world_make_canon), model::makeCanon, enabled = !busy)
            SiteButton(stringResource(R.string.world_keep_oc), { model.askCanon(false) }, primary = false)
        }
    }
}

@Composable
private fun About(character: CharacterProfileDto, fandom: FandomDto?, member: Boolean) {
    (val name, val aliases, val description, val imageUrl, val imageCredit, val imageSourceUrl, val detailsLoading) = character
    var naming by rememberSaveable { mutableStateOf(false) }
    val about = remember(description) { richText(description, BuildConfig.BASE_URL, findLinks = true) }
    val credit = listOf(
        Word(stringResource(R.string.world_picture_credit)),
        Word(imageCredit, imageSourceUrl.ifEmpty { null }),
        Word(stringResource(R.string.world_via_commons)),
    )

    Column(spaced, verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Portrait(imageUrl, name, 124.dp, caption = name)
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(linked(originWords(character)))
                if (fandom != null) {
                    Text(linked(listOf(Word(stringResource(R.string.world_from)), Word(fandom.name, fandomPath(fandom)))), style = SiteText.small)
                }
                if (aliases.isNotEmpty()) {
                    TextButton(
                        text = if (naming) stringResource(R.string.world_hide_names) else textOf(pluralWords(R.plurals.world_also_known_as, aliases.size)),
                        onClick = { naming = !naming },
                    )
                }
                if (naming) {
                    Text(aliases.joinToString(", "), style = SiteText.small)
                }
            }
        }
        if (imageUrl.isNotEmpty() && imageCredit.isNotEmpty()) {
            Text(linked(credit), style = SiteText.small, color = Site.colours.muted)
        }
        for (block in about) {
            BlockView(block, SiteText.hand)
        }
        if (detailsLoading && character.backstory.isEmpty()) {
            Text(
                stringResource(if (member) R.string.world_looking_up else R.string.world_being_looked_up, name),
                style = SiteText.small,
            )
        }
    }
}

@Composable
private fun SheetPart(top: Boolean = false, bottom: Boolean = false, content: @Composable ColumnScope.() -> Unit) {
    Column(
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = (if (bottom) spaced else sides)
            .fillMaxWidth()
            .ruledPaper(margin = 22.dp, top = top, bottom = bottom)
            .padding(start = 34.dp, end = 14.dp, top = if (top) 12.dp else 8.dp, bottom = if (bottom) 14.dp else 0.dp),
        content = content,
    )
}

private fun LazyListScope.backstorySheet(character: CharacterProfileDto, blocks: List<Block>) {
    if (blocks.isEmpty()) {
        return
    }

    item(key = "backstory") {
        SheetPart(top = true) {
            Text(stringResource(if (character.isOriginal) R.string.world_backstory else R.string.world_about), style = SiteText.heading, modifier = Modifier.semantics { heading() })
        }
    }
    itemsIndexed(blocks) { index, block ->
        SheetPart(bottom = index == blocks.lastIndex) {
            BlockView(block, SiteText.body)
        }
    }
}

private fun LazyListScope.relationshipSheet(character: CharacterProfileDto) {
    (val name, val relationships) = character

    if (relationships.isEmpty()) {
        return
    }

    item(key = "relationships") {
        SheetPart(top = true, bottom = true) {
            Text(stringResource(R.string.world_relationships), style = SiteText.heading, modifier = Modifier.semantics { heading() })
            for (relationship in relationships) {
                Text(linked(relationshipWords(relationship, name)))
            }
        }
    }
}

private fun LazyListScope.pairingSheet(name: String, pairings: PagedState<PairingRowDto>, searched: String, busy: Boolean, model: CharacterViewModel) {
    (val items, val loading, val problem) = pairings

    item(key = "pairings") {
        val search = rememberTextFieldState(searched)

        SheetPart(top = true) {
            Text(stringResource(R.string.world_in_stories_with), style = SiteText.heading, modifier = Modifier.semantics { heading() })
            Text(stringResource(R.string.world_follow_relationship_hint), style = SiteText.small)
            SearchBox(stringResource(R.string.world_search_pairings, name), search, model::searchPairings)
        }
    }
    items(items, key = { "pairing ${it.partnerId} ${it.kind}" }) { pairing ->
        SheetPart {
            PairingRow(name, pairing, busy) { model.togglePairing(pairing) }
        }
    }
    item(key = "pairings end") {
        SheetPart(bottom = true) {
            when {
                problem != null -> TextButton(stringResource(R.string.world_pairings_not_loaded), model.pairingList::retry)
                loading -> Text(stringResource(R.string.loading), color = Site.colours.muted)
                items.isEmpty() && searched.isEmpty() -> Text(stringResource(R.string.world_nobody_yet))
                items.isEmpty() -> Text(stringResource(R.string.world_nothing_matches, searched))
                pairings.hasMore -> SiteButton(stringResource(R.string.world_show_more), model.pairingList::loadMore, primary = false)
            }
        }
    }
}

@Composable
private fun PairingRow(name: String, pairing: PairingRowDto, busy: Boolean, onToggle: () -> Unit) {
    (val partnerId, val partnerName, val kind, val storyCount, val hiddenCount, val following) = pairing
    (val muted, val rule) = Site.colours
    val action = stringResource(if (following) R.string.world_following else R.string.world_follow)
    val joiner = textOf(joinerOf(kind))
    val described = stringResource(R.string.world_pairing_action, action, name, joiner, partnerName)

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier.fillMaxWidth().dashedLine(rule).padding(top = 10.dp),
    ) {
        Column(Modifier.weight(1f)) {
            Text(linked(listOf(Word(joiner.trim() + " "), Word(partnerName, "/characters/$partnerId"))))
            Text(textOf(shownAndHidden(pluralWords(R.plurals.stories, storyCount), hiddenCount)), style = SiteText.hand, color = muted)
        }
        SiteToggle(action, following, onToggle, Modifier.semantics { contentDescription = described }, enabled = !busy)
    }
}

private fun LazyListScope.appearsIn(stories: PagedState<StoryDto>, empty: String, model: CharacterViewModel, onOpen: (Destination) -> Unit, onLogIn: () -> Unit) {
    item(key = "appears") {
        Column(spaced) {
            Text(stringResource(R.string.world_appears_in), style = SiteText.heading, modifier = Modifier.semantics { heading() })
            if (stories.next > 0 || stories.finished) {
                Text(textOf(countLine(stories, R.plurals.stories)), style = SiteText.hand)
            }
        }
    }
    storyCards(stories, Instant.now(), onOpen, spaced)
    listEnd(stories, empty, model.storyList::loadMore, model.storyList::retry, onLogIn, sides)
}
