package moe.fanfiction.app.search

import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.browse.ALL_RATINGS
import moe.fanfiction.app.browse.labelOf
import moe.fanfiction.app.browse.lengthChoices
import moe.fanfiction.app.browse.statusChoices
import moe.fanfiction.app.net.dto.FacetsDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.paging.storiesShown
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ratingNames

private const val IN_PROGRESS = "in-progress"
private const val IN_PROGRESS_COUNT = "in_progress"

data class Narrowing(val name: String, val label: String, val choices: List<Choice<String>>)

data class SearchChip(val label: String, val without: SearchRoute)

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

private fun nameOf(group: String, value: String, categoryNames: Map<String, String>, languageOf: (String) -> String): String = when (group) {
    "category" -> categoryNames[value] ?: "One fandom"
    "language" -> languageOf(value)
    "status" -> labelOf(statusChoices, value)
    "rating" -> ratingNames[value] ?: value
    "length" -> labelOf(lengthChoices, value)
    else -> value
}

fun narrowings(asked: SearchRoute, facets: FacetsDto, languageOf: (String) -> String): List<Narrowing> {
    (val category, val language, val genre, val status, val rating, val length, val categoryNames) = facets

    fun group(name: String, label: String, counts: Map<String, Int>): Narrowing {
        val picked = asked.fields().getValue(name)
        val choices = counts.entries.sortedByDescending { it.value }.map { [value, count] ->
            val choice = if (value == IN_PROGRESS_COUNT) IN_PROGRESS else value
            Choice(choice, "${nameOf(name, choice, categoryNames, languageOf)} (${counted(count)})")
        }
        val missing = picked.isNotEmpty() && choices.none { it.value == picked }
        val uncounted = if (missing) listOf(Choice(picked, nameOf(name, picked, categoryNames, languageOf))) else emptyList()

        return Narrowing(name, label, listOf(Choice("", "Any")) + uncounted + choices)
    }

    return listOf(
        group("category", "Fandom or universe", category),
        group("language", "Language", language),
        group("genre", "Genre", genre),
        group("status", "Status", status),
        group("rating", "Rating", rating),
        group("length", "Length", length),
    )
}

fun searchChips(asked: SearchRoute, facets: FacetsDto, languageOf: (String) -> String): List<SearchChip> =
    (asked.chosen() - "q").map { [name, value] ->
        val label = if (name == "tag") "Tagged “$value”" else nameOf(name, value, facets.categoryNames, languageOf)

        SearchChip(label, asked.with(name, ""))
    }

fun searchHint(result: SearchResultDto): String {
    (val type, val parentTitle, val author, val storyCount, val hiddenCount) = result
    val stories = if (storyCount + hiddenCount > 0) storiesShown(storyCount, hiddenCount) else ""

    return when (type) {
        "fanfic" -> "Story by ${writerName(author)}"
        "fandom" -> listOf("Fandom", stories.ifEmpty { parentTitle.orEmpty() })
            .filter { it.isNotEmpty() }
            .joinToString(", ")
        "universe" -> listOf("Universe by ${writerName(author)}", stories).filter { it.isNotEmpty() }.joinToString(", ")
        "character" -> if (parentTitle.isNullOrEmpty()) "Character" else "Character in $parentTitle"
        "user" -> "Member, @${author.username}"
        "announcement" -> "Announcement"
        else -> ""
    }
}
