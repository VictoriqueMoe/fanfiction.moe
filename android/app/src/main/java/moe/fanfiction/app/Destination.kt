package moe.fanfiction.app

import java.net.URLDecoder
import java.net.URLEncoder
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.help.HelpPage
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

    data class WholeStory(val storyId: String) : Destination {
        override val path = "/stories/$storyId/chapters/1?view=$WHOLE"
    }

    data class ChapterLink(val chapterId: String) : Destination {
        override val path = "/chapters/$chapterId"
    }

    data object Home : Destination {
        override val path = "/"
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

    data class PostStory(val categoryId: String = "") : Destination {
        override val path = if (categoryId.isEmpty()) "/stories/new" else "/stories/new?category=$categoryId"
    }

    data class EditStory(val id: String) : Destination {
        override val path = "/stories/$id/edit"
    }

    data class EditCharacter(val id: String) : Destination {
        override val path = "/characters/$id/edit"
    }

    data object StartUniverse : Destination {
        override val path = "/universes/new"
    }

    data class UniverseSettings(val id: String) : Destination {
        override val path = "/universes/$id/settings"
    }

    data class AddLore(val universeId: String) : Destination {
        override val path = "/universes/$universeId/lore/new"
    }

    data class EditLore(val universeId: String, val pageId: String) : Destination {
        override val path = "/universes/$universeId/lore/$pageId/edit"
    }

    data class AddChapter(val storyId: String) : Destination {
        override val path = "/stories/$storyId/chapters/new"
    }

    data class EditChapter(val storyId: String, val number: Int) : Destination {
        override val path = "/stories/$storyId/chapters/$number/edit"
    }

    data object Import : Destination {
        override val path = "/stories/import"
    }

    data object Suggestions : Destination {
        override val path = "/suggestions"
    }

    data class Suggestion(val id: String) : Destination {
        override val path = "/suggestions/$id"
    }

    data class Help(val slug: String) : Destination {
        override val path = "/$slug"
    }

    data class Comments(
        val kind: CommentKind,
        val id: String,
        val comment: String = "",
        val storyId: String = "",
        val number: Int = 0,
        val title: String = "",
    ) : Destination {
        override val path = "${commentedPage(this)}#${if (comment.isEmpty()) COMMENTS else "$ONE_COMMENT$comment"}"
    }

    data object LogIn : Destination {
        override val path = "/login"
    }

    data object Register : Destination {
        override val path = "/register"
    }

    data object ForgotPassword : Destination {
        override val path = "/forgot-password"
    }

    data class ResetPassword(val token: String) : Destination {
        override val path = "/reset-password#$TOKEN$token"
    }

    data class VerifyEmail(val token: String) : Destination {
        override val path = "/verify-email#$TOKEN$token"
    }

    data class Account(val tab: String = "") : Destination {
        override val path = if (tab.isEmpty()) "/account" else "/account/$tab"
    }

    data object Letters : Destination {
        override val path = "/messages"
    }

    data class Staff(val section: String = "", val id: String = "") : Destination {
        override val path = listOf("/admin", section, id).filter { it.isNotEmpty() }.joinToString("/")
    }

    data class MoveStories(val fandomId: String) : Destination {
        override val path = "/admin/wrangling/fandoms/$fandomId/move"
    }

    data object NewLetter : Destination {
        override val path = "/messages/new"
    }

    data class LetterTo(val userId: String) : Destination {
        override val path = "/messages/to/$userId"
    }

    data class Conversation(val roomId: String) : Destination {
        override val path = "/messages/$roomId"
    }

    data class OnSite(override val path: String) : Destination
}

private const val ID = "([0-9a-fA-F-]{36})"
private const val WHOLE = "entire"
private const val COMMENTS = "comments"
private const val ONE_COMMENT = "comment-"
private const val TOKEN = "token="
private const val ONE_LETTER = "message-"
private val commentMark = Regex("$COMMENTS|$ONE_COMMENT$ID")
private val anId = Regex(ID)

