package moe.fanfiction.app.search

import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.net.dto.FacetsDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.UserDto
import org.junit.Assert.assertEquals
import org.junit.Test

class SearchWordsTest {
    private val facets = FacetsDto(
        category = mapOf("a" to 2, "b" to 1200),
        status = mapOf("in_progress" to 3),
        rating = mapOf("teen" to 4),
        length = mapOf("over-10k" to 1),
        categoryNames = mapOf("a" to "Harbour", "b" to "Meridian"),
    )

    private fun labels(asked: SearchRoute, name: String) =
        narrowings(asked, facets) { "Language $it" }.first { it.name == name }.choices.map { it.label }

    @Test
    fun `a search asks for every rating and the closest match first, as the site does`() {
        val query = SearchRoute(q = "lamp", genre = "Fantasy").toQuery()

        assertEquals(mapOf("q" to "lamp", "genre_a" to "Fantasy", "rating" to "all", "sort" to "relevance", "facets" to "1", "hidden" to "1"), query)
        assertEquals("updated", SearchRoute(tag = "slow burn").toQuery()["sort"])
        assertEquals("teen", SearchRoute(rating = "teen").toQuery()["rating"])
    }

    @Test
    fun `filters show how many stories each would leave, most first`() {
        assertEquals(listOf("Any", "Meridian (1,200)", "Harbour (2)"), labels(SearchRoute(), "category"))
        assertEquals(listOf("Any", "In progress (3)"), labels(SearchRoute(), "status"))
        assertEquals(listOf("Any"), labels(SearchRoute(), "language"))
    }

    @Test
    fun `a filter that leaves nothing can still be seen and taken off`() {
        assertEquals(listOf("Any", "Language ja"), labels(SearchRoute(language = "ja"), "language"))
        assertEquals(
            listOf(SearchChip("Tagged “slow burn”", SearchRoute(q = "lamp", category = "a")), SearchChip("Harbour", SearchRoute(q = "lamp", tag = "slow burn"))),
            searchChips(SearchRoute(q = "lamp", tag = "slow burn", category = "a"), facets) { it },
        )
    }

    @Test
    fun `results say what they are`() {
        val wren = UserDto(username = "wren", displayName = "Wren")

        assertEquals("Story by Anonymous", searchHint(SearchResultDto("fanfic")))
        assertEquals("Fandom, Anime & Manga", searchHint(SearchResultDto("fandom", parentTitle = "Anime & Manga")))
        assertEquals("Fandom, 1 story and 2 hidden due to filters", searchHint(SearchResultDto("fandom", storyCount = 1, hiddenCount = 2)))
        assertEquals("Universe by Wren", searchHint(SearchResultDto("universe", author = wren)))
        assertEquals("Character", searchHint(SearchResultDto("character")))
        assertEquals("Member, @wren", searchHint(SearchResultDto("user", author = wren)))
    }
}
