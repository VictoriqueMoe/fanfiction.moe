package moe.fanfiction.app.browse

import java.time.LocalDate
import java.time.Period
import java.time.format.DateTimeParseException
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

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

data class FilterChip(val label: Words, val without: StoryFilters)

val ratingChoices = listOf(
    GENERAL_TO_TEEN to R.string.browse_rating_general_to_teen,
    ALL_RATINGS to R.string.browse_rating_all,
    "general" to R.string.browse_rating_general,
    "teen" to R.string.browse_rating_teen,
    "mature" to R.string.browse_rating_mature,
    "explicit" to R.string.browse_rating_explicit,
    "mature-explicit" to R.string.browse_rating_mature_explicit,
    "not_rated" to R.string.browse_rating_not_rated,
)

val timeChoices = listOf(
    "" to R.string.browse_time_any,
    "week" to R.string.browse_time_week,
    "month" to R.string.browse_time_month,
    "half-year" to R.string.browse_time_half_year,
    "year" to R.string.browse_time_year,
)

val lengthChoices = listOf(
    "" to R.string.browse_length_any,
    "under-1k" to R.string.browse_length_under_1k,
    "under-5k" to R.string.browse_length_under_5k,
    "over-5k" to R.string.browse_length_over_5k,
    "over-10k" to R.string.browse_length_over_10k,
    "over-30k" to R.string.browse_length_over_30k,
    "over-50k" to R.string.browse_length_over_50k,
    "over-100k" to R.string.browse_length_over_100k,
)

val statusChoices = listOf(
    "" to R.string.browse_status_any,
    "complete" to R.string.browse_status_complete,
    "in-progress" to R.string.browse_status_in_progress,
)

val relationshipChoices = listOf(
    "" to R.string.browse_relationship_any,
    "romantic" to R.string.browse_relationship_romantic,
    "platonic" to R.string.browse_relationship_platonic,
    "other" to R.string.browse_relationship_other,
)

val storySorts = listOf(
    "updated" to R.string.browse_story_sort_updated,
    "published" to R.string.browse_story_sort_published,
    "hits" to R.string.browse_story_sort_hits,
    "words" to R.string.browse_story_sort_words,
)

fun labelOf(choices: List<Pair<String, Int>>, value: String): Words =
    choices.firstOrNull { it.first == value }?.let { words(it.second) } ?: Said(value)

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
    fun add(shown: Boolean, label: Words, without: StoryFilters) {
        if (shown) {
            add(FilterChip(label, without))
        }
    }

    with(filters) {
        add(time.isNotEmpty(), labelOf(timeChoices, time), copy(time = ""))
        add(rating != usualRating, labelOf(ratingChoices, rating), copy(rating = usualRating))
        for (genre in genres) {
            add(true, Said(genre), copy(genres = genres - genre))
        }
        add(language.isNotEmpty(), Said(languageOf(language)), copy(language = ""))
        add(length.isNotEmpty(), labelOf(lengthChoices, length), copy(length = ""))
        add(status.isNotEmpty(), labelOf(statusChoices, status), copy(status = ""))
        for (character in characters) {
            add(true, Said(nameOf(character)), copy(characters = characters - character))
        }
        add(together, words(R.string.browse_in_a_relationship), copy(together = false, relationship = "", mainOnly = false))
        add(together && relationship.isNotEmpty(), labelOf(relationshipChoices, relationship), copy(relationship = ""))
        add(together && mainOnly, words(R.string.browse_main_relationship_only), copy(mainOnly = false))
        add(withoutGenre.isNotEmpty(), words(R.string.browse_without, withoutGenre), copy(withoutGenre = ""))
        for (character in withoutCharacters) {
            add(true, words(R.string.browse_without, nameOf(character)), copy(withoutCharacters = withoutCharacters - character))
        }
        add(withoutOnlyTogether, words(R.string.browse_only_leave_out_relationship), copy(withoutOnlyTogether = false))
    }
}

fun hiddenReasons(audience: Audience, rating: String, languageOf: (String) -> String): List<Words> = buildList {
    (val memberId, val usualRating = rating, val languages, val hideMature) = audience

    when {
        rating == ALL_RATINGS -> Unit
        rating != usualRating -> add(words(R.string.browse_hidden_by_filters, labelOf(ratingChoices, rating)))
        memberId == null -> add(words(R.string.browse_hidden_not_logged_in))
        else -> add(words(R.string.browse_hidden_under_18))
    }
    if (hideMature) {
        add(words(R.string.browse_hidden_mature_setting))
    }
    if (languages.isNotEmpty()) {
        add(words(R.string.browse_hidden_languages, listed(languages.map(languageOf))))
    }
}

private fun listed(names: List<String>): Words =
    if (names.size < 2) Said(names.joinToString()) else words(R.string.browse_listed, names.dropLast(1).joinToString(", "), names.last())
