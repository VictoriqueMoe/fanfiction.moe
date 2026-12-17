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
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

val ratingNames = mapOf(
    "general" to "General audiences",
    "teen" to "Teen and up",
    "mature" to "Mature",
    "explicit" to "Explicit",
    "not_rated" to "Not rated",
)

private val ratingStamps = mapOf(
    "general" to "ALL\nAGES",
    "teen" to "TEEN\n13+",
    "mature" to "MATURE\n17+",
    "explicit" to "ADULT\n18+",
    "not_rated" to "NOT\nRATED",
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

    Box(
        contentAlignment = Alignment.Center,
        modifier = modifier
            .rotate(-12f)
            .defaultMinSize(side, side)
            .border(1.5.dp, colour, CircleShape)
            .padding(3.dp)
            .border(1.dp, colour, CircleShape)
            .clearAndSetSemantics { contentDescription = ratingNames[rating] ?: "Not rated" },
    ) {
        Text(
            text = ratingStamps[rating] ?: "NOT\nRATED",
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
