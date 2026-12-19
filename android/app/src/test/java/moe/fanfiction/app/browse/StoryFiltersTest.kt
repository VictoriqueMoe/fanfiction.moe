package moe.fanfiction.app.browse

import java.time.LocalDate
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.UserDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class StoryFiltersTest {
    private val today = LocalDate.of(2026, 12, 16)
    private val names = mapOf("w" to "Wren", "i" to "Ilse")

    private fun member(private: PrivateDto = PrivateDto(dob = "1990-01-01")) = Account.Member(UserDto(id = "1", private = private))

    private fun chips(filters: StoryFilters) = filterChips(filters, GENERAL_TO_TEEN, names::getValue) { "Language $it" }

    @Test
    fun `who sees every rating follows the site`() {
        assertEquals(GENERAL_TO_TEEN, defaultRating(Account.Guest, today))
        assertEquals(GENERAL_TO_TEEN, defaultRating(member(PrivateDto(dob = "2008-12-17")), today))
        assertEquals(ALL_RATINGS, defaultRating(member(PrivateDto(dob = "2008-12-16")), today))
        assertEquals(ALL_RATINGS, defaultRating(member(PrivateDto(dob = "")), today))
    }

    @Test
    fun `the rating is always sent, and nothing that was not chosen is`() {
        assertEquals(mapOf("rating" to GENERAL_TO_TEEN), StoryFilters().toQuery())
    }

    @Test
    fun `every filter goes out under the name the site reads`() {
        val query = StoryFilters(
            rating = "teen",
            time = "week",
            length = "over-10k",
            status = "in-progress",
            language = "en",
            genres = listOf("Fantasy", "Mystery"),
            characters = listOf("w", "i"),
            together = true,
            relationship = "romantic",
            mainOnly = true,
            withoutGenre = "Horror",
            withoutCharacters = listOf("t"),
            withoutOnlyTogether = true,
        ).toQuery()

        assertEquals(
            mapOf(
                "rating" to "teen", "time" to "week", "length" to "over-10k", "status" to "in-progress", "language" to "en",
                "genre_a" to "Fantasy", "genre_b" to "Mystery", "char_a" to "w", "char_b" to "i",
                "pairing" to "1", "pairing_kind" to "romantic", "main_pairing" to "1",
                "without_genre" to "Horror", "without_a" to "t", "without_pairing" to "1",
            ),
            query,
        )
    }

    @Test
    fun `the kind of relationship means nothing until one is asked for`() {
        val query = StoryFilters(characters = listOf("w", "i"), relationship = "romantic", mainOnly = true).toQuery()

        assertTrue("pairing_kind" !in query && "main_pairing" !in query)
    }

    @Test
    fun `each chip takes off only itself`() {
        val filters = StoryFilters(rating = "mature", genres = listOf("Fantasy", "Mystery"), characters = listOf("w", "i"), together = true, relationship = "romantic")
        val chips = chips(filters).associate { it.label to it.without }

        assertEquals(listOf("Mature only", "Fantasy", "Mystery", "Wren", "Ilse", "In a relationship", "Romantic (×)"), chips.keys.toList())
        assertEquals(filters.copy(genres = listOf("Mystery")), chips["Fantasy"])
        assertEquals(filters.copy(characters = listOf("i")), chips["Wren"])
        assertEquals(filters.copy(together = false, relationship = ""), chips["In a relationship"])
        assertEquals(filters.copy(rating = GENERAL_TO_TEEN), chips["Mature only"])
    }

    @Test
    fun `the usual rating is not a filter`() {
        assertEquals(emptyList<FilterChip>(), chips(StoryFilters()))
    }

    @Test
    fun `people are told why stories are hidden`() {
        val languages = mapOf("en" to "English", "ja" to "Japanese", "ar" to "Arabic")

        assertTrue(hiddenReasons(Audience(), GENERAL_TO_TEEN, languages::getValue).single().contains("not logged in"))
        assertEquals(
            listOf("Stories in other languages are hidden because you only show stories in English, Japanese and Arabic."),
            hiddenReasons(Audience("1", ALL_RATINGS, listOf("en", "ja", "ar")), ALL_RATINGS, languages::getValue),
        )
        assertEquals(
            listOf("Your filters are set to Teen only.", "Mature and Explicit stories are hidden because Hide Mature and Explicit stories is on in your settings."),
            hiddenReasons(Audience("1", ALL_RATINGS, hideMature = true), "teen", languages::getValue),
        )
    }

    @Test
    fun `a member's languages come from the account and a guest's from the phone`() {
        val member = member(PrivateDto(dob = "1990-01-01", storyLanguages = listOf("ja"), hideMature = true))

        assertEquals(Audience("1", ALL_RATINGS, listOf("ja"), hideMature = true), audienceOf(member, listOf("en"), today))
        assertEquals(Audience(null, GENERAL_TO_TEEN, listOf("en")), audienceOf(Account.Guest, listOf("en"), today))
    }
}
