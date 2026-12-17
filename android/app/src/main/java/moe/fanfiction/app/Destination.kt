package moe.fanfiction.app

sealed interface Destination {
    data class Story(val id: String) : Destination

    data class Chapter(val storyId: String, val number: Int) : Destination

    data class ChapterLink(val chapterId: String) : Destination

    data class OnSite(val path: String) : Destination
}

private val chapterPath = Regex("/stories/([0-9a-fA-F-]{36})/chapters/(\\d{1,9})")
private val storyPath = Regex("/stories/([0-9a-fA-F-]{36})")
private val chapterLinkPath = Regex("/chapters/([0-9a-fA-F-]{36})")

fun destinationOf(path: String): Destination {
    val page = path.substringBefore('#').substringBefore('?').trimEnd('/')
    val commentLink = path.contains('#')

    if (!commentLink) {
        chapterPath.matchEntire(page)?.let { return Destination.Chapter(it.groupValues[1], it.groupValues[2].toInt()) }
        storyPath.matchEntire(page)?.let { return Destination.Story(it.groupValues[1]) }
        chapterLinkPath.matchEntire(page)?.let { return Destination.ChapterLink(it.groupValues[1]) }
    }

    return Destination.OnSite(path)
}
