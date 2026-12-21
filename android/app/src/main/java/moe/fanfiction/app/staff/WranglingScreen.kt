package moe.fanfiction.app.staff

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.maxLengthReject
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.net.dto.SimilarDto
import moe.fanfiction.app.net.dto.WaitingCharacterDto
import moe.fanfiction.app.net.dto.WaitingFandomDto
import moe.fanfiction.app.paging.pagedItems
import moe.fanfiction.app.write.ENOUGH_TO_SEARCH
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.PickLine
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf

private enum class Panel { Approve, Fix, Reject }

private val lists = listOf(FANDOMS to R.string.wrangling_fandoms, CHARACTERS to R.string.wrangling_characters)
private val fandomFixes = listOf(
    "rename" to R.string.wrangling_rename,
    "media" to R.string.wrangling_media_type,
    "move" to R.string.wrangling_move_some_stories,
    "merge" to R.string.wrangling_merge_into_another_fandom,
)
private val characterFixes = listOf(
    "rename" to R.string.wrangling_rename,
    "move" to R.string.wrangling_move_to_another_fandom,
    "merge" to R.string.wrangling_merge_into_another_character,
)

@Composable
fun WranglingScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, onLogIn: () -> Unit, model: WranglingViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val fandoms by model.fandoms.collectAsStateWithLifecycle()
    val characters by model.characters.collectAsStateWithLifecycle()
    (val list, val search, val mediaTypes, val busy, val failed, val done) = state
    val typed = rememberTextFieldState(search)
    var opened by rememberSaveable { mutableStateOf<String?>(null) }
    var panel by rememberSaveable { mutableStateOf(Panel.Fix) }
    var seen by rememberSaveable { mutableStateOf(done) }
    val empty = if (search.isEmpty()) stringResource(R.string.wrangling_nothing_waiting) else stringResource(R.string.wrangling_nothing_matches, search)

    fun open(id: String, shown: Panel) {
        model.forget()
        panel = shown
        opened = id
    }

    LaunchedEffect(done) {
        if (done != seen) {
            seen = done
            opened = null
            model.forget()
        }
    }

    opened?.let { id ->
        val fandom = fandoms.items.firstOrNull { it.id == id }
        val character = characters.items.firstOrNull { it.id == id }

        when {
            fandom != null && panel == Panel.Fix -> FandomFix(fandom, state, model, { opened = null }, onOpen)
            fandom != null && panel == Panel.Reject -> FandomReject(fandom, state, model) { opened = null }
            character != null && panel == Panel.Approve -> CharacterApprove(character, state, model) { opened = null }
            character != null && panel == Panel.Fix -> CharacterFix(character, state, model) { opened = null }
            character != null && panel == Panel.Reject -> CharacterReject(character, state, model) { opened = null }
        }
    }

    Column(Modifier.fillMaxSize()) {
        PageHead(stringResource(R.string.wrangling_title), Site.colours.ice, onBack, crumb = stringResource(R.string.staff_back_office))
        LazyColumn(contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
            item(key = "top") {
                Column(Modifier.padding(bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(stringResource(R.string.wrangling_about))
                    SiteChoices(lists.map { [value, label] -> Choice(value, stringResource(label)) }, list, { chosen ->
                        if (chosen != list) {
                            typed.edit { replace(0, length, "") }
                            model.show(chosen)
                        }
                    })
                    SearchBox(
                        label = stringResource(if (list == FANDOMS) R.string.wrangling_search_fandoms else R.string.wrangling_search_characters),
                        text = typed,
                        onSearch = model::look,
                    )
                }
            }

            if (list == FANDOMS) {
                pagedItems(fandoms, { it.id }, empty, model::loadMore, model::retry, onLogIn) { fandom ->
                    (val id, val name, val similar) = fandom

                    Slip(name, textOf(stampOf(fandom)), textOf(fandomWords(fandom, mediaTypes)), similar, failureFor(failed, id).takeIf { opened == null }, {
                        onOpen(Destination.Fandom(id))
                    }, { onOpen(Destination.Fandom(it)) }) {
                        if (isWaiting(fandom)) {
                            SiteButton(stringResource(R.string.wrangling_approve), { model.approveFandom(id) }, small = true, enabled = !busy)
                        }
                        SiteButton(stringResource(R.string.wrangling_fix), { open(id, Panel.Fix) }, primary = false, small = true, enabled = !busy)
                        if (isWaiting(fandom)) {
                            SiteButton(stringResource(R.string.wrangling_reject), { open(id, Panel.Reject) }, primary = false, small = true, enabled = !busy)
                        }
                    }
                }
            } else {
                pagedItems(characters, { it.id }, empty, model::loadMore, model::retry, onLogIn) { character ->
                    (val id, val name, val similar) = character

                    Slip(name, stringResource(R.string.wrangling_to_review), textOf(characterWords(character)), similar, failureFor(failed, id).takeIf { opened == null }, {
                        onOpen(Destination.Character(id))
                    }, { onOpen(Destination.Character(it)) }) {
                        SiteButton(stringResource(R.string.wrangling_approve_as), { open(id, Panel.Approve) }, small = true, enabled = !busy)
                        SiteButton(stringResource(R.string.wrangling_fix), { open(id, Panel.Fix) }, primary = false, small = true, enabled = !busy)
                        SiteButton(stringResource(R.string.wrangling_reject), { open(id, Panel.Reject) }, primary = false, small = true, enabled = !busy)
                    }
                }
            }
        }
    }
}

