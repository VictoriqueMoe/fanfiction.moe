package moe.fanfiction.app.world

import org.commonmark.Extension
import org.commonmark.ext.autolink.AutolinkExtension
import org.commonmark.ext.gfm.strikethrough.StrikethroughExtension
import org.commonmark.ext.gfm.tables.TablesExtension
import org.commonmark.parser.Parser
import org.commonmark.renderer.html.HtmlRenderer
import org.jsoup.Jsoup

private val extensions = listOf(AutolinkExtension.create(), StrikethroughExtension.create(), TablesExtension.create())
private val parser = Parser.builder().extensions(extensions).build()
private val renderer = HtmlRenderer.builder().extensions(extensions).build()

fun markdownHtml(markdown: String): String = tablesAsRows(renderer.render(parser.parse(markdown)))

fun renderWith(extensions: List<Extension>, markdown: String): String =
    HtmlRenderer.builder().extensions(extensions).build().render(Parser.builder().extensions(extensions).build().parse(markdown))

fun tablesAsRows(html: String): String {
    val page = Jsoup.parseBodyFragment(html)
    val tables = page.select("table")

    page.outputSettings().prettyPrint(false)

    if (tables.isEmpty()) {
        return html
    }

    for (table in tables) {
        val heads = table.select("thead th").map { it.text() }
        val rows = table.select("tbody tr").joinToString("") { row ->
            val cells = row.select("td")
            val rest = cells.drop(1).mapIndexed { index, cell ->
                val head = heads.getOrNull(index + 1).orEmpty()

                if (head.isEmpty()) cell.html() else "$head: ${cell.html()}"
            }

            "<p><strong>${cells.firstOrNull()?.html().orEmpty()}</strong>${rest.joinToString("") { "<br>$it" }}</p>"
        }

        table.before(rows)
        table.remove()
    }

    return page.body().html()
}
