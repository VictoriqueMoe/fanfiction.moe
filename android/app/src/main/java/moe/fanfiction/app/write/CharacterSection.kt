package moe.fanfiction.app.write

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.PickLine
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

fun pairingWords(pairing: PickedPairing): Words {
    val kind = when (pairing.kind) {
        ROMANTIC -> R.string.write_pairing_romantic
        PLATONIC -> R.string.write_pairing_platonic
        OTHER_KIND -> R.string.write_pairing_other
        else -> null
    }

    return Joined(listOfNotNull(kind?.let { words(it) }, words(R.string.write_pairing_side).takeIf { pairing.side }), ", ")
}

fun allOf(names: List<String>): Words =
    names.map<String, Words> { Said(it) }.reduceOrNull { all, name -> words(R.string.write_and, all, name) } ?: Said("")

fun arrivingWords(names: List<String>, here: Int): Words {
    val fandoms = allOf(names)

    return if (here == 0) {
        words(R.string.write_getting_characters, fandoms)
    } else {
        words(R.string.write_checking_characters, fandoms, pluralWords(R.plurals.characters, here))
    }
}

fun mayBeCanon(form: StoryForm, homeId: String): Boolean =
    form.kind == FAN && homesOf(form).firstOrNull { it.id == homeId }?.kind != UNIVERSE

@Composable
fun CharacterSection(state: StoryFormState, model: StoryFormViewModel, pickers: StoryPickersViewModel) {
    (val form, val mine, val cast, val arriving, val pending, val arrived) = state
    val homes = characterHomes(form)
    var picking by rememberSaveable { mutableStateOf(false) }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.write_characters))
        if (form.kind != NO_FANDOM && homes.isEmpty()) {
            Text(stringResource(R.string.write_pick_home_first))
            return@Column
        }

        if (mine && pending.isNotEmpty()) {
            Text(stringResource(R.string.write_still_to_pick, pending.joinToString(", ")))
            SiteButton(stringResource(R.string.write_clear_note), model::clearPending, primary = false, small = true)
        }
        if (arriving.isNotEmpty()) {
            Text(textOf(arrivingWords(arriving, cast.size)))
        } else if (arrived != null) {
            Text(textOf(arrived))
        }
        for (character in form.characters) {
            ChosenRow(textOf(characterName(character)), textOf(characterHint(character, homes)), { model.change { withoutCharacter(this, character.id) } })
        }
        if (form.characters.size < MOST_CHARACTERS) {
            SiteButton(stringResource(R.string.write_add_a_character), { picking = true }, primary = false)
            Hint(stringResource(R.string.write_characters_limit, MOST_CHARACTERS))
        }
        if (form.characters.isNotEmpty()) {
            Relationships(form, model)
            Text(stringResource(R.string.write_readers_will_see))
            Text(textOf(readersSee(form)), color = Site.colours.muted)
        }
    }

    if (picking) {
        CharacterPicker(state, model, pickers) { picking = false }
    }
}

@Composable
private fun Relationships(form: StoryForm, model: StoryFormViewModel) {
    val kinds = pairingKinds.map { [value, label] -> Choice(value, stringResource(label)) }

    Text(stringResource(R.string.write_relationships))
    Hint(stringResource(R.string.write_relationships_hint))
    for ([index, pairing] in form.pairings.withIndex()) {
        (val kind, val side, val members, val editing) = pairing
        val number = index + 1

        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(textOf(pairingLine(pairing, form.characters, number)))
            Hint(textOf(pairingWords(pairing)))
            if (editing) {
                for ((val id, val name) in form.characters) {
                    SiteCheckbox(name, id in members, { on ->
                        model.change { withPairing(this, index) { copy(members = if (on) members + id else members - id) } }
                    })
                }
                SiteChoices(kinds, kind, { chosen -> model.change { withPairing(this, index) { copy(kind = chosen) } } })
                SiteCheckbox(stringResource(R.string.write_side_relationship), side, { on -> model.change { withPairing(this, index) { copy(side = on) } } })
            }
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SiteButton(
                    text = stringResource(if (editing) R.string.done else R.string.edit),
                    onClick = { model.change { withPairing(this, index) { copy(editing = !editing) } } },
                    primary = editing,
                    small = true,
                )
                SiteButton(stringResource(R.string.remove), { model.change { copy(pairings = pairings - pairing) } }, primary = false, small = true)
            }
        }
    }
    SiteButton(
        text = stringResource(R.string.write_add_a_relationship),
        onClick = { model.change { copy(pairings = pairings.map { it.copy(editing = false) } + PickedPairing(editing = true)) } },
        primary = false,
        enabled = form.characters.size >= 2,
    )
    for (problem in pairingProblems(form.pairings)) {
        Text(textOf(problem), color = Site.colours.danger)
    }
}