@Composable
private fun Slip(
    name: String,
    stamp: String,
    words: String,
    similar: List<SimilarDto>,
    failed: Words?,
    onName: () -> Unit,
    onSimilar: (String) -> Unit,
    buttons: @Composable () -> Unit,
) {
    Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule).padding(vertical = 12.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        TextButton(name, onName)
        Text(stamp, style = SiteText.hand, color = Site.colours.muted)
        Text(words, style = SiteText.small)
        if (similar.isNotEmpty()) {
            Text(textOf(closeTo(similar)), style = SiteText.small)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                for ((val id, val name) in similar) {
                    TextButton(stringResource(R.string.wrangling_open, name), { onSimilar(id) })
                }
            }
        }
        if (failed != null) {
            Text(textOf(failed), color = Site.colours.danger)
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            buttons()
        }
    }
}

@Composable
private fun Failure(state: WranglingState, id: String) {
    failureFor(state.failed, id)?.let { Text(textOf(it), color = Site.colours.danger) }
}

@Composable
private fun FandomFinder(label: String, hint: String, without: String, quick: List<SimilarDto>, state: WranglingState, model: WranglingViewModel, onPick: (String, String) -> Unit) {
    (val found, val findProblem) = state
    val text = rememberTextFieldState()

    if (quick.isNotEmpty()) {
        Text(stringResource(R.string.wrangling_close_to), style = SiteText.small)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for ((val id, val name) in quick) {
                SiteButton(name, { onPick(id, name) }, primary = false, small = true)
            }
        }
    }
    SearchBox(label, text, { typed -> model.find(typed, without) })
    Hint(hint)
    if (findProblem) {
        Text(stringResource(R.string.wrangling_search_failed), color = Site.colours.danger)
    }
    if (!findProblem && found.isEmpty() && text.text.length >= ENOUGH_TO_SEARCH) {
        Text(stringResource(R.string.wrangling_no_fandom_found), color = Site.colours.muted)
    }
    for ((val id, val title, val parentTitle) in found) {
        PickLine(title, parentTitle.orEmpty(), { onPick(id, title) })
    }
}

