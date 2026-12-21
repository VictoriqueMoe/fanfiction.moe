package moe.fanfiction.app.story

import android.content.res.Resources
import androidx.compose.ui.text.AnnotatedString
import io.mockk.every
import io.mockk.mockk
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.ChapterDto
import moe.fanfiction.app.ui.Block
import org.junit.Assert.assertEquals
import org.junit.Test

class ChapterPiecesTest {
    private val resources = mockk<Resources> { every { getString(R.string.story_notes) } returns "Notes" }

    private fun words(text: String) = Block.Paragraph(AnnotatedString(text))

    private fun chapter(before: List<Block> = emptyList(), body: List<Block> = emptyList(), after: List<Block> = emptyList()) =
        OpenChapter(ChapterDto("c1", 1), before, body, after)

    @Test
    fun `a chapter reads title, notes, text, then end notes`() {
        val parts = partsOf(chapter(listOf(words("before")), listOf(words("one"), words("two")), listOf(words("after"))), "The Mole")

        assertEquals(
            listOf(
                Part.Title("The Mole"),
                Part.Notes(R.string.story_notes, listOf(words("before"))),
                Part.Text(words("one")),
                Part.Text(words("two")),
                Part.Notes(R.string.story_end_notes, listOf(words("after"))),
            ),
            parts,
        )
    }

    @Test
    fun `empty notes are left out, and the whole story view adds no title`() {
        assertEquals(listOf(Part.Text(words("one"))), partsOf(chapter(body = listOf(words("one")))))
    }

    @Test
    fun `notes become a label and small text that stay together`() {
        val pieces = piecesOf(listOf(Part.Title("T"), Part.Notes(R.string.story_notes, listOf(words("a"), words("b")))), resources)

        assertEquals(
            listOf(
                Piece.Words(0, AnnotatedString("T"), Tone.Title, Space.None),
                Piece.Words(1, AnnotatedString("Notes"), Tone.Label, Space.Block),
                Piece.Words(1, AnnotatedString("a"), Tone.Note, Space.Item, opensBox = true),
                Piece.Words(1, AnnotatedString("b"), Tone.Note, Space.Item, closesBox = true),
            ),
            pieces,
        )
    }

    @Test
    fun `a quote keeps its bar on every paragraph inside it`() {
        val pieces = piecesOf(listOf(Part.Text(words("first")), Part.Text(Block.Quote(listOf(words("a"), words("b"))))), resources)

        assertEquals(
            listOf(
                Piece.Words(0, AnnotatedString("first"), Tone.Body, Space.None),
                Piece.Words(1, AnnotatedString("a"), Tone.Body, Space.Block, listOf(Edge.Quote)),
                Piece.Words(1, AnnotatedString("b"), Tone.Body, Space.Quote, listOf(Edge.Quote)),
            ),
            pieces,
        )
    }

    @Test
    fun `each list item carries its marker once, and a numbered list counts from its start`() {
        val bullets = Block.BulletList(listOf(listOf(words("a"), words("more")), listOf(words("b"))))
        val numbers = Block.NumberedList(4, listOf(listOf(words("x")), listOf(words("y"))))
        val pieces = piecesOf(listOf(Part.Text(bullets), Part.Text(numbers)), resources).filterIsInstance<Piece.Words>()

        assertEquals(listOf("•", "", "•", "4.", "5."), pieces.map { it.marker })
        assertEquals(listOf(Space.None, Space.Item, Space.Item, Space.Block, Space.Item), pieces.map { it.space })
        assertEquals(listOf(listOf(Edge.Item)), pieces.map { it.edges }.distinct())
    }

    @Test
    fun `a list inside a list keeps the inner marker`() {
        val inner = Block.BulletList(listOf(listOf(words("deep"))))
        val pieces = piecesOf(listOf(Part.Text(Block.NumberedList(1, listOf(listOf(inner))))), resources).filterIsInstance<Piece.Words>()

        assertEquals(listOf("•"), pieces.map { it.marker })
        assertEquals(listOf(listOf(Edge.Item, Edge.Item)), pieces.map { it.edges })
    }

    @Test
    fun `headings, code, pictures and rules keep their kind and their part`() {
        val picture = Block.Picture("https://site/p.webp", "", null, null)
        val pieces = piecesOf(
            listOf(
                Part.Text(Block.Heading(AnnotatedString("H"), 2)),
                Part.Text(Block.Code("x = 1")),
                Part.Text(picture),
                Part.Text(Block.Rule),
            ),
            resources,
        )

        assertEquals(
            listOf(
                Piece.Words(0, AnnotatedString("H"), Tone.Heading, Space.None),
                Piece.Words(1, AnnotatedString("x = 1"), Tone.Code, Space.Block, opensBox = true, closesBox = true),
                Piece.Picture(2, picture, Space.Block),
                Piece.Rule(3, Space.Block),
            ),
            pieces,
        )
    }

    @Test
    fun `the first piece of a part is where reading carries on after changing how it reads`() {
        val pieces = piecesOf(listOf(Part.Title("T"), Part.Text(Block.Quote(listOf(words("a"), words("b")))), Part.Text(words("c"))), resources)

        assertEquals(1, firstPieceOf(pieces, 1))
        assertEquals(3, firstPieceOf(pieces, 2))
        assertEquals(3, firstPieceOf(pieces, 9))
        assertEquals(0, firstPieceOf(emptyList(), 2))
    }
}