@Composable
private fun CharacterPicker(state: StoryFormState, model: StoryFormViewModel, pickers: StoryPickersViewModel, onClose: () -> Unit) {
    (val form, val memberId, val cast) = state
    val found by pickers.state.collectAsStateWithLifecycle()
    val homes = characterHomes(form)
    val text = rememberTextFieldState()
    val typed = text.text.trim().toString()
    var naming by rememberSaveable { mutableStateOf<String?>(null) }
    val shown = castFor(cast, form.characters, memberId, typed, found.characters.takeIf { form.kind != NO_FANDOM })
    val named = naming

    DisposableEffect(Unit) {
        onDispose(pickers::closed)
    }

    if (named != null) {
        FullPage(stringResource(R.string.write_add_a_character), onClose, done = stringResource(R.string.close), scrolls = true) {
            NewCharacter(named, state, model, { naming = null }) {
                naming = null
                onClose()
            }
        }
        return
    }

    FullPage(stringResource(R.string.write_add_a_character), onClose, done = stringResource(R.string.close)) {
        SearchBox(stringResource(R.string.write_add_a_character), text, { query -> pickers.characters(query, homes.filterNot(::isNewFandom).map { it.id }) })
        Hint(
            stringResource(
                if (form.kind == NO_FANDOM && cast.isEmpty()) {
                    R.string.write_no_own_characters_hint
                } else {
                    R.string.write_cast_listed_hint
                },
            ),
        )
        LazyColumn {
            items(shown, key = { it.id }) { member ->
                PickLine(member.name, textOf(castHint(member, homes)), {
                    model.change { withCharacter(this, pickedCharacter(member)) }
                    onClose()
                })
            }
            if (typed.isNotEmpty()) {
                item(key = "add a new one") {
                    PickLine(
                        label = stringResource(if (form.kind == NO_FANDOM) R.string.write_add_as_own_character else R.string.write_add_as_new_character, typed),
                        hint = "",
                        onClick = { naming = typed },
                    )
                }
            }
        }
    }
}

@Composable
private fun NewCharacter(start: String, state: StoryFormState, model: StoryFormViewModel, onCancel: () -> Unit, onAdded: () -> Unit) {
    (val form, val cast) = state
    val homes = characterHomes(form)
    val name = rememberTextFieldState(start)
    var homeId by rememberSaveable { mutableStateOf(homes.firstOrNull()?.id.orEmpty()) }
    var own by rememberSaveable { mutableStateOf(false) }
    val typed = name.text.trim().toString()
    val canon = mayBeCanon(form, homeId)
    val original = own || !canon
    val alike = cast.filter { typed.length >= ENOUGH_TO_SEARCH && it.name.contains(typed, ignoreCase = true) }
    val listed = cast.any { !it.isOriginal && it.categoryId == homeId && it.name.equals(typed, ignoreCase = true) }

    Text(stringResource(R.string.write_add_a_new_character))
    SiteField(stringResource(R.string.write_name), name)
    if (homes.size > 1) {
        SitePickOne(stringResource(R.string.write_belongs_to), homes.map { Choice(it.id, it.name) }, homeId, { homeId = it })
    }
    if (form.kind == NO_FANDOM) {
        Hint(stringResource(R.string.write_own_characters_hint))
    } else if (canon && !own) {
        Hint(stringResource(R.string.write_canon_character_hint))
    }
    if (alike.isNotEmpty()) {
        Text(stringResource(R.string.write_character_lookalikes))
        for (member in alike) {
            PickLine(stringResource(R.string.write_pick_named, member.name), textOf(castHint(member, homes)), {
                model.change { withCharacter(this, pickedCharacter(member)) }
                onAdded()
            })
        }
    }
    if (canon) {
        SiteCheckbox(stringResource(R.string.write_my_own_character), own, { own = it }, hint = stringResource(R.string.write_my_own_character_hint))
    }
    if (listed && !original) {
        Text(stringResource(R.string.write_character_already_listed, typed), color = Site.colours.danger)
    }
    Hint(stringResource(R.string.write_characters_added_on_post))
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(
            text = stringResource(R.string.write_add_character),
            onClick = {
                model.change { withCharacter(this, newCharacter(typed, homeId, original)) }
                onAdded()
            },
            enabled = typed.isNotEmpty() && !(listed && !original),
        )
        SiteButton(stringResource(R.string.cancel), onCancel, primary = false)
    }
}
