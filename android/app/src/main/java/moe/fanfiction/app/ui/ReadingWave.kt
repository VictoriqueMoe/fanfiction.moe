package moe.fanfiction.app.ui

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.clipRect
import androidx.compose.ui.unit.dp

@Composable
fun ReadingWave(fraction: Float, modifier: Modifier = Modifier) {
    val colours = Site.colours

    Canvas(modifier.fillMaxWidth().height(12.dp)) {
        val half = 14.dp.toPx()
        val middle = size.height / 2
        val line = Stroke(3.dp.toPx(), cap = StrokeCap.Round)
        var up = true
        var x = 0f
        val wave = Path().apply {
            moveTo(0f, middle)
            while (x < size.width) {
                quadraticTo(x + half / 2, if (up) -middle / 2 else size.height + middle / 2, x + half, middle)
                x += half
                up = !up
            }
        }

        clipRect {
            drawPath(wave, colours.rule, style = line)
        }
        clipRect(right = size.width * fraction.coerceIn(0f, 1f)) {
            drawPath(wave, colours.accent, style = line)
        }
    }
}