@Composable
private fun FandomFix(fandom: WaitingFandomDto, state: WranglingState, model: WranglingViewModel, onClose: () -> Unit, onOpen: (Destination) -> Unit) {
    (val id, val name, val mediaType, val similar) = fandom
    var fix by rememberSaveable { mutableStateOf("rename") }
    var target by rememberSaveable { mutableStateOf<Pair<String, String>?>(null) }
    val renamed = rememberTextFieldState(name)

    SiteSheet(stringResource(R.string.wrangling_fix_name, name), onClose) {
        SiteChoices(fandomFixes.map { [value, label] -> Choice(value, stringResource(label)) }, fix, {
            fix = it
            target = null
        })
        when (fix) {
            "rename" -> {
                SiteField(stringResource(R.string.wrangling_new_name), renamed, limit = InputTransformation.maxLengthReject(WRANGLED_NAME_LENGTH))
                Hint(stringResource(R.string.wrangling_fandom_rename_hint))
                SiteButton(stringResource(R.string.wrangling_rename), { model.renameFandom(id, renamed.text.toString()) }, enabled = !state.busy && renamed.text.isNotBlank())
            }
            "media" -> SitePickOne(
                label = stringResource(R.string.wrangling_media_type),
                choices = state.mediaTypes.map { Choice(it.slug, it.name) },
                chosen = mediaType,
                onChoose = { chosen -> model.setMediaType(id, chosen) },
            )
            "move" -> {
                Text(stringResource(R.string.wrangling_move_stories_about))
                SiteButton(stringResource(R.string.wrangling_choose_the_stories), {
                    onClose()
                    onOpen(Destination.MoveStories(id))
                }, primary = false)
            }
            else -> target.let { picked ->
                if (picked == null) {
                    FandomFinder(
                        label = stringResource(R.string.wrangling_merge_into),
                        hint = stringResource(R.string.wrangling_fandom_merge_hint),
                        without = id,
                        quick = similar,
                        state = state,
                        model = model,
                    ) { intoId, intoName -> target = intoId to intoName }
                } else {
                    val [intoId, intoName] = picked

                    Text(stringResource(R.string.wrangling_merge_question, name, intoName))
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        SiteButton(stringResource(R.string.wrangling_merge), { model.mergeFandom(id, intoId) }, enabled = !state.busy)
                        SiteButton(stringResource(R.string.wrangling_pick_another), { target = null }, primary = false)
                    }
                }
            }
        }
        Failure(state, id)
    }
}

@Composable
private fun FandomReject(fandom: WaitingFandomDto, state: WranglingState, model: WranglingViewModel, onClose: () -> Unit) {
    (val id, val name, val storyCount, val similar) = fandom
    var target by rememberSaveable { mutableStateOf<Pair<String, String>?>(null) }

    SiteSheet(stringResource(R.string.wrangling_reject_name, name), onClose) {
        target.let { picked ->
            if (picked == null) {
                FandomFinder(
                    label = stringResource(R.string.wrangling_move_its_stories_to),
                    hint = stringResource(R.string.wrangling_fandom_reject_hint),
                    without = id,
                    quick = similar,
                    state = state,
                    model = model,
                ) { intoId, intoName -> target = intoId to intoName }
            } else {
                val [intoId, intoName] = picked

                Text(stringResource(R.string.wrangling_reject_and_move_question, name, textOf(pluralWords(R.plurals.stories, storyCount)), intoName))
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    SiteButton(stringResource(R.string.wrangling_reject_and_move), { model.rejectFandom(id, intoId) }, enabled = !state.busy)
                    SiteButton(stringResource(R.string.wrangling_pick_another), { target = null }, primary = false)
                }
            }
        }
        Failure(state, id)
    }
}

@Composable
private fun CharacterApprove(character: WaitingCharacterDto, state: WranglingState, model: WranglingViewModel, onClose: () -> Unit) {
    (val id, val name, val categoryName, val createdBy) = character
    var kind by rememberSaveable { mutableStateOf<Approval?>(null) }

    SiteSheet(stringResource(R.string.wrangling_what_kind_of_character, name), onClose) {
        Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteRadio(
                label = stringResource(R.string.wrangling_from, categoryName),
                chosen = kind == Approval.Canon,
                onChoose = { kind = Approval.Canon },
                hint = stringResource(R.string.wrangling_from_hint, categoryName),
            )
            SiteRadio(
                label = stringResource(R.string.wrangling_fan_made),
                chosen = kind == Approval.FanMade,
                onChoose = { kind = Approval.FanMade },
                hint = stringResource(R.string.wrangling_fan_made_hint, categoryName),
            )
            if (createdBy.isNotEmpty()) {
                SiteRadio(
                    label = stringResource(R.string.wrangling_own_character, createdBy),
                    chosen = kind == Approval.Own,
                    onChoose = { kind = Approval.Own },
                    hint = stringResource(R.string.wrangling_own_character_hint, createdBy),
                )
            }
        }
        Failure(state, id)
        SiteButton(stringResource(R.string.wrangling_approve), { kind?.let { model.approveCharacter(id, it) } }, enabled = !state.busy && kind != null)
    }
}

