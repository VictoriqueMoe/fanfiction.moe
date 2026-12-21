package moe.fanfiction.app.paging

import androidx.annotation.PluralsRes
import java.text.NumberFormat
import java.util.Locale
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

fun counted(number: Int): String = NumberFormat.getIntegerInstance(Locale.UK).format(number)

fun hidden(count: Int, capped: Boolean = false): Words = words(R.string.hidden_due_to_filters, counted(count) + if (capped) "+" else "")

fun shownAndHidden(shown: Words, hiddenCount: Int, hiddenCapped: Boolean = false): Words =
    if (hiddenCount > 0) words(R.string.shown_and_hidden, shown, hidden(hiddenCount, hiddenCapped)) else shown

fun countLine(state: PagedState<*>, @PluralsRes noun: Int): Words =
    shownAndHidden(pluralWords(noun, state.total, state.totalCapped), state.hidden, state.hiddenCapped)
