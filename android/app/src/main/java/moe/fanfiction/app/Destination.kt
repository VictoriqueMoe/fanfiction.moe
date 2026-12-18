package moe.fanfiction.app

import java.net.URLDecoder
import java.net.URLEncoder
import moe.fanfiction.app.search.chosen
import moe.fanfiction.app.search.searchOf

sealed interface Destination {
    val path: String

    data class Story(val id: String) : Destination {
        override val path = "/stories/$id"
    }

    data class Chapter(val storyId: String, val number: Int) : Destination {
        override val path = "/stories/$storyId/chapters/$number"
    }

    data class ChapterLink(val chapterId: String) : Destination {
        override val path = "/chapters/$chapterId"
    }

    data object Inbox : Destination {
        override val path = "/notifications"
    }

    data object Browse : Destination {
        override val path = "/browse"
    }

    data class Kind(val slug: String) : Destination {
        override val path = "/browse/$slug"
    }

    data object NoFandom : Destination {
        override val path = "/browse/no-fandom"
    }

    data class Fandom(val id: String) : Destination {
        override val path = "/categories/$id"
    }

    data class Cast(val fandomId: String) : Destination {
        override val path = "/categories/$fandomId/characters"
    }

    data class Search(val asked: SearchRoute = SearchRoute()) : Destination {
        override val path = "/search${queryText(asked.chosen())}"
    }

    data class Shelf(val tab: String = "") : Destination {
        override val path = if (tab.isEmpty()) "/shelf" else "/shelf/$tab"
    }

    data class Character(val id: String) : Destination {
        override val path = "/characters/$id"
    }

    data class Series(val id: String) : Destination {
        override val path = "/series/$id"
    }

    data class Profile(val username: String, val tab: String = "") : Destination {
        override val path = "/users/${encoded(username)}${if (tab.isEmpty()) "" else "/$tab"}"
    }

    data object Universes : Destination {
        override val path = "/browse/universes"
    }

    data class Universe(val id: String, val tab: String = "") : Destination {
        override val path = "/universes/$id${if (tab.isEmpty()) "" else "/$tab"}"
    }

    data class Lore(val pageId: String, val universeId: String = "") : Destination {
        override val path = if (universeId.isEmpty()) "/lore/$pageId" else "/universes/$universeId/lore/$pageId"
    }

    data object Announcements : Destination {
        override val path = "/announcements"
    }

    data class Announcement(val id: String) : Destination {
        override val path = "/announcements/$id"
    }

    data class OnSite(override val path: String) : Destination
}

private const val ID = "([0-9a-fA-F-]{36})"

private class Page(pattern: String, private val open: (List<String>, Map<String, String>) -> Destination) {
    private val address = Regex(pattern)

    fun match(path: String, query: Map<String, String>): Destination? =
        address.matchEntire(path)?.let { open(it.groupValues.drop(1), query) }
}

private val pages = listOf(
    Page("/stories/$ID/chapters/(\\d{1,9})") { [story, number], _ -> Destination.Chapter(story, number.toInt()) },
    Page("/stories/$ID") { [story], _ -> Destination.Story(story) },
    Page("/chapters/$ID") { [chapter], _ -> Destination.ChapterLink(chapter) },
    Page("/notifications") { _, _ -> Destination.Inbox },
    Page("/browse") { _, _ -> Destination.Browse },
    Page("/browse/no-fandom") { _, _ -> Destination.NoFandom },
    Page("/browse/(?!universes$)([a-z0-9-]+)") { [slug], _ -> Destination.Kind(slug) },
    Page("/categories/$ID") { [fandom], _ -> Destination.Fandom(fandom) },
    Page("/categories/$ID/characters") { [fandom], _ -> Destination.Cast(fandom) },
    Page("/characters/$ID") { [character], _ -> Destination.Character(character) },
    Page("/series/$ID") { [series], _ -> Destination.Series(series) },
    Page("/users/([^/]+)") { [name], _ -> Destination.Profile(decoded(name)) },
    Page("/users/([^/]+)/(stories|series|bookmarks|universes)") { [name, tab], _ -> Destination.Profile(decoded(name), tab) },
    Page("/browse/universes") { _, _ -> Destination.Universes },
    Page("/universes/$ID") { [universe], _ -> Destination.Universe(universe) },
    Page("/universes/$ID/(lore|characters|stories)") { [universe, tab], _ -> Destination.Universe(universe, tab) },
    Page("/universes/$ID/lore/$ID") { [universe, page], _ -> Destination.Lore(page, universe) },
    Page("/lore/$ID") { [page], _ -> Destination.Lore(page) },
    Page("/announcements") { _, _ -> Destination.Announcements },
    Page("/announcements/$ID") { [announcement], _ -> Destination.Announcement(announcement) },
    Page("/shelf") { _, _ -> Destination.Shelf() },
    Page("/shelf/(reading|finished|following|series)") { [tab], _ -> Destination.Shelf(tab) },
    Page("/search") { _, query -> Destination.Search(searchOf(query)) },
)

fun destinationOf(path: String): Destination {
    if (path.contains('#')) {
        return Destination.OnSite(path)
    }

    val page = path.substringBefore('?').trimEnd('/')
    val query = queryOf(path.substringAfter('?', ""))

    return pages.firstNotNullOfOrNull { it.match(page, query) } ?: Destination.OnSite(path)
}

private fun queryOf(text: String): Map<String, String> = try {
    text.split('&').filter { it.contains('=') }.associate {
        URLDecoder.decode(it.substringBefore('='), "UTF-8") to URLDecoder.decode(it.substringAfter('='), "UTF-8")
    }
} catch (_: IllegalArgumentException) {
    emptyMap()
}

private fun encoded(part: String): String = URLEncoder.encode(part, "UTF-8").replace("+", "%20")

private fun decoded(part: String): String = try {
    URLDecoder.decode(part.replace("+", "%2B"), "UTF-8")
} catch (_: IllegalArgumentException) {
    part
}

private fun queryText(values: Map<String, String>): String =
    if (values.isEmpty()) "" else values.entries.joinToString("&", "?") { [name, value] -> "$name=${URLEncoder.encode(value, "UTF-8")}" }
