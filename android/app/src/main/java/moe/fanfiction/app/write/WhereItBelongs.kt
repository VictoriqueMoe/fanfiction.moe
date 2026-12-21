package moe.fanfiction.app.write

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.delay
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.PickLine
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.SearchBox
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.typingPause
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SiteRadio
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

fun typeName(category: PickedCategory, kinds: List<FandomKindDto>): Words = when {
    category.kind == UNIVERSE && category.owner != null -> words(R.string.write_universe_by, category.owner)
    category.kind == UNIVERSE -> words(R.string.write_universe)
    else -> kinds.firstOrNull { it.slug == category.mediaType }?.name?.let(::Said) ?: words(R.string.write_fandom)
}

data class Belonging(
    val form: StoryForm,
    val kinds: List<FandomKindDto>,
    val universes: List<FandomDto>,
    val moved: Words? = null,
    val restored: Int = 0,
    @StringRes val title: Int = R.string.write_where_it_belongs,
    @StringRes val question: Int = R.string.write_what_are_you_posting,
    val choices: List<Hinted> = kindChoices,
    @StringRes val newUniverse: Int = R.string.write_new_universe_for_story,
    @StringRes val nameHint: Int = R.string.write_universe_name_hint,
)

@Composable
fun WhereItBelongs(
    belonging: Belonging,
    change: (StoryForm.() -> StoryForm) -> Unit,
    pickers: StoryPickersViewModel,
    onStartUniverse: (() -> Unit)? = null,
) {
    (val form, val kinds, val moved, val title, val question, val choices) = belonging
    var picking by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(Unit) {
        pickers.picked.collect { pick ->
            change { withFandom(this, pick) }
            picking = false
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(title))
        Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(stringResource(question))
            for ((val value, val label, val hint) in choices) {
                SiteRadio(stringResource(label), form.kind == value, { change { withKind(this, value) } }, hint = stringResource(hint))
            }
        }
        when (form.kind) {
            FAN -> {
                for ([index, category] in form.categories.withIndex()) {
                    ChosenRow(category.name, textOf(fandomHint(category, index > 0, typeName(category, kinds))), {
                        change { copy(categories = categories - category) }
                    })
                }
                if (form.categories.size < MOST_FANDOMS) {
                    SiteButton(
                        text = stringResource(if (form.categories.isEmpty()) R.string.write_pick_a_fandom else R.string.write_add_crossover_fandom),
                        onClick = { picking = true },
                        primary = false,
                    )
                }
            }
            ORIGINAL -> {
                UniverseChooser(belonging, change)
                if (onStartUniverse != null) {
                    TextButton(stringResource(R.string.write_build_world_first), onStartUniverse)
                }
            }
        }
        if (moved != null) {
            Text(textOf(moved))
        }
    }

    if (picking) {
        FandomPicker(second = form.categories.isNotEmpty(), kinds = kinds, pickers = pickers, onClose = { picking = false })
    }
}

@Composable
private fun UniverseChooser(belonging: Belonging, change: (StoryForm.() -> StoryForm) -> Unit) {
    (val form, val universes, val restored, val newUniverse, val nameHint) = belonging
    val chosen = form.universe

    Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.write_which_universe))
        Hint(stringResource(R.string.write_which_universe_hint))
        for (universe in universes) {
            SiteRadio(universe.name, chosen?.id == universe.id, { change { copy(universe = pickOf(universe)) } })
        }
        SiteRadio(stringResource(newUniverse), chosen?.id == NEW_UNIVERSE, {
            if (chosen?.id != NEW_UNIVERSE) {
                change { copy(universe = PickedCategory(NEW_UNIVERSE, "", UNIVERSE)) }
            }
        })
    }
    if (chosen?.id == NEW_UNIVERSE) {
        FormField(
            label = stringResource(R.string.write_universe_name),
            value = chosen.name,
            onChange = { name -> change { copy(universe = PickedCategory(NEW_UNIVERSE, name, UNIVERSE)) } },
            restored = restored,
        )
        Hint(stringResource(nameHint))
    }
}

