package moe.fanfiction.app.offline

import java.io.File
import java.time.Instant
import java.time.format.DateTimeParseException
import java.time.temporal.ChronoUnit
import java.util.zip.ZipFile
import org.jsoup.Jsoup
import org.jsoup.nodes.Document
import org.jsoup.nodes.Element
import org.jsoup.nodes.Node
import org.jsoup.nodes.TextNode
import org.jsoup.parser.Parser

const val PICTURES = "pictures"
private const val PACKAGE = "OEBPS/content.opf"
private const val NOTES = "Notes"
private const val END_NOTES = "End notes"
private val chapterEntry = Regex("""OEBPS/chapter-(\d+)\.xhtml""")
private val pictureEntry = Regex("""OEBPS/$PICTURES/([^/\\]+)""")

sealed interface EpubPart {
    data class Chapter(val number: Int) : EpubPart

    data class Picture(val name: String) : EpubPart

    data object Package : EpubPart
}

data class EpubFacts(val modified: Instant?, val notice: String)

data class Unpacked(val facts: EpubFacts, val chapters: Int, val bytes: Long)

data class ChapterText(val notesBefore: String, val body: String, val notesAfter: String)

fun chapterFile(number: Int): String = "chapter-$number.xhtml"

fun epubPart(name: String): EpubPart? {
    if (name == PACKAGE) {
        return EpubPart.Package
    }

    chapterEntry.matchEntire(name)?.let { match ->
        return match.groupValues[1].toIntOrNull()?.let(EpubPart::Chapter)
    }

    val picture = pictureEntry.matchEntire(name)?.groupValues?.get(1)

    return if (picture == null || picture == "." || picture == "..") null else EpubPart.Picture(picture)
}

fun sameMoment(first: Instant?, second: String): Boolean {
    val other = try {
        Instant.parse(second)
    } catch (_: DateTimeParseException) {
        return false
    }

    return first != null && first.truncatedTo(ChronoUnit.SECONDS) == other.truncatedTo(ChronoUnit.SECONDS)
}

fun epubFacts(opf: String): EpubFacts {
    val document = Jsoup.parse(opf, "", Parser.xmlParser())
    val modified = document.select("meta[property=dcterms:modified]").text()

    return EpubFacts(
        modified = try {
            Instant.parse(modified)
        } catch (_: DateTimeParseException) {
            null
        },
        notice = document.getElementsByTag("dc:rights").text(),
    )
}

fun chapterHeading(titles: List<String>, index: Int): String {
    val title = titles[index]

    if (titles.size == 1) {
        return title
    }

    val label = "Chapter ${index + 1}"

    return if (title.isBlank()) label else "$label: $title"
}

private fun isBlankText(node: Node): Boolean = node is TextNode && node.isBlank

private fun notesBox(node: Node?, label: String): Element? {
    val box = node as? Element ?: return null
    val heading = box.firstElementChild() ?: return null
    val labelled = heading.normalName() == "h3" && heading.text() == label

    return if (box.normalName() == "div" && box.hasClass("notes") && labelled) box else null
}

private fun withoutLabel(box: Element): String {
    box.firstElementChild()?.remove()

    return box.html()
}

fun chapterText(xhtml: String, heading: String, picture: (String) -> String): ChapterText {
    val document = Jsoup.parse(xhtml)
    document.outputSettings(Document.OutputSettings().prettyPrint(false))

    val nodes = document.body().childNodes().dropWhile(::isBlankText).dropLastWhile(::isBlankText).toMutableList()
    val first = nodes.firstOrNull() as? Element

    if (heading.isNotEmpty() && first?.normalName() == "h2" && first.wholeText() == heading) {
        nodes.removeAt(0)
    }

    val before = notesBox(nodes.firstOrNull(), NOTES)

    if (before != null) {
        nodes.removeAt(0)
    }

    val after = notesBox(nodes.lastOrNull(), END_NOTES)

    if (after != null) {
        nodes.removeAt(nodes.lastIndex)
    }

    for (node in nodes) {
        val pictures = (node as? Element)?.select("img[src^=$PICTURES/]").orEmpty()

        for (found in pictures) {
            found.attr("src", picture(found.attr("src").removePrefix("$PICTURES/")))
        }
    }

    return ChapterText(
        notesBefore = before?.let(::withoutLabel).orEmpty(),
        body = nodes.joinToString("") { it.outerHtml() },
        notesAfter = after?.let(::withoutLabel).orEmpty(),
    )
}

fun unpack(epub: File, into: File): Unpacked {
    var facts = EpubFacts(null, "")
    var bytes = 0L
    val chapters = mutableSetOf<Int>()

    ZipFile(epub).use { zip ->
        for (entry in zip.entries()) {
            val target = when (val part = epubPart(entry.name)) {
                is EpubPart.Chapter -> {
                    chapters += part.number
                    File(into, chapterFile(part.number))
                }
                is EpubPart.Picture -> File(File(into, PICTURES), part.name)
                EpubPart.Package -> {
                    facts = epubFacts(zip.getInputStream(entry).use { it.readBytes().decodeToString() })
                    null
                }
                null -> null
            } ?: continue

            target.parentFile?.mkdirs()
            zip.getInputStream(entry).use { from ->
                target.outputStream().use { bytes += from.copyTo(it) }
            }
        }
    }

    val inOrder = chapters.size == (chapters.maxOrNull() ?: 0)

    return Unpacked(facts, if (inOrder) chapters.size else 0, bytes)
}
