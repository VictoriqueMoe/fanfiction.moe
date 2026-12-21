package moe.fanfiction.app.story

import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.sp
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.handFont
import moe.fanfiction.app.ui.interfaceFont
import moe.fanfiction.app.ui.readingFont

const val PAGES = "pages"
const val SCROLL = "scroll"
const val WIDE_SCREEN = 640

private const val BOOK = "serif"
private const val HAND = "hand"
private const val MEDIUM = "medium"
private const val COMFORTABLE = "comfortable"
private const val REM = 16

val typefaces = listOf(BOOK to R.string.story_typeface_book, HAND to R.string.story_typeface_hand, "sans" to R.string.story_typeface_site)
val textSizes = listOf("small" to R.string.story_text_small, MEDIUM to R.string.story_text_medium, "large" to R.string.story_text_large, "huge" to R.string.story_text_huge)
val lineWidths = listOf("narrow" to R.string.story_width_narrow, MEDIUM to R.string.story_width_medium, "wide" to R.string.story_width_wide, "full" to R.string.story_width_full)
val lineSpacings = listOf("compact" to R.string.story_spacing_compact, COMFORTABLE to R.string.story_spacing_comfortable, "airy" to R.string.story_spacing_airy)
val layouts = listOf(PAGES to R.string.story_layout_pages, SCROLL to R.string.story_layout_scroll)

data class Look(val typeface: String, val size: String, val measure: String, val leading: String, val layout: String)

private fun <T> chosen(value: T, choices: List<Pair<T, Int>>, usual: T): T = if (choices.any { it.first == value }) value else usual

fun lookOf(settings: SettingsDto): Look {
    (val readerTypeface, val readerSize, val readerMeasure, val readerLeading, val readerLayout) = settings

    return Look(
        typeface = chosen(readerTypeface, typefaces, BOOK),
        size = chosen(readerSize, textSizes, MEDIUM),
        measure = chosen(readerMeasure, lineWidths, MEDIUM),
        leading = chosen(readerLeading, lineSpacings, COMFORTABLE),
        layout = chosen(readerLayout, layouts, PAGES),
    )
}

private fun remOf(look: Look, wide: Boolean): Float = when {
    look.size == "small" -> if (wide) 1f else 0.95f
    look.size == "large" -> if (wide) 1.35f else 1.22f
    look.size == "huge" -> if (wide) 1.6f else 1.4f
    look.typeface == HAND -> 1.25f
    else -> if (wide) 1.18f else 1.08f
}

fun readingStyle(look: Look, wide: Boolean): TextStyle {
    val size = (remOf(look, wide) * REM).sp
    val spacing = when (look.leading) {
        "compact" -> 1.5f
        "airy" -> 2.1f
        else -> 1.85f
    }
    val font = when (look.typeface) {
        HAND -> handFont
        "sans" -> interfaceFont
        else -> readingFont
    }

    return SiteText.reading.copy(fontFamily = font, fontSize = size, lineHeight = size * spacing)
}

fun lineWidthOf(look: Look): Int? = when (look.measure) {
    "narrow" -> 34
    "wide" -> 56
    "full" -> null
    else -> 44
}
