package moe.fanfiction.app.gif

import io.mockk.coEvery
import io.mockk.mockk
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.GifDto
import moe.fanfiction.app.net.dto.GifFavouriteDto
import moe.fanfiction.app.net.dto.GifImageDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class GifPickingTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val gifs = mockk<GifRepository>()
    private val wave = GifFavouriteDto("g1", "https://media1.giphy.com/media/g1/giphy.gif", "Wave")
    private val bow = GifFavouriteDto("g2", "https://media1.giphy.com/media/g2/giphy.gif", "Bow")

    private fun picking() = GifPicking(CoroutineScope(Dispatchers.Main), gifs)

    @Before
    fun setUp() {
        coEvery { gifs.find("") } returns Result.success(listOf(wave, bow))
        coEvery { gifs.favourites() } returns Result.success(listOf(bow))
    }

    @Test
    fun `the address that goes in a comment is the smaller full GIF, and the tile shows the preview`() {
        val gif = GifDto(
            id = "g1",
            title = "Wave",
            images = mapOf(
                "original" to GifImageDto("https://media1.giphy.com/media/g1/giphy.gif", "480", "270"),
                "downsized" to GifImageDto("https://media1.giphy.com/media/g1/small.gif", "320", "180"),
                "fixed_width" to GifImageDto("https://media1.giphy.com/media/g1/200w.gif", "200", "113"),
            ),
        )

        assertEquals(
            GifFavouriteDto("g1", "https://media1.giphy.com/media/g1/small.gif", "Wave", "https://media1.giphy.com/media/g1/200w.gif", 200, 113),
            asFavourite(gif),
        )
        assertEquals("https://media1.giphy.com/media/g1/giphy.gif", asFavourite(gif.copy(images = gif.images - "downsized" - "fixed_width"))?.previewUrl)
        assertNull(asFavourite(gif.copy(images = emptyMap())))
    }

    @Test
    fun `opening shows what people use most and your favourites`() {
        val picking = picking()

        picking.open()

        assertEquals(listOf(wave, bow), picking.state.value.found)
        assertEquals(listOf(bow), picking.state.value.favourites)
    }

    @Test
    fun `a favourite is added or taken away once the site has it`() {
        val picking = picking()
        coEvery { gifs.keep(wave, true) } returns Result.success(Unit)
        coEvery { gifs.keep(bow, false) } returns Result.failure(ApiError.Offline())
        picking.open()

        picking.toggle(wave)
        picking.toggle(bow)

        assertEquals(listOf(wave, bow), picking.state.value.favourites)
        assertTrue(picking.state.value.keepProblem is ApiError.Offline)
        assertEquals(emptySet<String>(), picking.state.value.keeping)
    }

    @Test
    fun `a favourite taken away leaves the list`() {
        val picking = picking()
        coEvery { gifs.keep(bow, false) } returns Result.success(Unit)
        picking.open()

        picking.toggle(bow)

        assertEquals(emptyList<Any>(), picking.state.value.favourites)
        assertNull(picking.state.value.keepProblem)
    }

    @Test
    fun `a search that fails says so and shows nothing old`() {
        val picking = picking()
        coEvery { gifs.find("cat") } returns Result.failure(ApiError.NotFound())
        picking.open()

        picking.find("cat")

        assertNull(picking.state.value.found)
        assertTrue(picking.state.value.problem is ApiError.NotFound)
    }
}
