package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.GenericShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.RoundRect
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathOperation
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import moe.fanfiction.app.R

private val tailWidth = 12.dp

@Composable
fun SpeechBubble(unread: Boolean, modifier: Modifier = Modifier, content: @Composable ColumnScope.() -> Unit) {
    (val paper, val ink, val hardShadow, val stamp) = Site.colours
    val inner = Modifier.fillMaxWidth().padding(start = tailWidth + 13.dp, end = 13.dp, top = 9.dp, bottom = 9.dp)

    if (!unread) {
        Column(modifier.then(inner), content = content)
        return
    }

    val shape = with(LocalDensity.current) {
        val tail = tailWidth.toPx()
        val radius = 18.dp.toPx()
        val tailTop = 18.dp.toPx()
        val tailTip = 27.dp.toPx()
        val tailBottom = 33.dp.toPx()

        GenericShape { size, _ ->
            val body = Path().apply { addRoundRect(RoundRect(Rect(tail, 0f, size.width, size.height), CornerRadius(radius))) }
            val point = Path().apply {
                moveTo(tail + 1f, tailTop)
                lineTo(0f, tailTip)
                lineTo(tail + 1f, tailBottom)
                close()
            }

            op(body, point, PathOperation.Union)
        }
    }

    Box(modifier.padding(top = 8.dp)) {
        Column(
            modifier = Modifier
                .hardShadow(shape, hardShadow)
                .background(paper, shape)
                .inkBorder(shape, ink)
                .then(inner),
            content = content,
        )
        Text(
            text = stringResource(R.string.ui_new),
            color = stamp,
            style = SiteText.heading.copy(fontSize = 14.sp, lineHeight = 18.sp),
            modifier = Modifier
                .align(Alignment.TopEnd)
                .offset(x = (-10).dp, y = (-12).dp)
                .rotate(-3f)
                .background(paper, RoundedCornerShape(5.dp))
                .inkBorder(RoundedCornerShape(5.dp), stamp)
                .padding(horizontal = 7.dp, vertical = 1.dp),
        )
    }
}
