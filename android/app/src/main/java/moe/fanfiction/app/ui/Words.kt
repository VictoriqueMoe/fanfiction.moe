package moe.fanfiction.app.ui

import android.content.Context
import android.content.res.Configuration
import android.content.res.Resources
import androidx.annotation.PluralsRes
import androidx.annotation.StringRes
import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalResources
import java.util.Locale
import moe.fanfiction.app.paging.counted

private const val UNCOUNTED = Int.MAX_VALUE

sealed interface Words

data class Fixed(@StringRes val id: Int, val with: List<Any> = emptyList()) : Words

data class Counted(@PluralsRes val id: Int, val count: Int, val shown: String) : Words

data class Said(val text: String) : Words

data class Joined(val parts: List<Words>, val between: String = " ") : Words

data class Unstopped(val words: Words) : Words

fun words(@StringRes id: Int, vararg with: Any): Words = Fixed(id, with.toList())

fun pluralWords(@PluralsRes id: Int, count: Int, capped: Boolean = false): Words =
    Counted(id, if (capped) UNCOUNTED else count, counted(count) + if (capped) "+" else "")

fun plainPluralWords(@PluralsRes id: Int, count: Int): Words = Counted(id, count, "$count")

fun Context.inSiteLanguage(): Context = createConfigurationContext(Configuration(resources.configuration).apply { setLocale(Locale.UK) })

fun Resources.textOf(words: Words): String = when (words) {
    is Fixed -> getString(words.id, *words.with.map { if (it is Words) textOf(it) else it }.toTypedArray())
    is Counted -> getQuantityString(words.id, words.count, words.shown)
    is Said -> words.text
    is Joined -> words.parts.joinToString(words.between) { textOf(it) }
    is Unstopped -> textOf(words.words).trimEnd('.')
}

@Composable
fun textOf(words: Words): String = LocalResources.current.textOf(words)
