package moe.fanfiction.app.offline

import java.io.File
import java.time.Instant
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

const val NOTICE = "This story was downloaded for personal reading."

fun packageOf(modified: String): String =
    """<?xml version="1.0" encoding="utf-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="story-id"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:identifier id="story-id">urn:uuid:a</dc:identifier><dc:title>A &amp; B</dc:title><dc:rights>$NOTICE</dc:rights><meta property="dcterms:modified">$modified</meta></metadata><manifest></manifest><spine></spine></package>"""

fun pageOf(body: String): String =
    """<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">
<head><meta charset="utf-8"/><title>T</title><link rel="stylesheet" type="text/css" href="style.css"/></head>
<body>
$body
</body>
</html>
"""

fun epubOf(file: File, entries: Map<String, String>): File {
    ZipOutputStream(file.outputStream()).use { zip ->
        for ([name, content] in entries) {
            zip.putNextEntry(ZipEntry(name))
            zip.write(content.toByteArray())
            zip.closeEntry()
        }
    }

    return file
}

class EpubTest {
    @get:Rule
    val folder = TemporaryFolder()

    @Test
    fun `only chapters, pictures and the package are taken from a download`() {
        assertEquals(EpubPart.Chapter(12), epubPart("OEBPS/chapter-12.xhtml"))
        assertEquals(EpubPart.Picture("a_1.webp"), epubPart("OEBPS/pictures/a_1.webp"))
        assertEquals(EpubPart.Package, epubPart("OEBPS/content.opf"))
        assertNull(epubPart("OEBPS/title.xhtml"))
        assertNull(epubPart("mimetype"))
        assertNull(epubPart("OEBPS/chapter-x.xhtml"))
        assertNull(epubPart("OEBPS/chapter-99999999999999999999.xhtml"))
    }

    @Test
    fun `a picture name can never point outside the pictures folder`() {
        assertNull(epubPart("OEBPS/pictures/.."))
        assertNull(epubPart("OEBPS/pictures/../chapter-1.xhtml"))
        assertNull(epubPart("OEBPS/pictures/a/b.webp"))
        assertNull(epubPart("OEBPS/pictures/a\\b.webp"))
        assertNull(epubPart("../OEBPS/pictures/a.webp"))
    }

    @Test
    fun `the package says when the story was last edited and carries the notice`() {
        (val modified, val notice) = epubFacts(packageOf("2026-12-01T10:20:30Z"))

        assertEquals(Instant.parse("2026-12-01T10:20:30Z"), modified)
        assertEquals(NOTICE, notice)
    }

    @Test
    fun `a package with no readable date has none`() {
        assertNull(epubFacts(packageOf("yesterday")).modified)
    }

    @Test
    fun `the download and the story are the same version when their times match to the second`() {
        val modified = Instant.parse("2026-12-01T10:20:30Z")

        assertTrue(sameMoment(modified, "2026-12-01T10:20:30.987654Z"))
        assertTrue(sameMoment(modified, "2026-12-01T11:20:30+01:00"))
        assertFalse(sameMoment(modified, "2026-12-01T10:20:31Z"))
        assertFalse(sameMoment(modified, ""))
        assertFalse(sameMoment(null, "2026-12-01T10:20:30Z"))
    }

    @Test
    fun `chapter headings are worded as the site words them in a download`() {
        assertEquals("Only", chapterHeading(listOf("Only"), 0))
        assertEquals("", chapterHeading(listOf(""), 0))
        assertEquals("Chapter 2", chapterHeading(listOf("One", " "), 1))
        assertEquals("Chapter 1: One", chapterHeading(listOf("One", ""), 0))
    }

    @Test
    fun `a chapter is split into its notes, its text and its end notes`() {
        val page = pageOf(
            "<h2>Chapter 1: One</h2><div class=\"notes\"><h3>Notes</h3><p>Before</p></div>" +
                "<p>First</p><p>Second <em>line</em></p><div class=\"notes\"><h3>End notes</h3><p>After</p></div>",
        )

        (val notesBefore, val body, val notesAfter) = chapterText(page, "Chapter 1: One") { it }

        assertEquals("<p>Before</p>", notesBefore)
        assertEquals("<p>First</p><p>Second <em>line</em></p>", body)
        assertEquals("<p>After</p>", notesAfter)
    }

    @Test
    fun `a chapter with no notes and no heading is all text`() {
        (val notesBefore, val body, val notesAfter) = chapterText(pageOf("<p>Only this</p>"), "") { it }

        assertEquals("", notesBefore)
        assertEquals("<p>Only this</p>", body)
        assertEquals("", notesAfter)
    }

    @Test
    fun `a heading the writer put first in the text is kept`() {
        val untitled = chapterText(pageOf("<h2>Part one</h2><p>Text</p>"), "") { it }
        val titled = chapterText(pageOf("<h2>Chapter 1</h2><h2>Part one</h2><p>Text</p>"), "Chapter 1") { it }

        assertEquals("<h2>Part one</h2><p>Text</p>", untitled.body)
        assertEquals("<h2>Part one</h2><p>Text</p>", titled.body)
    }

    @Test
    fun `a title with two spaces in a row is still recognised as the heading`() {
        val page = pageOf("<h2>Chapter 3: Part  2</h2><div class=\"notes\"><h3>Notes</h3><p>Before</p></div><p>Text</p>")

        (val notesBefore, val body) = chapterText(page, "Chapter 3: Part  2") { it }

        assertEquals("<p>Before</p>", notesBefore)
        assertEquals("<p>Text</p>", body)
    }

    @Test
    fun `pictures carried in the download point at the phone's copy`() {
        val page = pageOf("<p>Look</p><img src=\"pictures/a.webp\" alt=\"A\"/><p><img src=\"/uploads/b.webp\"/></p>")

        val body = chapterText(page, "") { "file:///kept/$it" }.body

        assertEquals("<p>Look</p><img src=\"file:///kept/a.webp\" alt=\"A\"><p><img src=\"/uploads/b.webp\"></p>", body)
    }

    @Test
    fun `a download is unpacked into chapters and pictures`() {
        val epub = epubOf(
            folder.newFile("story.epub"),
            mapOf(
                "mimetype" to "application/epub+zip",
                "OEBPS/content.opf" to packageOf("2026-12-01T10:20:30Z"),
                "OEBPS/title.xhtml" to pageOf("<h1>A</h1>"),
                "OEBPS/chapter-1.xhtml" to pageOf("<p>One</p>"),
                "OEBPS/chapter-2.xhtml" to pageOf("<p>Two</p>"),
                "OEBPS/pictures/a.webp" to "picture",
            ),
        )
        val into = File(folder.root, "kept")

        (val facts, val chapters, val bytes) = unpack(epub, into)

        assertEquals(Instant.parse("2026-12-01T10:20:30Z"), facts.modified)
        assertEquals(2, chapters)
        assertEquals(setOf("chapter-1.xhtml", "chapter-2.xhtml", "pictures"), into.list().orEmpty().toSet())
        assertEquals("picture", File(into, "pictures/a.webp").readText())
        assertEquals(pageOf("<p>One</p>").length + pageOf("<p>Two</p>").length + "picture".length.toLong(), bytes)
    }

    @Test
    fun `a download with a chapter missing counts as having none`() {
        val epub = epubOf(
            folder.newFile("story.epub"),
            mapOf("OEBPS/chapter-1.xhtml" to pageOf("<p>One</p>"), "OEBPS/chapter-3.xhtml" to pageOf("<p>Three</p>")),
        )

        assertEquals(0, unpack(epub, File(folder.root, "kept")).chapters)
    }

}
