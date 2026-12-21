package moe.fanfiction.app.ui

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.LocalTextStyle
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.text.ExperimentalTextApi
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontVariation
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.unit.sp
import moe.fanfiction.app.R

val interfaceFont = FontFamily(Font(R.font.short_stack))
val displayFont = FontFamily(Font(R.font.darumadrop_one))
val handFont = FontFamily(Font(R.font.yomogi))

@OptIn(ExperimentalTextApi::class)
private fun literata(weight: FontWeight, style: FontStyle) = Font(
    resId = if (style == FontStyle.Italic) R.font.literata_italic else R.font.literata,
    weight = weight,
    style = style,
    variationSettings = FontVariation.Settings(FontVariation.weight(weight.weight)),
)

val readingFont = FontFamily(
    literata(FontWeight.Normal, FontStyle.Normal),
    literata(FontWeight.Bold, FontStyle.Normal),
    literata(FontWeight.Normal, FontStyle.Italic),
    literata(FontWeight.Bold, FontStyle.Italic),
)

private val LocalPalette = staticCompositionLocalOf { lightPalette }

object Site {
    val colours: Palette
        @Composable get() = LocalPalette.current
}

object SiteText {
    val body = TextStyle(fontFamily = interfaceFont, fontSize = 16.sp, lineHeight = 23.sp, textDirection = TextDirection.Content)
    val small = body.copy(fontSize = 14.sp, lineHeight = 20.sp)
    val hand = body.copy(fontFamily = handFont, fontSize = 16.sp, lineHeight = 21.sp)
    val title = body.copy(fontFamily = displayFont, fontSize = 33.sp, lineHeight = 36.sp)
    val heading = body.copy(fontFamily = displayFont, fontSize = 22.sp, lineHeight = 26.sp)
    val reading = body.copy(fontFamily = readingFont, fontSize = 18.sp, lineHeight = 30.sp)
}

private val siteTypography = with(Typography()) {
    copy(
        bodyLarge = bodyLarge.copy(fontFamily = interfaceFont),
        bodyMedium = bodyMedium.copy(fontFamily = interfaceFont),
        bodySmall = bodySmall.copy(fontFamily = interfaceFont),
    )
}

@Composable
fun SiteTheme(dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    val palette = if (dark) darkPalette else lightPalette
    val scheme = if (dark) darkColorScheme() else lightColorScheme()

    MaterialTheme(
        colorScheme = scheme.copy(
            primary = palette.accent,
            onPrimary = palette.page,
            background = palette.page,
            onBackground = palette.ink,
            surface = palette.paper,
            onSurface = palette.ink,
            error = palette.danger,
        ),
        typography = siteTypography,
    ) {
        CompositionLocalProvider(
            LocalPalette provides palette,
            LocalContentColor provides palette.ink,
            LocalTextStyle provides SiteText.body.copy(color = palette.ink),
            content = content,
        )
    }
}
