package moe.fanfiction.app.ui

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Outline
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawOutline
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp

data class Slant(
    val topLeft: Dp = 0.dp,
    val topRight: Dp = 0.dp,
    val bottomRight: Dp = 0.dp,
    val bottomLeft: Dp = 0.dp,
    val topLeftInset: Dp = 0.dp,
    val topRightInset: Dp = 0.dp,
    val bottomRightInset: Dp = 0.dp,
    val bottomLeftInset: Dp = 0.dp,
) : Shape {
    override fun createOutline(size: Size, layoutDirection: LayoutDirection, density: Density): Outline {
        val path = with(density) {
            Path().apply {
                moveTo(topLeftInset.toPx(), topLeft.toPx())
                lineTo(size.width - topRightInset.toPx(), topRight.toPx())
                lineTo(size.width - bottomRightInset.toPx(), size.height - bottomRight.toPx())
                lineTo(bottomLeftInset.toPx(), size.height - bottomLeft.toPx())
                close()
            }
        }

        return Outline.Generic(path)
    }
}

fun Modifier.hardShadow(shape: Shape, colour: Color, distance: Dp = 3.dp): Modifier = drawBehind {
    val outline = shape.createOutline(size, layoutDirection, this)

    translate(distance.toPx(), distance.toPx()) {
        drawOutline(outline, colour)
    }
}

fun Modifier.inkBorder(shape: Shape, colour: Color, width: Dp = 2.dp): Modifier = drawWithContent {
    drawContent()
    drawOutline(shape.createOutline(size, layoutDirection, this), colour, style = Stroke(width.toPx(), join = StrokeJoin.Round))
}

fun Modifier.dots(colour: Color, from: Float = 0f): Modifier = drawBehind {
    val step = 6.4.dp.toPx()
    val radius = 1.9.dp.toPx()
    var row = 0
    var y = 0f

    while (y <= size.height + radius) {
        val edge = if (from == 0f) 0f else size.width * from + (size.height - y) / 4
        var x = if (row % 2 == 0) 0f else step

        while (x <= size.width + radius) {
            if (x >= edge) {
                drawCircle(colour, radius, Offset(x, y))
            }
            x += step * 2
        }

        y += step
        row++
    }
}

@Composable
fun Panel(
    fill: Color,
    modifier: Modifier = Modifier,
    shape: Shape = Slant(),
    dotted: Boolean = false,
    dotsFrom: Float = 0f,
    content: @Composable BoxScope.() -> Unit,
) {
    (val ink, val hardShadow, val dots) = Site.colours
    val filled = modifier
        .hardShadow(shape, hardShadow)
        .inkBorder(shape, ink, 3.dp)
        .clip(shape)
        .drawBehind { drawRect(fill) }

    Box(if (dotted) filled.dots(dots, dotsFrom) else filled, content = content)
}
