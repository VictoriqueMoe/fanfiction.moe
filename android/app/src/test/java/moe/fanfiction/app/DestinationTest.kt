package moe.fanfiction.app

import moe.fanfiction.app.shelf.ShelfTab
import org.junit.Assert.assertEquals
import org.junit.Test

private const val ID = "0b8f4c9e-6a51-4f1e-9d0a-2f6f1f0f7a11"

class DestinationTest {
    @Test
    fun `stories and chapters open in the app`() {
        assertEquals(Destination.Story(ID), destinationOf("/stories/$ID"))
        assertEquals(Destination.Story(ID), destinationOf("/stories/$ID/"))
        assertEquals(Destination.Chapter(ID, 5), destinationOf("/stories/$ID/chapters/5?view=entire"))
        assertEquals(Destination.ChapterLink(ID), destinationOf("/chapters/$ID"))
    }

    @Test
    fun `browsing and searching open in the app`() {
        val search = SearchRoute(q = "lamp & oil", tag = "slow burn", status = "in-progress")

        assertEquals(Destination.Browse, destinationOf("/browse"))
        assertEquals(Destination.Kind("anime"), destinationOf("/browse/anime?letter=A"))
        assertEquals(Destination.NoFandom, destinationOf("/browse/no-fandom"))
        assertEquals(Destination.OnSite("/browse/universes"), destinationOf("/browse/universes"))
        assertEquals(Destination.Fandom(ID), destinationOf("/categories/$ID"))
        assertEquals(Destination.Cast(ID), destinationOf("/categories/$ID/characters"))
        assertEquals(Destination.Search(), destinationOf("/search"))
        assertEquals(Destination.Search(search), destinationOf("/search?q=lamp+%26+oil&tag=slow%20burn&status=in_progress&page=2"))
        assertEquals(Destination.Search(search), destinationOf(Destination.Search(search).path))
        assertEquals(Destination.Search(), destinationOf("/search?q=%zz"))
    }

    @Test
    fun `every shelf tab opens from the site's own address`() {
        assertEquals(Destination.Shelf(), destinationOf("/shelf"))
        for (tab in ShelfTab.entries) {
            assertEquals(Destination.Shelf(tab.address), destinationOf(Destination.Shelf(tab.address).path))
        }
    }

    @Test
    fun `everything else opens the site`() {
        for (path in listOf("/users/wren", "/stories/new", "/stories/$ID/edit", "/stories/$ID#comment-1", "/stories/$ID/chapters/99999999999")) {
            assertEquals(Destination.OnSite(path), destinationOf(path))
        }
    }
}
