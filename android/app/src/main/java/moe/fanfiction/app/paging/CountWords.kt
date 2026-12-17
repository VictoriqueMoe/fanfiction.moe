package moe.fanfiction.app.paging

import java.text.NumberFormat
import java.util.Locale

fun counted(number: Int): String = NumberFormat.getIntegerInstance(Locale.UK).format(number)

fun countOf(number: Int, one: String, many: String, capped: Boolean = false): String =
    "${counted(number)}${if (capped) "+" else ""} ${if (number == 1 && !capped) one else many}"

fun hiddenWords(hidden: Int, capped: Boolean = false): String = "${counted(hidden)}${if (capped) "+" else ""} hidden due to filters"

fun storiesShown(shown: Int, hidden: Int): String {
    val stories = countOf(shown, "story", "stories")

    return if (hidden > 0) "$stories and ${hiddenWords(hidden)}" else stories
}

fun countLine(state: PagedState<*>, one: String, many: String): String {
    val shown = countOf(state.total, one, many, state.totalCapped)

    return if (state.hidden > 0) "$shown and ${hiddenWords(state.hidden, state.hiddenCapped)}" else shown
}
