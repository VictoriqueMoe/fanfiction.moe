package moe.fanfiction.app

import java.io.File
import java.util.Locale
import javax.xml.parsers.DocumentBuilderFactory
import moe.fanfiction.app.ui.Counted
import moe.fanfiction.app.ui.Fixed
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Unstopped
import moe.fanfiction.app.ui.Words
import org.w3c.dom.Element

private val names = (R.string::class.java.fields + R.plurals::class.java.fields).associate { it.getInt(null) to it.name }

private val files = File("src/main/res/values").listFiles { file -> file.name.startsWith("strings") }.orEmpty().map {
    DocumentBuilderFactory.newInstance().newDocumentBuilder().parse(it).documentElement
}

private fun elements(root: Element, tag: String): List<Element> {
    val found = root.getElementsByTagName(tag)

    return (0 until found.length).map { found.item(it) as Element }
}

private fun written(element: Element): String {
    val text = element.textContent

    return (if (text.length > 1 && text.startsWith('"') && text.endsWith('"')) text.substring(1, text.length - 1) else text)
        .replace("\\'", "'")
        .replace("\\\"", "\"")
        .replace("\\n", "\n")
}

private val strings = files.flatMap { elements(it, "string") }.associate { it.getAttribute("name") to written(it) }

private val plurals = files.flatMap { elements(it, "plurals") }.associate { plural ->
    plural.getAttribute("name") to elements(plural, "item").associate { it.getAttribute("quantity") to written(it) }
}

@JvmName("englishOrNothing")
fun english(words: Words?): String? = words?.let { english(it) }

fun english(words: Words): String = when (words) {
    is Fixed -> String.format(Locale.UK, strings.getValue(names.getValue(words.id)), *words.with.map { if (it is Words) english(it) else it }.toTypedArray())
    is Counted -> String.format(Locale.UK, plurals.getValue(names.getValue(words.id)).getValue(if (words.count == 1) "one" else "other"), words.shown)
    is Said -> words.text
    is Joined -> words.parts.joinToString(words.between) { english(it) }
    is Unstopped -> english(words.words).trimEnd('.')
}
