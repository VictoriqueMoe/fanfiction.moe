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
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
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
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.paging.listEnd
import moe.fanfiction.app.paging.storiesShown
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
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.ruledPaper

private val sides = Modifier.padding(horizontal = 14.dp)
private val spaced = sides.padding(bottom = 16.dp)

@Composable
fun CharacterScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: CharacterViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val stories by model.appearsIn.collectAsStateWithLifecycle()
    val pairings by model.pairings.collectAsStateWithLifecycle()
    (val character, val backstory, val fandom, val memberId, val follow, val hasPairings, val pairingSearch, val busy, val actionProblem, val problem) = state
    val member = memberId != null
    val showsPairings = member && (hasPairings || pairingSearch.isNotEmpty() || pairings.problem != null)

    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        model.shown()
    }

    if (actionProblem != null) {
        ProblemDialog("That could not be changed.", actionProblem, model::problemSeen)
    }
    ReportSheet(model.reporting)

    Column(Modifier.fillMaxSize()) {
        PageHead(character?.name ?: "Character", Site.colours.mint, onBack, crumb = fandom?.name.orEmpty()) {
            follow?.let { FollowButton(it) }
        }
        LazyColumn(contentPadding = PaddingValues(top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            when {
                problem != null && character == null -> item { ProblemView(problem, model::load, onLogIn, sides) }
                character == null -> item { Text("Loading…", color = Site.colours.muted, modifier = sides) }
                else -> {
                    item(key = "about") { About(character, fandom, member) }
                    backstorySheet(character, backstory)
                    relationshipSheet(character)
                    if (showsPairings) {
                        pairingSheet(character.name, pairings, pairingSearch, busy, model)
                    }
                    if (backstory.isEmpty() && character.relationships.isEmpty() && !character.detailsLoading && !showsPairings) {
                        item(key = "nothing") { Text("No profile yet.", color = Site.colours.muted, modifier = spaced) }
                    }
                    item(key = "comments") {
                        CommentsLink("Comments", null, { onOpen(Destination.Comments(CommentKind.Character, character.id, title = character.name)) }, spaced)
                    }
                    if (member && !character.canEdit) {
                        item(key = "report") {
                            TextButton("Report this character", { model.reporting.open(ReportTarget("character", character.id, "character")) }, spaced)
                        }
                    }
                    appearsIn(stories, model, onOpen, onLogIn)
                }
            }
        }
    }
}

@Composable
private fun About(character: CharacterProfileDto, fandom: FandomDto?, member: Boolean) {
    (val name, val aliases, val description, val imageUrl, val imageCredit, val imageSourceUrl, val detailsLoading) = character
    var naming by rememberSaveable { mutableStateOf(false) }
    val about = remember(description) { richText(description, BuildConfig.BASE_URL, findLinks = true) }
    val credit = listOf(Word("Picture: "), Word(imageCredit, imageSourceUrl.ifEmpty { null }), Word(", via Wikimedia Commons"))

    Column(spaced, verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Portrait(imageUrl, name, 124.dp, caption = name)
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(linked(originWords(character)))
                if (fandom != null) {
                    Text(linked(listOf(Word("From "), Word(fandom.name, fandomPath(fandom)))), style = SiteText.small)
                }
                if (aliases.isNotEmpty()) {
                    TextButton(
                        text = if (naming) "Hide the other names" else "Also known as ${countOf(aliases.size, "other name", "other names")}",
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
                if (member) {
                    "Looking up $name's picture and description…"
                } else {
                    "$name's picture and description are being looked up, and will be here the next time you open this page."
                },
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
            Text(if (character.isOriginal) "Backstory" else "About", style = SiteText.heading, modifier = Modifier.semantics { heading() })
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
            Text("Relationships", style = SiteText.heading, modifier = Modifier.semantics { heading() })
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
            Text("In stories, with", style = SiteText.heading, modifier = Modifier.semantics { heading() })
            Text("Follow a relationship to be told here when a new story puts them together.", style = SiteText.small)
            SearchBox("Search who $name is with", search, model::searchPairings)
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
                problem != null -> TextButton("These could not be loaded. Try again", model::retryPairings)
                loading -> Text("Loading…", color = Site.colours.muted)
                items.isEmpty() && searched.isEmpty() -> Text("Nobody yet.")
                items.isEmpty() -> Text("Nothing matches “$searched”.")
                pairings.hasMore -> SiteButton("Show more", model::morePairings, primary = false)
            }
        }
    }
}

@Composable
private fun PairingRow(name: String, pairing: PairingRowDto, busy: Boolean, onToggle: () -> Unit) {
    (val partnerId, val partnerName, val kind, val storyCount, val hiddenCount, val following) = pairing
    (val muted, val rule) = Site.colours
    val action = if (following) "Following" else "Follow"

    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier.fillMaxWidth().dashedLine(rule).padding(top = 10.dp),
    ) {
        Column(Modifier.weight(1f)) {
            Text(linked(listOf(Word(joinerOf(kind).trim() + " "), Word(partnerName, "/characters/$partnerId"))))
            Text(storiesShown(storyCount, hiddenCount), style = SiteText.hand, color = muted)
        }
        SiteToggle(action, following, onToggle, Modifier.semantics { contentDescription = "$action $name${joinerOf(kind)}$partnerName" }, enabled = !busy)
    }
}

private fun LazyListScope.appearsIn(stories: PagedState<StoryDto>, model: CharacterViewModel, onOpen: (Destination) -> Unit, onLogIn: () -> Unit) {
    item(key = "appears") {
        Column(spaced) {
            Text("Appears in", style = SiteText.heading, modifier = Modifier.semantics { heading() })
            if (stories.next > 0 || stories.finished) {
                Text(countLine(stories, "story", "stories"), style = SiteText.hand)
            }
        }
    }
    storyCards(stories, Instant.now(), onOpen, spaced)
    listEnd(stories, "No stories yet.", model::moreStories, model::retryStories, onLogIn, sides)
}
