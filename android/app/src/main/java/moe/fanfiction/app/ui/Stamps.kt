package moe.fanfiction.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import moe.fanfiction.app.R

val ratingNames = mapOf(
    "general" to R.string.ui_rating_general,
    "teen" to R.string.ui_rating_teen,
    "mature" to R.string.ui_rating_mature,
    "explicit" to R.string.ui_rating_explicit,
    "not_rated" to R.string.ui_rating_not_rated,
)

private val ratingStamps = mapOf(
    "general" to R.string.ui_stamp_general,
    "teen" to R.string.ui_stamp_teen,
    "mature" to R.string.ui_stamp_mature,
    "explicit" to R.string.ui_stamp_explicit,
    "not_rated" to R.string.ui_stamp_not_rated,
)

@Composable
private fun ratingColour(rating: String): Color = when (rating) {
    "general" -> Site.colours.ratingGeneral
    "teen" -> Site.colours.ratingTeen
    "mature" -> Site.colours.ratingMature
    "explicit" -> Site.colours.ratingExplicit
    else -> Site.colours.ratingUnrated
}

@Composable
fun RatingStamp(rating: String, modifier: Modifier = Modifier, large: Boolean = false) {
    val colour = ratingColour(rating)
    val side = if (large) 64.dp else 52.dp
    val name = stringResource(ratingNames[rating] ?: R.string.ui_rating_not_rated)

    Box(
        contentAlignment = Alignment.Center,
        modifier = modifier
            .rotate(-12f)
            .defaultMinSize(side, side)
            .border(1.5.dp, colour, CircleShape)
            .padding(3.dp)
            .border(1.dp, colour, CircleShape)
            .clearAndSetSemantics { contentDescription = name },
    ) {
        Text(
            text = stringResource(ratingStamps[rating] ?: R.string.ui_stamp_not_rated),
            color = colour,
            textAlign = TextAlign.Center,
            style = SiteText.hand.copy(fontSize = if (large) 15.sp else 12.sp, lineHeight = if (large) 16.sp else 13.sp),
            modifier = Modifier.padding(5.dp),
        )
    }
}

@Composable
fun Stamp(text: String, modifier: Modifier = Modifier, onPaper: Boolean = false) {
    val colour = Site.colours.stamp

    Text(
        text = text,
        color = colour,
        style = SiteText.hand,
        modifier = modifier
            .rotate(-3f)
            .background(if (onPaper) Site.colours.paper else Color.Transparent, RoundedCornerShape(5.dp))
            .border(2.dp, colour, RoundedCornerShape(5.dp))
            .padding(horizontal = 8.dp, vertical = 2.dp),
    )
}
