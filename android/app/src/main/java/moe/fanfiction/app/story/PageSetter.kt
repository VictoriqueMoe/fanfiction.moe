package moe.fanfiction.app.story

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.TextMeasurer
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.times
import kotlin.math.ceil
import kotlin.math.roundToInt
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.displayFont

private const val TITLE_SIZE = 1.6f
private const val TITLE_LEADING = 1.15f
private const val CODE_SIZE = 0.85f
private const val PICTURE_ROOM = 2

data class PageLook(
    val body: TextStyle,
    val title: TextStyle,
    val heading: TextStyle,
    val label: TextStyle,
    val note: TextStyle,
    val code: TextStyle,
    val link: Color,
    val blockGap: Int,
    val quoteGap: Int,
    val itemGap: Int,
    val quoteInset: Int,
    val itemInset: Int,
    val boxInset: Int,
    val ruleHeight: Int,
    val pictureRoom: Int,
    val density: Float,
)

class SetPiece(
    val piece: Piece,
    val layout: TextLayoutResult?,
    val marker: TextLayoutResult?,
    val inset: Int,
    val pad: Int = 0,
    val across: Int = 0,
)

class PageSet(val pieces: List<SetPiece>, val leaves: List<Leaf>, val pages: List<List<Slice>>, val width: Int, val height: Int, val look: PageLook)

fun titleStyle(body: TextStyle): TextStyle =
    body.copy(fontFamily = displayFont, fontSize = TITLE_SIZE * body.fontSize, lineHeight = TITLE_SIZE * TITLE_LEADING * body.fontSize)

@Composable
fun pageLook(body: TextStyle): PageLook {
    val density = LocalDensity.current
    val link = Site.colours.accent

    return remember(body, density, link) {
        with(density) {
            PageLook(
                body = body,
                title = titleStyle(body),
                heading = SiteText.heading,
                label = SiteText.hand,
                note = SiteText.small,
                code = body.copy(fontFamily = FontFamily.Monospace, fontSize = CODE_SIZE * body.fontSize),
                link = link,
                blockGap = 16.dp.roundToPx(),
                quoteGap = 10.dp.roundToPx(),
                itemGap = 6.dp.roundToPx(),
                quoteInset = 16.dp.roundToPx(),
                itemInset = 26.dp.roundToPx(),
                boxInset = 12.dp.roundToPx(),
                ruleHeight = 28.dp.roundToPx(),
                pictureRoom = (PICTURE_ROOM * body.fontSize).roundToPx(),
                density = this.density,
            )
        }
    }
}

fun isBoxed(piece: Piece): Boolean = piece is Piece.Words && (piece.tone == Tone.Note || piece.tone == Tone.Code)

fun edgeInset(look: PageLook, edges: List<Edge>): Int {
    (val quoteInset, val itemInset) = look

    return edges.sumOf { if (it == Edge.Quote) quoteInset else itemInset }
}

private fun styleOf(look: PageLook, tone: Tone): TextStyle = when (tone) {
    Tone.Title -> look.title
    Tone.Heading -> look.heading
    Tone.Label -> look.label
    Tone.Body -> look.body
    Tone.Note -> look.note
    Tone.Code -> look.code
}

private fun gapOf(look: PageLook, space: Space): Int = when (space) {
    Space.None -> 0
    Space.Block -> look.blockGap
    Space.Quote -> look.quoteGap
    Space.Item -> look.itemGap
}

private fun withLinks(text: AnnotatedString, colour: Color): AnnotatedString {
    val links = text.getLinkAnnotations(0, text.length)

    if (links.isEmpty()) {
        return text
    }

    return buildAnnotatedString {
        append(text)
        for (link in links) {
            addStyle(SpanStyle(color = colour, textDecoration = TextDecoration.Underline), link.start, link.end)
        }
    }
}

private fun setWords(piece: Piece.Words, look: PageLook, width: Int, measurer: TextMeasurer): Pair<SetPiece, Leaf> {
    (val text, val tone, val space, val edges, val align, val marker, val opensBox, val closesBox) = piece
    val box = if (isBoxed(piece)) look.boxInset else 0
    val inset = edgeInset(look, edges) + box
    val style = styleOf(look, tone)
    val layout = measurer.measure(
        text = withLinks(text, look.link),
        style = style.copy(textAlign = align ?: TextAlign.Unspecified),
        constraints = Constraints.fixedWidth(maxOf(1, width - inset - box)),
    )
    val label = if (marker.isEmpty()) null else measurer.measure(marker, style)
    val above = if (opensBox) box else 0
    val below = if (closesBox) box else 0
    val last = layout.lineCount - 1
    val lines = List(layout.lineCount) { ceil(layout.getLineBottom(it)).toInt() + above + if (it == last) below else 0 }
    val headed = tone == Tone.Title || tone == Tone.Heading || tone == Tone.Label

    return SetPiece(piece, layout, label, inset, above) to Leaf(lines, gapOf(look, space), headed)
}

private fun widestMarker(pieces: List<Piece>, look: PageLook, measurer: TextMeasurer): Int = pieces
    .filterIsInstance<Piece.Words>()
    .filter { it.marker.isNotEmpty() }
    .distinctBy { it.marker to it.tone }
    .maxOfOrNull { (val tone, val marker) -> measurer.measure(marker, styleOf(look, tone)).size.width } ?: 0

private fun setPicture(piece: Piece.Picture, look: PageLook, width: Int, height: Int, sizes: Map<String, IntSize>): Pair<SetPiece, Leaf> {
    (val url, val known = width, val tall = height, val widest, val tallest) = piece.picture
    val inset = edgeInset(look, piece.edges)
    val room = maxOf(1, width - inset)
    val natural = sizes[url]
    val sized = known != null && tall != null && known > 0 && tall > 0
    val shape = if (sized) known.toFloat() / tall else natural?.let { it.width.toFloat() / it.height }
    val wide = listOfNotNull(known ?: natural?.width, widest).minOrNull()
    val most = listOfNotNull(maxOf(1, height - look.pictureRoom), tallest?.let { (it * look.density).roundToInt() }).min()
    val across = if (wide == null) room else minOf(room, (wide * look.density).roundToInt())
    val down = if (shape == null) most else minOf(most, maxOf(1, (across / shape).roundToInt()))

    return SetPiece(piece, null, null, inset, across = across) to Leaf(listOf(down), gapOf(look, piece.space))
}

suspend fun setPages(
    pieces: List<Piece>,
    usual: PageLook,
    width: Int,
    height: Int,
    sizes: Map<String, IntSize>,
    measurer: TextMeasurer,
): PageSet = withContext(Dispatchers.Default) {
    val look = usual.copy(itemInset = maxOf(usual.itemInset, widestMarker(pieces, usual, measurer) + usual.itemGap))
    val set = pieces.map { piece ->
        ensureActive()

        when (piece) {
            is Piece.Words -> setWords(piece, look, width, measurer)
            is Piece.Picture -> setPicture(piece, look, width, height, sizes)
            is Piece.Rule -> {
                SetPiece(piece, null, null, edgeInset(look, piece.edges)) to Leaf(listOf(look.ruleHeight), gapOf(look, piece.space))
            }
        }
    }
    val leaves = set.map { it.second }

    PageSet(set.map { it.first }, leaves, cutPages(leaves, height), width, height, look)
}
