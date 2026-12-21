package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.TextUnit
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.isSpecified
import androidx.compose.ui.unit.LayoutDirection

private val corner = 6.dp

@Composable
fun Modifier.ruledPaper(
    margin: Dp? = null,
    lines: TextUnit = TextUnit.Unspecified,
    linesFrom: Dp = 0.dp,
    top: Boolean = true,
    bottom: Boolean = true,
): Modifier {
    (val paper, val softShadow, val notebookLine, val notebookMargin) = Site.colours
    val above = if (top) corner else 0.dp
    val below = if (bottom) corner else 0.dp

    return this
        .drawBehind {
            if (bottom) {
                drawRoundRect(softShadow, topLeft = Offset(0f, 3.dp.toPx()), size = size, cornerRadius = CornerRadius(corner.toPx()))
            }
        }
        .background(paper, RoundedCornerShape(topStart = above, topEnd = above, bottomEnd = below, bottomStart = below))
        .drawBehind {
            if (lines.isSpecified) {
                val step = lines.toPx()
                var y = linesFrom.toPx() + step

                while (y < size.height - 4.dp.toPx()) {
                    drawLine(notebookLine, Offset(0f, y), Offset(size.width, y), 1.dp.toPx())
                    y += step
                }
            }
            if (margin != null) {
                val x = if (layoutDirection == LayoutDirection.Ltr) margin.toPx() else size.width - margin.toPx()
                drawRect(notebookMargin, Offset(x, 0f), Size(2.dp.toPx(), size.height))
            }
        }
}