@Composable
private fun FandomPicker(second: Boolean, kinds: List<FandomKindDto>, pickers: StoryPickersViewModel, onClose: () -> Unit) {
    val state by pickers.state.collectAsStateWithLifecycle()
    (val fandoms, val adding, val fandomProblem) = state
    var from by rememberSaveable { mutableStateOf("") }
    var naming by rememberSaveable { mutableStateOf<String?>(null) }
    val text = rememberTextFieldState()
    val typed = text.text.trim().toString()
    val universeHere = stringResource(R.string.write_universe_made_here)
    val sources = remember(kinds, universeHere) { kinds.map { Choice(it.slug, it.name) } + Choice(FROM_UNIVERSE, universeHere) }

    LaunchedEffect(from) {
        if (from.isNotEmpty()) {
            pickers.fandoms(typed, from, kinds)
        }
    }

    val named = naming
    val title = stringResource(if (second) R.string.write_crossover_with else R.string.write_fandom)

    DisposableEffect(Unit) {
        onDispose(pickers::closed)
    }

    if (named != null) {
        FullPage(title, onClose, done = stringResource(R.string.close), scrolls = true) {
            NewFandom(named, from, kinds, pickers) {
                pickers.stopAdding()
                naming = null
            }
        }
        return
    }

    FullPage(title, onClose, done = stringResource(R.string.close)) {
        SitePickOne(stringResource(if (second) R.string.write_crossover_comes_from else R.string.write_comes_from), sources, from, { from = it })
        if (from.isEmpty()) {
            Hint(stringResource(R.string.write_choose_kind_first))
            return@FullPage
        }

        if (adding != null) {
            Text(stringResource(R.string.write_adding, adding))
            return@FullPage
        }

        SearchBox(stringResource(if (second) R.string.write_crossover_with else R.string.write_fandom), text, { pickers.fandoms(it, from, kinds) })
        Hint(
            stringResource(
                if (second) {
                    R.string.write_second_fandom_hint
                } else {
                    R.string.write_fandom_search_hint
                },
            ),
        )
        if (fandomProblem != null) {
            Text(textOf(fandomProblem), color = Site.colours.danger)
        }
        LazyColumn {
            items(fandoms, key = { it.key }) { hit -> PickLine(hit.name, textOf(hit.hint), { pickers.pick(hit) }) }
            if (typed.isNotEmpty() && from != FROM_UNIVERSE && fandoms.none { it.name.equals(typed, ignoreCase = true) }) {
                item(key = "add a new one") { PickLine(stringResource(R.string.write_add_as_new_fandom, typed), "", { naming = typed }) }
            }
        }
    }
}

@Composable
private fun NewFandom(start: String, from: String, kinds: List<FandomKindDto>, pickers: StoryPickersViewModel, onCancel: () -> Unit) {
    val state by pickers.state.collectAsStateWithLifecycle()
    (val lookalikes, val exists, val checkProblem, val checking, val adding, val fandomProblem) = state
    val name = rememberTextFieldState(start)
    var mediaType by rememberSaveable { mutableStateOf(from.takeIf { it != FROM_UNIVERSE }.orEmpty()) }
    val typed = name.text.trim().toString()

    LaunchedEffect(typed) {
        delay(typingPause)
        pickers.lookalikes(typed)
    }
    LaunchedEffect(typed, mediaType) {
        pickers.renamed()
    }

    if (adding != null) {
        Text(stringResource(R.string.write_adding, adding))
        return
    }

    Text(stringResource(R.string.write_add_unlisted_fandom))
    if (fandomProblem != null) {
        Text(textOf(fandomProblem), color = Site.colours.danger)
    }
    Hint(stringResource(R.string.write_unlisted_fandom_hint))
    SiteField(stringResource(R.string.write_name), name)
    Hint(stringResource(R.string.write_fandom_name_hint))
    if (lookalikes.isNotEmpty()) {
        Text(stringResource(R.string.write_fandom_lookalikes))
        for (hit in lookalikes) {
            PickLine(stringResource(R.string.write_use_named, hit.name), textOf(hit.hint), { pickers.pick(hit) })
        }
    }
    SitePickOne(stringResource(R.string.write_media_type), kinds.map { Choice(it.slug, it.name) }, mediaType, { mediaType = it })
    Hint(stringResource(R.string.write_fandom_added_on_post))
    if (exists != null) {
        Text(stringResource(R.string.write_fandom_already_here, exists.name, textOf(typeWords(exists, kinds))))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SiteButton(stringResource(R.string.write_use_it), pickers::useExisting)
            SiteButton(stringResource(R.string.write_different_work), { pickers.addFandom(typed, mediaType, differentWork = true) }, primary = false, enabled = !checking)
        }
    }
    if (checkProblem != null) {
        Text(textOf(checkProblem), color = Site.colours.danger)
    }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SiteButton(
            text = stringResource(R.string.write_add_fandom),
            onClick = { pickers.addFandom(typed, mediaType, differentWork = false) },
            enabled = !checking && typed.isNotEmpty() && mediaType.isNotEmpty(),
        )
        SiteButton(stringResource(R.string.cancel), onCancel, primary = false)
    }
}