@Composable
private fun CharacterFix(character: WaitingCharacterDto, state: WranglingState, model: WranglingViewModel, onClose: () -> Unit) {
    (val id, val name, val categoryId, val categoryName, val similar) = character
    var fix by rememberSaveable { mutableStateOf("rename") }
    var target by rememberSaveable { mutableStateOf<Pair<String, String>?>(null) }
    var into by rememberSaveable { mutableStateOf("") }
    val renamed = rememberTextFieldState(name)
    (val cast, val castFor, val castProblem, val busy) = state
    val others = if (castFor == categoryId) mergeable(cast, id) else emptyList()

    LaunchedEffect(categoryId) {
        model.loadCast(categoryId)
    }

    SiteSheet(stringResource(R.string.wrangling_fix_name, name), onClose) {
        SiteChoices(characterFixes.map { [value, label] -> Choice(value, stringResource(label)) }, fix, {
            fix = it
            target = null
        })
        when (fix) {
            "rename" -> {
                SiteField(stringResource(R.string.wrangling_new_name), renamed, limit = InputTransformation.maxLengthReject(WRANGLED_NAME_LENGTH))
                Hint(stringResource(R.string.wrangling_character_rename_hint))
                SiteButton(stringResource(R.string.wrangling_rename), { model.renameCharacter(id, renamed.text.toString()) }, enabled = !busy && renamed.text.isNotBlank())
            }
            "move" -> target.let { picked ->
                if (picked == null) {
                    FandomFinder(
                        label = stringResource(R.string.wrangling_move_to),
                        hint = stringResource(R.string.wrangling_character_move_hint),
                        without = categoryId,
                        quick = emptyList(),
                        state = state,
                        model = model,
                    ) { intoId, intoName -> target = intoId to intoName }
                } else {
                    val [intoId, intoName] = picked

                    Text(stringResource(R.string.wrangling_move_question, name, intoName))
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        SiteButton(stringResource(R.string.wrangling_move), { model.moveCharacter(id, intoId, intoName) }, enabled = !busy)
                        SiteButton(stringResource(R.string.wrangling_pick_another), { target = null }, primary = false)
                    }
                }
            }
            else -> {
                if (similar.isNotEmpty()) {
                    Text(stringResource(R.string.wrangling_close_to), style = SiteText.small)
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        for ((val closeId = id, val closeName = name) in similar) {
                            SiteButton(closeName, { into = closeId }, primary = false, small = true)
                        }
                    }
                }
                if (castProblem) {
                    Text(stringResource(R.string.wrangling_cast_not_loaded, categoryName), color = Site.colours.danger)
                    SiteButton(stringResource(R.string.try_again), { model.loadCast(categoryId) }, primary = false, small = true)
                }
                SitePickOne(
                    label = stringResource(R.string.wrangling_merge_into_character_of, categoryName),
                    choices = listOf(Choice("", stringResource(R.string.wrangling_pick_a_character))) + (others.map { Choice(it.id, it.name) } + similar.map { Choice(it.id, it.name) }).distinctBy { it.value },
                    chosen = into,
                    onChoose = { into = it },
                )
                Hint(stringResource(R.string.wrangling_character_merge_hint))
                SiteButton(stringResource(R.string.wrangling_merge), { model.mergeCharacter(id, into) }, enabled = !busy && into.isNotEmpty())
            }
        }
        Failure(state, id)
    }
}

@Composable
private fun CharacterReject(character: WaitingCharacterDto, state: WranglingState, model: WranglingViewModel, onClose: () -> Unit) {
    (val id, val name, val storyCount) = character

    SiteSheet(stringResource(R.string.wrangling_reject_name, name), onClose) {
        Text(stringResource(R.string.wrangling_reject_character_question, name, textOf(pluralWords(R.plurals.stories, storyCount))))
        Failure(state, id)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(stringResource(R.string.wrangling_reject), { model.rejectCharacter(id) }, enabled = !state.busy)
            SiteButton(stringResource(R.string.cancel), onClose, primary = false)
        }
    }
}
