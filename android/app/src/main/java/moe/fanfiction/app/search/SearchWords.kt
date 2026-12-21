package moe.fanfiction.app.search

import androidx.annotation.StringRes
import moe.fanfiction.app.R
import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.browse.ALL_RATINGS
import moe.fanfiction.app.browse.labelOf
import moe.fanfiction.app.browse.lengthChoices
import moe.fanfiction.app.browse.statusChoices
import moe.fanfiction.app.net.dto.FacetsDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.ratingNames
import moe.fanfiction.app.ui.words

private const val IN_PROGRESS = "in-progress"
private const val IN_PROGRESS_COUNT = "in_progress"

data class Narrowing(val name: String, @StringRes val label: Int, val choices: List<Pair<String, Words>>)

data class SearchChip(val label: Words, val without: SearchRoute)

fun searchOf(query: Map<String, String>): SearchRoute {
    fun value(name: String) = query[name].orEmpty().trim()

    return SearchRoute(
        q = value("q"),
        tag = value("tag"),
        category = value("category"),
        language = value("language"),
        genre = value("genre"),
        status = value("status").replace(IN_PROGRESS_COUNT, IN_PROGRESS),
        rating = value("rating"),
        length = value("length"),
    )
}

fun SearchRoute.fields(): Map<String, String> = mapOf(
    "q" to q,
    "tag" to tag,
    "category" to category,
    "language" to language,
    "genre" to genre,
    "status" to status,
    "rating" to rating,
    "length" to length,
)

fun SearchRoute.chosen(): Map<String, String> = fields().filterValues { it.isNotEmpty() }

fun SearchRoute.with(name: String, value: String): SearchRoute = searchOf(fields() + (name to value))

fun SearchRoute.toQuery(): Map<String, String> = buildMap {
    putAll(chosen() - "genre")
    put("rating", rating.ifEmpty { ALL_RATINGS })
    put("sort", if (q.isEmpty()) "updated" else "relevance")
    put("facets", "1")
    put("hidden", "1")
    if (genre.isNotEmpty()) {
        put("genre_a", genre)
    }
}

private fun nameOf(group: String, value: String, categoryNames: Map<String, String>, languageOf: (String) -> String): Words = when (group) {
    "category" -> categoryNames[value]?.let { Said(it) } ?: words(R.string.search_one_fandom)
    "language" -> Said(languageOf(value))
    "status" -> labelOf(statusChoices, value)
    "rating" -> ratingNames[value]?.let { words(it) } ?: Said(value)
    "length" -> labelOf(lengthChoices, value)
    else -> Said(value)
}

fun narrowings(asked: SearchRoute, facets: FacetsDto, languageOf: (String) -> String): List<Narrowing> {
    (val category, val language, val genre, val status, val rating, val length, val categoryNames) = facets

    fun group(name: String, @StringRes label: Int, counts: Map<String, Int>): Narrowing {
        val picked = asked.fields().getValue(name)
        val choices = counts.entries.sortedByDescending { it.value }.map { [value, count] ->
            val choice = if (value == IN_PROGRESS_COUNT) IN_PROGRESS else value
            choice to words(R.string.search_choice_count, nameOf(name, choice, categoryNames, languageOf), counted(count))
        }
        val missing = picked.isNotEmpty() && choices.none { it.first == picked }
        val uncounted = if (missing) listOf(picked to nameOf(name, picked, categoryNames, languageOf)) else emptyList()

        return Narrowing(name, label, listOf("" to words(R.string.search_any)) + uncounted + choices)
    }

    return listOf(
        group("category", R.string.search_group_category, category),
        group("language", R.string.search_group_language, language),
        group("genre", R.string.search_group_genre, genre),
        group("status", R.string.search_group_status, status),
        group("rating", R.string.search_group_rating, rating),
        group("length", R.string.search_group_length, length),
    )
}

fun searchChips(asked: SearchRoute, facets: FacetsDto, languageOf: (String) -> String): List<SearchChip> =
    (asked.chosen() - "q").map { [name, value] ->
        val label = if (name == "tag") words(R.string.search_tagged, value) else nameOf(name, value, facets.categoryNames, languageOf)

        SearchChip(label, asked.with(name, ""))
    }

fun searchHint(result: SearchResultDto): Words {
    (val type, val parentTitle, val author, val storyCount, val hiddenCount) = result
    val stories = if (storyCount + hiddenCount > 0) shownAndHidden(pluralWords(R.plurals.stories, storyCount), hiddenCount) else null

    return when (type) {
        "fanfic" -> words(R.string.search_story_by, writerName(author))
        "fandom" -> Joined(listOfNotNull(words(R.string.search_fandom), stories ?: parentTitle?.takeIf { it.isNotEmpty() }?.let { Said(it) }), ", ")
        "universe" -> Joined(listOfNotNull(words(R.string.search_universe_by, writerName(author)), stories), ", ")
        "character" -> if (parentTitle.isNullOrEmpty()) words(R.string.search_character) else words(R.string.search_character_in, parentTitle)
        "user" -> words(R.string.search_member, author.username)
        "announcement" -> words(R.string.search_announcement)
        else -> Said("")
    }
}
