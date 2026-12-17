package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp

@Composable
fun TapedNote(
    modifier: Modifier = Modifier,
    tilt: Float = -0.8f,
    fill: Color = Site.colours.butter,
    content: @Composable ColumnScope.() -> Unit,
) {
    (val softShadow, val tape) = Site.colours

    Box(modifier.padding(top = 10.dp).rotate(tilt)) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .drawBehind {
                    drawRoundRect(softShadow,topLeft = Offset(0f, 3.dp.toPx()), size = size, cornerRadius = CornerRadius(3.dp.toPx()))
                }
                .background(fill, RoundedCornerShape(3.dp))
                .padding(start = 14.dp, end = 14.dp, top = 15.dp, bottom = 10.dp),
            content = content,
        )
        Box(
            Modifier
                .align(Alignment.TopCenter)
                .offset(y = (-9).dp)
                .rotate(-4f)
                .size(74.dp, 19.dp)
                .background(tape),
        )
    }
}
