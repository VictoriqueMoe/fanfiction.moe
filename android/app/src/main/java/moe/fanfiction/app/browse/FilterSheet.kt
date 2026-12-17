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
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.SitePickSeveral
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText

private val directions = listOf(Choice(false, "Most first"), Choice(true, "Least first"))
private val dates = listOf(Choice(false, "Newest first"), Choice(true, "Oldest first"))

@Composable
fun FilterSheet(browsing: BrowsingState, onOptions: () -> Unit, onShow: (StoryFilters, StorySort) -> Unit, onClose: () -> Unit) {
    var filters by remember { mutableStateOf(browsing.filters) }
    var sort by remember { mutableStateOf(browsing.sort) }
    (val genres, val languages, val cast, val problem) = browsing.options
    val genreChoices = remember(genres) { genres.map { Choice(it, it) } }
    val castChoices = remember(cast) { cast.map { Choice(it.id, castName(it)) } }

    LaunchedEffect(Unit) {
        onOptions()
    }

    SiteSheet(
        title = "Filters",
        onClose = onClose,
        foot = {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SiteButton("Reset", { filters = StoryFilters(rating = browsing.audience.rating) }, primary = false)
                SiteButton("Show the stories", { onShow(filters, sort) }, Modifier.weight(1f))
            }
        },
    ) {
        problem?.let {
            Text("Some choices could not be loaded. ${problemOf(it).text}", color = Site.colours.danger)
        }
        SitePickOne("Sort by", storySorts, sort.by, { sort = StorySort(it) })
        SiteChoices(
            choices = if (sort.by == "updated" || sort.by == "published") dates else directions,
            chosen = sort.ascending,
            onChoose = { sort = sort.copy(ascending = it) },
        )

        GroupName("Show stories with")
        SitePickOne("Rating", ratingChoices, filters.rating, { filters = filters.copy(rating = it) })
        SitePickOne("Length", lengthChoices, filters.length, { filters = filters.copy(length = it) })
        SitePickOne("Status", statusChoices, filters.status, { filters = filters.copy(status = it) })
        SitePickOne("Updated", timeChoices, filters.time, { filters = filters.copy(time = it) })
        SitePickOne(
            label = "Language",
            choices = listOf(Choice("", "Any language")) + languages.map { Choice(it.code, it.name) },
            chosen = filters.language,
            onChoose = { filters = filters.copy(language = it) },
        )
        SitePickSeveral("Genres", genreChoices, filters.genres, MOST_GENRES, "Any genre", { filters = filters.copy(genres = it) })
        if (castChoices.isNotEmpty()) {
            SitePickSeveral("Characters", castChoices, filters.characters, MOST_CHARACTERS, "Any character", { filters = filters.copy(characters = it) })
            Relationship(filters, browsing.options::nameOf) { filters = it }
        }

        GroupName("Leave out stories with")
        SitePickOne("Genre", listOf(Choice("", "None")) + genreChoices, filters.withoutGenre, { filters = filters.copy(withoutGenre = it) })
        if (castChoices.isNotEmpty()) {
            SitePickSeveral(
                label = "Characters",
                choices = castChoices,
                chosen = filters.withoutCharacters,
                most = MOST_LEFT_OUT,
                none = "None",
                onChoose = { filters = filters.copy(withoutCharacters = it, withoutOnlyTogether = filters.withoutOnlyTogether && it.size == MOST_LEFT_OUT) },
            )
            if (filters.withoutCharacters.size == MOST_LEFT_OUT) {
                SiteCheckbox(
                    label = "Only when they are in a relationship",
                    checked = filters.withoutOnlyTogether,
                    onChange = { filters = filters.copy(withoutOnlyTogether = it) },
                    hint = "Keeps stories where both appear but are not in a relationship.",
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

    val pairs = characters.chunked(2).filter { it.size == 2 }.joinToString(", and ") { [first, second] -> "${nameOf(first)} with ${nameOf(second)}" }

    SiteCheckbox(
        label = "In a relationship",
        checked = together,
        onChange = { onChange(filters.copy(together = it, relationship = "", mainOnly = false)) },
        hint = "$pairs.",
    )
    if (together) {
        SitePickOne("Kind of relationship", relationshipChoices, relationship, { onChange(filters.copy(relationship = it)) })
        SiteCheckbox(
            label = "Main relationship only",
            checked = mainOnly,
            onChange = { onChange(filters.copy(mainOnly = it)) },
            hint = "Leaves out stories where theirs is a side relationship.",
        )
    }
}

fun castName(member: CastMemberDto): String {
    (val name, val isOriginal, val fanMade) = member

    return when {
        fanMade -> "$name (fan-made)"
        isOriginal -> "$name (OC)"
        else -> name
    }
}

@Composable
private fun GroupName(text: String) {
    Text(text, style = SiteText.heading, modifier = Modifier.semantics { heading() })
}