private fun commentedPage(comments: Destination.Comments): String {
    (val kind, val id, val storyId, val number) = comments

    return when (kind) {
        CommentKind.Story -> "/stories/$id"
        CommentKind.Chapter -> if (id.isEmpty()) "/stories/$storyId/chapters/$number" else "/chapters/$id"
        CommentKind.Universe -> "/universes/$id"
        CommentKind.Lore -> "/lore/$id"
        CommentKind.Character -> "/characters/$id"
        CommentKind.Announcement -> "/announcements/$id"
        CommentKind.Suggestion -> "/suggestions/$id"
    }
}

private fun commentsOn(page: Destination, comment: String): Destination? = when (page) {
    is Destination.Story -> Destination.Comments(CommentKind.Story, page.id, comment)
    is Destination.WholeStory -> Destination.Comments(CommentKind.Story, page.storyId, comment)
    is Destination.ChapterLink -> Destination.Comments(CommentKind.Chapter, page.chapterId, comment)
    is Destination.Chapter -> Destination.Comments(CommentKind.Chapter, "", comment, page.storyId, page.number)
    is Destination.Universe -> Destination.Comments(CommentKind.Universe, page.id, comment).takeIf { page.tab.isEmpty() }
    is Destination.Lore -> Destination.Comments(CommentKind.Lore, page.pageId, comment)
    is Destination.Character -> Destination.Comments(CommentKind.Character, page.id, comment)
    is Destination.Announcement -> Destination.Comments(CommentKind.Announcement, page.id, comment)
    is Destination.Suggestion -> Destination.Comments(CommentKind.Suggestion, page.id, comment)
    else -> null
}

private class Page(pattern: String, private val open: (List<String>, Map<String, String>) -> Destination) {
    private val address = Regex(pattern)

    fun match(path: String, query: Map<String, String>): Destination? =
        address.matchEntire(path)?.let { found ->
            open(found.groupValues.drop(1).map { if (anId.matches(it)) it.lowercase() else it }, query)
        }
}

