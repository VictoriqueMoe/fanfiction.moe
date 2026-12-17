package moe.fanfiction.app.ui

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.unit.dp

private val leftPage = PathParser().parsePathString("M5 9c4-2 8-2 12 1v19c-4-3-8-3-12-1z").toPath()
private val rightPage = PathParser().parsePathString("M17 10c4-3 8-3 12-1v19c-4-2-8-2-12 1z").toPath()
private val pencil = PathParser().parsePathString("M24 3l5 5-9 9-6 1 1-6z").toPath()

@Composable
fun LibraryLogo(modifier: Modifier = Modifier) {
    (val ink, val radish, val taro, val butter) = Site.colours
    val line = Stroke(2f, cap = StrokeCap.Round, join = StrokeJoin.Round)

    Canvas(modifier.size(34.dp)) {
        scale(size.width / 34f, Offset.Zero) {
            for ([path, fill] in listOf(leftPage to taro, rightPage to radish, pencil to butter)) {
                drawPath(path, fill)
                drawPath(path, ink, style = line)
            }
        }
    }
}
