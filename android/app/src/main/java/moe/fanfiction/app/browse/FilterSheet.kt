package moe.fanfiction.app.browse

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SitePickSeveral
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words

private val directions = listOf(false to R.string.browse_most_first, true to R.string.browse_least_first)
private val dates = listOf(false to R.string.browse_newest_first, true to R.string.browse_oldest_first)

@Composable
fun FilterSheet(browsing: BrowsingState, onOptions: () -> Unit, onShow: (StoryFilters, StorySort) -> Unit, onClose: () -> Unit) {
    var filters by remember { mutableStateOf(browsing.filters) }
    var sort by remember { mutableStateOf(browsing.sort) }
    (val genres, val languages, val cast, val problem) = browsing.options
    val resources = LocalResources.current
    val genreChoices = remember(genres) { genres.map { Choice(it, it) } }
    val castChoices = remember(cast, resources) { cast.map { Choice(it.id, resources.textOf(castName(it))) } }

    LaunchedEffect(Unit) {
        onOptions()
    }

    SiteSheet(
        title = stringResource(R.string.browse_filters),
        onClose = onClose,
        foot = {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SiteButton(stringResource(R.string.browse_reset), { filters = StoryFilters(rating = browsing.audience.rating) }, primary = false)
                SiteButton(stringResource(R.string.browse_show_stories), { onShow(filters, sort) }, Modifier.weight(1f))
            }
        },
    ) {
        problem?.let {
            Text(stringResource(R.string.browse_choices_not_loaded, textOf(problemOf(it).text)), color = Site.colours.danger)
        }
        SitePickOne(
            label = stringResource(R.string.browse_sort_by),
            choices = storySorts.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = sort.by,
            onChoose = { sort = StorySort(it) },
        )
        SiteChoices(
            choices = (if (sort.by == "updated" || sort.by == "published") dates else directions).map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = sort.ascending,
            onChoose = { sort = sort.copy(ascending = it) },
        )

        GroupName(stringResource(R.string.browse_show_stories_with))
        SitePickOne(
            label = stringResource(R.string.browse_rating),
            choices = ratingChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = filters.rating,
            onChoose = { filters = filters.copy(rating = it) },
        )
        SitePickOne(
            label = stringResource(R.string.browse_length),
            choices = lengthChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = filters.length,
            onChoose = { filters = filters.copy(length = it) },
        )
        SitePickOne(
            label = stringResource(R.string.browse_status),
            choices = statusChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = filters.status,
            onChoose = { filters = filters.copy(status = it) },
        )
        SitePickOne(
            label = stringResource(R.string.browse_updated),
            choices = timeChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = filters.time,
            onChoose = { filters = filters.copy(time = it) },
        )
        SitePickOne(
            label = stringResource(R.string.browse_language),
            choices = listOf(Choice("", stringResource(R.string.browse_any_language))) + languages.map { Choice(it.code, it.name) },
            chosen = filters.language,
            onChoose = { filters = filters.copy(language = it) },
        )
        SitePickSeveral(
            label = stringResource(R.string.browse_genres),
            choices = genreChoices,
            chosen = filters.genres,
            most = MOST_GENRES,
            none = stringResource(R.string.browse_any_genre),
            onChoose = { filters = filters.copy(genres = it) },
        )
        if (castChoices.isNotEmpty()) {
            SitePickSeveral(
                label = stringResource(R.string.browse_characters),
                choices = castChoices,
                chosen = filters.characters,
                most = MOST_CHARACTERS,
                none = stringResource(R.string.browse_any_character),
                onChoose = { filters = filters.copy(characters = it) },
            )
            Relationship(filters, browsing.options::nameOf) { filters = it }
        }

        GroupName(stringResource(R.string.browse_leave_out_stories_with))
        SitePickOne(
            label = stringResource(R.string.browse_genre),
            choices = listOf(Choice("", stringResource(R.string.browse_none))) + genreChoices,
            chosen = filters.withoutGenre,
            onChoose = { filters = filters.copy(withoutGenre = it) },
        )
        if (castChoices.isNotEmpty()) {
            SitePickSeveral(
                label = stringResource(R.string.browse_characters),
                choices = castChoices,
                chosen = filters.withoutCharacters,
                most = MOST_LEFT_OUT,
                none = stringResource(R.string.browse_none),
                onChoose = { filters = filters.copy(withoutCharacters = it, withoutOnlyTogether = filters.withoutOnlyTogether && it.size == MOST_LEFT_OUT) },
            )
            if (filters.withoutCharacters.size == MOST_LEFT_OUT) {
                SiteCheckbox(
                    label = stringResource(R.string.browse_only_in_relationship),
                    checked = filters.withoutOnlyTogether,
                    onChange = { filters = filters.copy(withoutOnlyTogether = it) },
                    hint = stringResource(R.string.browse_only_in_relationship_hint),
                )
            }
        }
    }
}

@Composable
private fun Relationship(filters: StoryFilters, nameOf: (String) -> String, onChange: (StoryFilters) -> Unit) {
    (val characters, val together, val relationship, val mainOnly) = filters

    if (characters.size < 2) {
        return
    }

    val pairs = characters.chunked(2)
        .filter { it.size == 2 }
        .map { [first, second] -> stringResource(R.string.browse_pair, nameOf(first), nameOf(second)) }
        .joinToString(stringResource(R.string.browse_pairs_between))

    SiteCheckbox(
        label = stringResource(R.string.browse_in_a_relationship),
        checked = together,
        onChange = { onChange(filters.copy(together = it, relationship = "", mainOnly = false)) },
        hint = stringResource(R.string.browse_pairs_hint, pairs),
    )
    if (together) {
        SitePickOne(
            label = stringResource(R.string.browse_kind_of_relationship),
            choices = relationshipChoices.map { [value, label] -> Choice(value, stringResource(label)) },
            chosen = relationship,
            onChoose = { onChange(filters.copy(relationship = it)) },
        )
        SiteCheckbox(
            label = stringResource(R.string.browse_main_relationship_only),
            checked = mainOnly,
            onChange = { onChange(filters.copy(mainOnly = it)) },
            hint = stringResource(R.string.browse_main_relationship_hint),
        )
    }
}

fun castName(member: CastMemberDto): Words {
    (val name, val isOriginal, val fanMade) = member

    return when {
        fanMade -> words(R.string.browse_cast_fan_made, name)
        isOriginal -> words(R.string.browse_cast_original, name)
        else -> Said(name)
    }
}

@Composable
private fun GroupName(text: String) {
    Text(text, style = SiteText.heading, modifier = Modifier.semantics { heading() })
}
