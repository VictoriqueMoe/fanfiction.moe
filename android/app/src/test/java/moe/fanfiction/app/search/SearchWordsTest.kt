package moe.fanfiction.app.search

import moe.fanfiction.app.R
import moe.fanfiction.app.SearchRoute
import moe.fanfiction.app.english
import moe.fanfiction.app.net.dto.FacetsDto
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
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
        narrowings(asked, facets) { "Language $it" }.first { it.name == name }.choices.map { it.second }

    @Test
    fun `a search asks for every rating and the closest match first, as the site does`() {
        val query = SearchRoute(q = "lamp", genre = "Fantasy").toQuery()

        assertEquals(mapOf("q" to "lamp", "genre_a" to "Fantasy", "rating" to "all", "sort" to "relevance", "facets" to "1", "hidden" to "1"), query)
        assertEquals("updated", SearchRoute(tag = "slow burn").toQuery()["sort"])
        assertEquals("teen", SearchRoute(rating = "teen").toQuery()["rating"])
    }

    @Test
    fun `filters show how many stories each would leave, most first`() {
        assertEquals(
            listOf(
                words(R.string.search_any),
                words(R.string.search_choice_count, Said("Meridian"), "1,200"),
                words(R.string.search_choice_count, Said("Harbour"), "2"),
            ),
            labels(SearchRoute(), "category"),
        )
        assertEquals(
            listOf(words(R.string.search_any), words(R.string.search_choice_count, words(R.string.browse_status_in_progress), "3")),
            labels(SearchRoute(), "status"),
        )
        assertEquals(listOf(words(R.string.search_any)), labels(SearchRoute(), "language"))
    }

    @Test
    fun `a filter that leaves nothing can still be seen and taken off`() {
        assertEquals(listOf(words(R.string.search_any), Said("Language ja")), labels(SearchRoute(language = "ja"), "language"))
        assertEquals(
            listOf(
                SearchChip(words(R.string.search_tagged, "slow burn"), SearchRoute(q = "lamp", category = "a")),
                SearchChip(Said("Harbour"), SearchRoute(q = "lamp", tag = "slow burn")),
            ),
            searchChips(SearchRoute(q = "lamp", tag = "slow burn", category = "a"), facets) { it },
        )
    }

    @Test
    fun `results say what they are`() {
        val wren = UserDto(username = "wren", displayName = "Wren")

        assertEquals(words(R.string.search_story_by, writerName(UserDto())), searchHint(SearchResultDto("fanfic")))
        assertEquals(
            Joined(listOf(words(R.string.search_fandom), Said("Anime & Manga")), ", "),
            searchHint(SearchResultDto("fandom", parentTitle = "Anime & Manga")),
        )
        assertEquals(
            Joined(listOf(words(R.string.search_fandom), shownAndHidden(pluralWords(R.plurals.stories, 1), 2)), ", "),
            searchHint(SearchResultDto("fandom", storyCount = 1, hiddenCount = 2)),
        )
        assertEquals(
            Joined(listOf(words(R.string.search_universe_by, writerName(wren))), ", "),
            searchHint(SearchResultDto("universe", author = wren)),
        )
        assertEquals(words(R.string.search_character), searchHint(SearchResultDto("character")))
        assertEquals("Story by Anonymous", english(searchHint(SearchResultDto("fanfic"))))
        assertEquals("Fandom, Anime & Manga", english(searchHint(SearchResultDto("fandom", parentTitle = "Anime & Manga"))))
        assertEquals("Fandom, 1 story and 2 hidden due to filters", english(searchHint(SearchResultDto("fandom", storyCount = 1, hiddenCount = 2))))
        assertEquals("Universe by Wren", english(searchHint(SearchResultDto("universe", author = wren))))
        assertEquals("Character", english(searchHint(SearchResultDto("character"))))
        assertEquals(words(R.string.search_member, "wren"), searchHint(SearchResultDto("user", author = wren)))
    }
}
