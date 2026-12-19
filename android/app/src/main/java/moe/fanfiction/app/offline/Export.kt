package moe.fanfiction.app.offline

import java.time.LocalDate

private const val UNSAFE = "/\\:*?\"<>|"

enum class ExportFormat(val format: String, val label: String, val mime: String) {
    Epub("epub", "EPUB", "application/epub+zip"),
    Html("html", "HTML", "text/html"),
}

data class Exported(val storyId: String, val title: String, val problem: Throwable?)

private fun fileSafe(text: String): String {
    val safe = text.map { letter ->
        when {
            letter.isISOControl() -> ' '
            letter in UNSAFE -> '-'
            else -> letter
        }
    }

    return safe.joinToString("").split(Regex("\\s+")).filter { it.isNotEmpty() }.joinToString(" ")
}

fun exportName(site: String, title: String, day: LocalDate, format: ExportFormat): String {
    val name = listOf(fileSafe(site), fileSafe(title), day.toString()).filter { it.isNotEmpty() }.joinToString(" - ")

    return "$name.${format.format}"
}