private val pages = listOf(
    Page("/stories/$ID/chapters/(\\d{1,9})") { [story, number], query ->
        if (query["view"] == WHOLE) Destination.WholeStory(story) else Destination.Chapter(story, number.toInt())
    },
    Page("/stories/$ID") { [story], _ -> Destination.Story(story) },
    Page("/chapters/$ID") { [chapter], _ -> Destination.ChapterLink(chapter) },
    Page("") { _, _ -> Destination.Home },
    Page("/notifications") { _, _ -> Destination.Inbox },
    Page("/(browse|stories)") { _, _ -> Destination.Browse },
    Page("/browse/no-fandom") { _, _ -> Destination.NoFandom },
    Page("/browse/(?!universes$)([a-z0-9-]+)") { [slug], _ -> Destination.Kind(slug) },
    Page("/categories/$ID") { [fandom], _ -> Destination.Fandom(fandom) },
    Page("/categories/$ID/characters") { [fandom], _ -> Destination.Cast(fandom) },
    Page("/characters/$ID") { [character], _ -> Destination.Character(character) },
    Page("/series/$ID") { [series], _ -> Destination.Series(series) },
    Page("/users/([^/]+)") { [name], _ -> Destination.Profile(decoded(name)) },
    Page("/users/([^/]+)/(stories|series|bookmarks|universes)") { [name, tab], _ -> Destination.Profile(decoded(name), tab) },
    Page("/browse/universes") { _, _ -> Destination.Universes },
    Page("/characters/$ID/edit") { [character], _ -> Destination.EditCharacter(character) },
    Page("/universes/new") { _, _ -> Destination.StartUniverse },
    Page("/universes/$ID/settings") { [universe], _ -> Destination.UniverseSettings(universe) },
    Page("/universes/$ID/lore/new") { [universe], _ -> Destination.AddLore(universe) },
    Page("/universes/$ID/lore/$ID/edit") { [universe, page], _ -> Destination.EditLore(universe, page) },
    Page("/universes/$ID") { [universe], _ -> Destination.Universe(universe) },
    Page("/universes/$ID/(lore|characters|stories)") { [universe, tab], _ -> Destination.Universe(universe, tab) },
    Page("/universes/$ID/lore/$ID") { [universe, page], _ -> Destination.Lore(page, universe) },
    Page("/lore/$ID") { [page], _ -> Destination.Lore(page) },
    Page("/announcements") { _, _ -> Destination.Announcements },
    Page("/announcements/$ID") { [announcement], _ -> Destination.Announcement(announcement) },
    Page("/stories/new") { _, query -> Destination.PostStory(query["category"].orEmpty()) },
    Page("/stories/import") { _, _ -> Destination.Import },
    Page("/stories/$ID/edit") { [story], _ -> Destination.EditStory(story) },
    Page("/stories/$ID/chapters/new") { [story], _ -> Destination.AddChapter(story) },
    Page("/stories/$ID/chapters/(\\d{1,9})/edit") { [story, number], _ -> Destination.EditChapter(story, number.toInt()) },
    Page("/suggestions") { _, _ -> Destination.Suggestions },
    Page("/suggestions/$ID") { [suggestion], _ -> Destination.Suggestion(suggestion) },
    Page("/(about|help|terms|privacy|content-policy)") { [slug], _ -> Destination.Help(slug) },
    Page("/app") { _, _ -> Destination.Help(HelpPage.Help.slug) },
    Page("/shelf") { _, _ -> Destination.Shelf() },
    Page("/shelf/(downloads|reading|finished|following|series)") { [tab], _ -> Destination.Shelf(tab) },
    Page("/search") { _, query -> Destination.Search(searchOf(query)) },
    Page("/login(/verify)?") { _, _ -> Destination.LogIn },
    Page("/register") { _, _ -> Destination.Register },
    Page("/forgot-password") { _, _ -> Destination.ForgotPassword },
    Page("/account") { _, _ -> Destination.Account() },
    Page("/account/(sign-in|data)") { [tab], _ -> Destination.Account(tab) },
    Page("/admin") { _, _ -> Destination.Staff() },
    Page("/admin/(users|reports|wrangling|audit-log|invites|roles|announcements|genres|banned-gifs|settings)") { [section], _ -> Destination.Staff(section) },
    Page("/admin/wrangling/fandoms/$ID/move") { [fandom], _ -> Destination.MoveStories(fandom) },
    Page("/admin/users/$ID") { [member], _ -> Destination.Staff("users", member) },
    Page("/messages") { _, _ -> Destination.Letters },
    Page("/messages/new") { _, _ -> Destination.NewLetter },
    Page("/messages/to/$ID") { [member], _ -> Destination.LetterTo(member) },
    Page("/messages/$ID") { [room], _ -> Destination.Conversation(room) },
)

private fun withToken(page: String, mark: String): Destination? {
    val token = mark.removePrefix(TOKEN).takeIf { mark.startsWith(TOKEN) }.orEmpty()

    return when (page) {
        "/reset-password" -> Destination.ResetPassword(token)
        "/verify-email" -> Destination.VerifyEmail(token)
        else -> null
    }
}

fun pathOf(path: String?, query: String?, mark: String?): String =
    path.orEmpty() + query?.let { "?$it" }.orEmpty() + mark?.let { "#$it" }.orEmpty()

fun opensInApp(path: String): Boolean = path.startsWith("/") && !path.startsWith("//") && destinationOf(path) !is Destination.OnSite

fun destinationOf(path: String): Destination {
    val place = path.substringBefore('#')
    val mark = path.substringAfter('#', "")
    val page = place.substringBefore('?').trimEnd('/')
    val query = queryOf(place.substringAfter('?', ""))
    val found = withToken(page, mark) ?: pages.firstNotNullOfOrNull { it.match(page, query) }

    if (found is Destination.ResetPassword || found is Destination.VerifyEmail || (found is Destination.Conversation && mark.startsWith(ONE_LETTER))) {
        return found
    }

    if (found == null || !path.contains('#')) {
        return found ?: Destination.OnSite(path)
    }

    val comment = commentMark.matchEntire(mark)?.groupValues?.get(1)

    return comment?.let { commentsOn(found, it) } ?: found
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
