package moe.fanfiction.app.story

import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.waitForUpOrCancellation
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.clipRect
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.text
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.drawText
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Block
import moe.fanfiction.app.ui.ReadingWave
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.TextButton

private fun bottomOf(laid: Laid): Int {
    (val top, val height) = laid

    return top + height
}

private fun DrawScope.frames(set: PageSet, placed: List<Laid>, bar: Color, code: Color, note: Color) {
    val line = 3.dp.toPx()

    for ([index, item] in placed.withIndex()) {
        val piece = set.pieces[item.slice.leaf].piece
        val above = placed.getOrNull(index - 1)
        val before = above?.let { set.pieces[it.slice.leaf].piece }
        val bottom = bottomOf(item).toFloat()

        if (piece is Piece.Words && isBoxed(piece)) {
            val joined = before is Piece.Words && before.tone == piece.tone && before.part == piece.part
            val top = (if (joined) bottomOf(above) else item.top).toFloat()
            val left = if (piece.tone == Tone.Note) 0f else edgeInset(set.look, piece.edges).toFloat()

            drawRect(if (piece.tone == Tone.Code) code else note, Offset(left, top), Size(size.width - left, bottom - top))
        }

        for ([depth, edge] in piece.edges.withIndex()) {
            if (edge != Edge.Quote) {
                continue
            }

            val joined = before != null && before.part == piece.part && before.edges.take(depth + 1) == piece.edges.take(depth + 1)
            val top = (if (joined) bottomOf(above) else item.top).toFloat()

            drawRect(bar, Offset(edgeInset(set.look, piece.edges.take(depth)).toFloat(), top), Size(line, bottom - top))
        }
    }
}

private fun linkAt(layout: TextLayoutResult, point: Offset): String? {
    val text = layout.layoutInput.text
    val near = layout.getOffsetForPosition(point)
    val at = listOf(near, near - 1).firstOrNull { it >= 0 && it < text.length && layout.getBoundingBox(it).contains(point) } ?: return null

    return text.getLinkAnnotations(at, at + 1).firstNotNullOfOrNull { (it.item as? LinkAnnotation.Url)?.url }
}

@Composable
fun PageView(set: PageSet, page: Int, modifier: Modifier = Modifier) {
    (val ink, val rule, val sunken, val butter) = Site.colours
    val placed = remember(set, page) { layOut(set.pages.getOrElse(page) { emptyList() }, set.leaves) }

    Layout(
        content = {
            for ((val slice) in placed) {
                key(slice) {
                    SliceView(set.pieces[slice.leaf], slice, set.look.itemInset, ink)
                }
            }
        },
        modifier = modifier.drawBehind { frames(set, placed, rule, sunken, butter) },
    ) { measurables, _ ->
        val placeables = measurables.mapIndexed { index, measurable -> measurable.measure(Constraints.fixed(set.width, placed[index].height)) }

        layout(set.width, set.height) {
            for ([index, placeable] in placeables.withIndex()) {
                placeable.place(0, placed[index].top)
            }
        }
    }
}

@Composable
private fun SliceView(set: SetPiece, slice: Slice, itemInset: Int, ink: Color) {
    val inset = with(LocalDensity.current) { set.inset.toDp() }

    when (val piece = set.piece) {
        is Piece.Words -> WordsSlice(piece, set, slice, itemInset, ink)
        is Piece.Picture -> PagePicture(piece.picture, with(LocalDensity.current) { set.across.toDp() }, Modifier.padding(start = inset))
        is Piece.Rule -> Box(Modifier.padding(start = inset), contentAlignment = Alignment.Center) {
            ReadingWave(0f, Modifier.padding(horizontal = 48.dp))
        }
    }
}

@Composable
private fun WordsSlice(piece: Piece.Words, set: SetPiece, slice: Slice, itemInset: Int, ink: Color) {
    val layout = set.layout
    val links = LocalUriHandler.current
    val top = if (slice.from == 0) -set.pad.toFloat() else layout?.getLineTop(slice.from) ?: 0f
    val shown = remember(set, slice) {
        layout?.let { it.layoutInput.text.subSequence(it.getLineStart(slice.from), it.getLineEnd(slice.to - 1)) } ?: piece.text
    }
    val linked = remember(piece) { piece.text.getLinkAnnotations(0, piece.text.length).isNotEmpty() }
    val tapping = if (linked && layout != null) {
        Modifier.pointerInput(set, slice) {
            awaitEachGesture {
                val down = awaitFirstDown()
                val up = waitForUpOrCancellation() ?: return@awaitEachGesture

                if ((up.position - down.position).getDistance() <= viewConfiguration.touchSlop) {
                    linkAt(layout, Offset(up.position.x - set.inset, up.position.y + top))?.let(links::openUri)
                }
            }
        }
    } else {
        Modifier
    }

    Box(
        Modifier
            .semantics {
                text = shown

                if (piece.tone == Tone.Title || piece.tone == Tone.Heading) {
                    heading()
                }
            }
            .then(tapping)
            .drawBehind {
                if (layout == null) {
                    return@drawBehind
                }

                clipRect {
                    if (set.marker != null && slice.from == 0) {
                        translate(left = (set.inset - itemInset).toFloat(), top = set.pad.toFloat()) {
                            drawText(set.marker, color = ink)
                        }
                    }

                    translate(left = set.inset.toFloat(), top = -top) {
                        drawText(layout, color = ink)
                    }
                }
            },
    )
}

@Composable
private fun PagePicture(picture: Block.Picture, across: Dp, modifier: Modifier) {
    (val url, val description, val widest) = picture
    var failed by remember(url) { mutableStateOf(false) }

    Box(modifier, contentAlignment = if (widest == null) Alignment.Center else Alignment.CenterStart) {
        if (failed) {
            TextButton(stringResource(R.string.story_picture_not_loaded), { failed = false })
        } else {
            AsyncImage(
                model = url,
                contentDescription = description.ifEmpty { stringResource(R.string.story_picture_in_chapter) },
                contentScale = ContentScale.Fit,
                onError = { failed = true },
                modifier = Modifier.width(across).fillMaxHeight(),
            )
        }
    }
}
