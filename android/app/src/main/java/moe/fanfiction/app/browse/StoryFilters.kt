package moe.fanfiction.app.browse

import java.time.LocalDate
import java.time.Period
import java.time.format.DateTimeParseException
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.ui.Choice

private const val ADULT_AGE = 18

const val ALL_RATINGS = "all"
const val GENERAL_TO_TEEN = "general-teen"
const val MOST_GENRES = 2
const val MOST_CHARACTERS = 4
const val MOST_LEFT_OUT = 2

data class StoryFilters(
    val rating: String = GENERAL_TO_TEEN,
    val time: String = "",
    val length: String = "",
    val status: String = "",
    val language: String = "",
    val genres: List<String> = emptyList(),
    val characters: List<String> = emptyList(),
    val together: Boolean = false,
    val relationship: String = "",
    val mainOnly: Boolean = false,
    val withoutGenre: String = "",
    val withoutCharacters: List<String> = emptyList(),
    val withoutOnlyTogether: Boolean = false,
)

data class StorySort(val by: String = "updated", val ascending: Boolean = false)

data class FilterChip(val label: String, val without: StoryFilters)

val ratingChoices = listOf(
    Choice(GENERAL_TO_TEEN, "General to Teen"),
    Choice(ALL_RATINGS, "All ratings"),
    Choice("general", "General only"),
    Choice("teen", "Teen only"),
    Choice("mature", "Mature only"),
    Choice("explicit", "Explicit only"),
    Choice("mature-explicit", "Mature and Explicit"),
    Choice("not_rated", "Not rated only"),
)

val timeChoices = listOf(
    Choice("", "Any time"),
    Choice("week", "Updated this week"),
    Choice("month", "Updated this month"),
    Choice("half-year", "Updated in the last 6 months"),
    Choice("year", "Updated this year"),
)

val lengthChoices = listOf(
    Choice("", "Any length"),
    Choice("under-1k", "Under 1,000 words"),
    Choice("under-5k", "Under 5,000 words"),
    Choice("over-5k", "Over 5,000 words"),
    Choice("over-10k", "Over 10,000 words"),
    Choice("over-30k", "Over 30,000 words"),
    Choice("over-50k", "Over 50,000 words"),
    Choice("over-100k", "Over 100,000 words"),
)

val statusChoices = listOf(
    Choice("", "Complete or in progress"),
    Choice("complete", "Complete"),
    Choice("in-progress", "In progress"),
)

val relationshipChoices = listOf(
    Choice("", "Any kind"),
    Choice("romantic", "Romantic (×)"),
    Choice("platonic", "Platonic (&)"),
    Choice("other", "Other (+)"),
)

val storySorts = listOf(
    Choice("updated", "Last updated"),
    Choice("published", "Date published"),
    Choice("hits", "Hits"),
    Choice("words", "Length"),
)

fun labelOf(choices: List<Choice<String>>, value: String): String = choices.firstOrNull { it.value == value }?.label ?: value

fun defaultRating(reader: Account, today: LocalDate): String {
    val birthday = try {
        (reader as? Account.Member)?.user?.private?.dob?.takeIf { it.isNotEmpty() }?.let(LocalDate::parse)
    } catch (_: DateTimeParseException) {
        null
    }
    val underAge = birthday != null && Period.between(birthday, today).years < ADULT_AGE

    return if (reader !is Account.Member || underAge) GENERAL_TO_TEEN else ALL_RATINGS
}

fun StoryFilters.toQuery(): Map<String, String> = buildMap {
    fun add(name: String, value: String?) {
        if (!value.isNullOrEmpty()) {
            put(name, value)
        }
    }

    fun flag(name: String, on: Boolean) = add(name, if (on) "1" else "")

    add("rating", rating)
    add("time", time)
    add("length", length)
    add("status", status)
    add("language", language)
    add("genre_a", genres.getOrNull(0))
    add("genre_b", genres.getOrNull(1))
    add("char_a", characters.getOrNull(0))
    add("char_b", characters.getOrNull(1))
    add("char_c", characters.getOrNull(2))
    add("char_d", characters.getOrNull(3))
    flag("pairing", together)
    add("pairing_kind", relationship.takeIf { together })
    flag("main_pairing", together && mainOnly)
    add("without_genre", withoutGenre)
    add("without_a", withoutCharacters.getOrNull(0))
    add("without_b", withoutCharacters.getOrNull(1))
    flag("without_pairing", withoutOnlyTogether)
}

fun StorySort.toQuery(): Map<String, String> = if (ascending) mapOf("sort" to by, "dir" to "asc") else mapOf("sort" to by)

fun filterChips(filters: StoryFilters, usualRating: String, nameOf: (String) -> String, languageOf: (String) -> String): List<FilterChip> = buildList {
    fun add(shown: Boolean, label: String, without: StoryFilters) {
        if (shown) {
            add(FilterChip(label, without))
        }
    }

    with(filters) {
        add(time.isNotEmpty(), labelOf(timeChoices, time), copy(time = ""))
        add(rating != usualRating, labelOf(ratingChoices, rating), copy(rating = usualRating))
        for (genre in genres) {
            add(true, genre, copy(genres = genres - genre))
        }
        add(language.isNotEmpty(), languageOf(language), copy(language = ""))
        add(length.isNotEmpty(), labelOf(lengthChoices, length), copy(length = ""))
        add(status.isNotEmpty(), labelOf(statusChoices, status), copy(status = ""))
        for (character in characters) {
            add(true, nameOf(character), copy(characters = characters - character))
        }
        add(together, "In a relationship", copy(together = false, relationship = "", mainOnly = false))
        add(together && relationship.isNotEmpty(), labelOf(relationshipChoices, relationship), copy(relationship = ""))
        add(together && mainOnly, "Main relationship only", copy(mainOnly = false))
        add(withoutGenre.isNotEmpty(), "Without $withoutGenre", copy(withoutGenre = ""))
        for (character in withoutCharacters) {
            add(true, "Without ${nameOf(character)}", copy(withoutCharacters = withoutCharacters - character))
        }
        add(withoutOnlyTogether, "Only leave out the relationship", copy(withoutOnlyTogether = false))
    }
}

fun hiddenReasons(audience: Audience, rating: String, languageOf: (String) -> String): List<String> = buildList {
    (val memberId, val usualRating = rating, val languages, val hideMature) = audience

    when {
        rating == ALL_RATINGS -> Unit
        rating != usualRating -> add("Your filters are set to ${labelOf(ratingChoices, rating)}.")
        memberId == null -> add(
            "Stories rated Mature, Explicit or Not rated are hidden because you are not logged in. Choose All ratings in the filters to see them.",
        )
        else -> add("Stories rated Mature, Explicit or Not rated are hidden because you are under 18.")
    }
    if (hideMature) {
        add("Mature and Explicit stories are hidden because Hide Mature and Explicit stories is on in your settings.")
    }
    if (languages.isNotEmpty()) {
        add("Stories in other languages are hidden because you only show stories in ${listed(languages.map(languageOf))}.")
    }
}

private fun listed(names: List<String>): String =
    if (names.size < 2) names.joinToString() else "${names.dropLast(1).joinToString(", ")} and ${names.last()}"
