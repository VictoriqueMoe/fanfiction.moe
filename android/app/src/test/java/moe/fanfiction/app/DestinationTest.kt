package moe.fanfiction.app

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
    fun `everything else opens the site`() {
        for (path in listOf("/users/wren", "/stories/new", "/stories/$ID/edit", "/stories/$ID#comment-1", "/stories/$ID/chapters/99999999999")) {
            assertEquals(Destination.OnSite(path), destinationOf(path))
        }
    }
}
