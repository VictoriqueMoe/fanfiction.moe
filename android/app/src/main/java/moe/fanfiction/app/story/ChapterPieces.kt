package moe.fanfiction.app.story

import android.content.res.Resources
import androidx.annotation.StringRes
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.style.TextAlign
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Block

sealed interface Part {
    data class Title(val text: String) : Part

    data class Notes(@StringRes val label: Int, val blocks: List<Block>) : Part

    data class Text(val block: Block) : Part
}

enum class Tone { Title, Heading, Label, Body, Note, Code }

enum class Edge { Quote, Item }

enum class Space { None, Block, Quote, Item }

sealed interface Piece {
    val part: Int
    val space: Space
    val edges: List<Edge>

    data class Words(
        override val part: Int,
        val text: AnnotatedString,
        val tone: Tone,
        override val space: Space,
        override val edges: List<Edge> = emptyList(),
        val align: TextAlign? = null,
        val marker: String = "",
        val opensBox: Boolean = false,
        val closesBox: Boolean = false,
    ) : Piece

    data class Picture(
        override val part: Int,
        val picture: Block.Picture,
        override val space: Space,
        override val edges: List<Edge> = emptyList(),
    ) : Piece

    data class Rule(override val part: Int, override val space: Space, override val edges: List<Edge> = emptyList()) : Piece
}

fun partsOf(open: OpenChapter, title: String? = null): List<Part> = buildList {
    (val before, val body, val after) = open

    if (title != null) {
        add(Part.Title(title))
    }

    if (before.isNotEmpty()) {
        add(Part.Notes(R.string.story_notes, before))
    }

    addAll(body.map(Part::Text))

    if (after.isNotEmpty()) {
        add(Part.Notes(R.string.story_end_notes, after))
    }
}

private fun marked(pieces: List<Piece>, marker: String): List<Piece> {
    val first = pieces.firstOrNull()

    if (first !is Piece.Words || first.marker.isNotEmpty()) {
        return pieces
    }

    return listOf(first.copy(marker = marker)) + pieces.drop(1)
}

private fun spread(part: Int, blocks: List<Block>, tone: Tone, first: Space, between: Space, edges: List<Edge>): List<Piece> =
    blocks.flatMapIndexed { index, block ->
        val space = if (index == 0) first else between

        when (block) {
            is Block.Paragraph -> listOf(Piece.Words(part, block.text, tone, space, edges, block.align))
            is Block.Heading -> listOf(Piece.Words(part, block.text, Tone.Heading, space, edges, block.align))
            is Block.Quote -> spread(part, block.blocks, tone, space, Space.Quote, edges + Edge.Quote)
            is Block.BulletList -> listed(part, block.items, tone, space, edges) { "•" }
            is Block.NumberedList -> listed(part, block.items, tone, space, edges) { "${block.start + it}." }
            is Block.Code -> listOf(Piece.Words(part, AnnotatedString(block.text), Tone.Code, space, edges, opensBox = true, closesBox = true))
            is Block.Picture -> listOf(Piece.Picture(part, block, space, edges))
            Block.Rule -> listOf(Piece.Rule(part, space, edges))
        }
    }

private fun listed(part: Int, items: List<List<Block>>, tone: Tone, first: Space, edges: List<Edge>, marker: (Int) -> String): List<Piece> =
    items.flatMapIndexed { index, item ->
        marked(spread(part, item, tone, if (index == 0) first else Space.Item, Space.Item, edges + Edge.Item), marker(index))
    }

private fun boxed(pieces: List<Piece>): List<Piece> = pieces.mapIndexed { index, piece ->
    if (piece is Piece.Words && piece.tone == Tone.Note) {
        piece.copy(opensBox = index == 0, closesBox = index == pieces.lastIndex)
    } else {
        piece
    }
}

fun piecesOf(parts: List<Part>, resources: Resources): List<Piece> = parts.flatMapIndexed { index, part ->
    val first = if (index == 0) Space.None else Space.Block

    when (part) {
        is Part.Title -> listOf(Piece.Words(index, AnnotatedString(part.text), Tone.Title, first))
        is Part.Notes -> listOf(Piece.Words(index, AnnotatedString(resources.getString(part.label)), Tone.Label, first)) +
            boxed(spread(index, part.blocks, Tone.Note, Space.Item, Space.Item, emptyList()))
        is Part.Text -> spread(index, listOf(part.block), Tone.Body, first, Space.Block, emptyList())
    }
}

fun firstPieceOf(pieces: List<Piece>, part: Int): Int = pieces.indexOfFirst { it.part >= part }.takeIf { it >= 0 } ?: maxOf(0, pieces.lastIndex)
