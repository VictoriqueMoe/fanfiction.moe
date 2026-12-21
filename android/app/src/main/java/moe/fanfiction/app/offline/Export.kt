package moe.fanfiction.app.offline

import java.time.LocalDate

private const val UNSAFE = "/\\:*?\"<>|"

enum class ExportFormat(val format: String, val label: String, val mime: String) {
    Epub("epub", "EPUB", "application/epub+zip"),
    Html("html", "HTML", "text/html"),
}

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

private fun fileName(site: String, title: String, day: LocalDate, extension: String): String {
    val name = listOf(fileSafe(site), fileSafe(title), day.toString()).filter { it.isNotEmpty() }.joinToString(" - ")

    return "$name.$extension"
}

fun exportName(site: String, title: String, day: LocalDate, format: ExportFormat): String = fileName(site, title, day, format.format)

fun backupName(site: String, day: LocalDate): String = fileName(site, "backup", day, "zip")
