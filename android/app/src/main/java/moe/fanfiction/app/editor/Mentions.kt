package moe.fanfiction.app.editor

private val mention = Regex("(?:^|\\s)@([a-zA-Z0-9_-]{2,})$")

fun Draft.mentioning(): String? = if (from == to) mention.find(text.substring(0, from))?.groupValues?.get(1) else null

fun Draft.mention(typed: String, username: String): Draft = replace(from - typed.length - 1, from, "@$username ")

fun Draft.withWord(word: String): Draft {
    val spacer = if (text.isEmpty() || text.last().isWhitespace()) "" else " "
    val added = replace(text.length, text.length, "$spacer$word ")

    return added.copy(from = added.text.length, to = added.text.length)
}
