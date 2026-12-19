package moe.fanfiction.app

import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.shelf.ShelfTab
import org.junit.Assert.assertEquals
import org.junit.Test

private const val ID = "0b8f4c9e-6a51-4f1e-9d0a-2f6f1f0f7a11"

class DestinationTest {
    @Test
    fun `stories and chapters open in the app`() {
        assertEquals(Destination.Story(ID), destinationOf("/stories/$ID"))
        assertEquals(Destination.Story(ID), destinationOf("/stories/$ID/"))
        assertEquals(Destination.Chapter(ID, 5), destinationOf("/stories/$ID/chapters/5"))
        assertEquals(Destination.Chapter(ID, 5), destinationOf("/stories/$ID/chapters/5?view=pages"))
        assertEquals(Destination.ChapterLink(ID), destinationOf("/chapters/$ID"))
    }

    @Test
    fun `the whole story on one page opens in the app, and its comments are the story's own`() {
        assertEquals(Destination.WholeStory(ID), destinationOf("/stories/$ID/chapters/5?view=entire"))
        assertEquals(Destination.WholeStory(ID), destinationOf(Destination.WholeStory(ID).path))
        assertEquals(Destination.Comments(CommentKind.Story, ID), destinationOf("/stories/$ID/chapters/1?view=entire#comments"))
    }

    @Test
    fun `an id written in capitals opens the same page as the site's own spelling`() {
        assertEquals(Destination.Story(ID), destinationOf("/stories/${ID.uppercase()}"))
        assertEquals(Destination.Chapter(ID, 2), destinationOf("/stories/${ID.uppercase()}/chapters/2"))
        assertEquals(Destination.Profile("Wren"), destinationOf("/users/Wren"))
    }

    @Test
    fun `browsing and searching open in the app`() {
        val search = SearchRoute(q = "lamp & oil", tag = "slow burn", status = "in-progress")

        assertEquals(Destination.Browse, destinationOf("/browse"))
        assertEquals(Destination.Kind("anime"), destinationOf("/browse/anime?letter=A"))
        assertEquals(Destination.NoFandom, destinationOf("/browse/no-fandom"))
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
    fun `people, characters, series, universes, lore and announcements open in the app`() {
        val other = "1c0f2d7a-0b1e-4c56-9a11-7d2f3e4a5b6c"
        val pages = listOf(
            Destination.Character(ID),
            Destination.Series(ID),
            Destination.Profile("wren"),
            Destination.Profile("ink well", "bookmarks"),
            Destination.Universes,
            Destination.Universe(ID),
            Destination.Universe(ID, "lore"),
            Destination.Universe(ID, "stories"),
            Destination.Lore(other, ID),
            Destination.Lore(other),
            Destination.Announcements,
            Destination.Announcement(ID),
        )

        for (page in pages) {
            assertEquals(page, destinationOf(page.path))
        }
        assertEquals("/users/ink%20well/bookmarks", Destination.Profile("ink well", "bookmarks").path)
    }

    @Test
    fun `comments open in the app, at one comment when the address names it`() {
        val comment = "1c0f2d7a-0b1e-4c56-9a11-7d2f3e4a5b6c"
        val pages = listOf(
            Destination.Comments(CommentKind.Story, ID),
            Destination.Comments(CommentKind.Story, ID, comment),
            Destination.Comments(CommentKind.Chapter, ID, comment),
            Destination.Comments(CommentKind.Chapter, "", comment, storyId = ID, number = 3),
            Destination.Comments(CommentKind.Universe, ID, comment),
            Destination.Comments(CommentKind.Lore, ID),
            Destination.Comments(CommentKind.Character, ID, comment),
            Destination.Comments(CommentKind.Announcement, ID),
        )

        for (page in pages) {
            assertEquals(page, destinationOf(page.path))
        }
        assertEquals("/stories/$ID#comment-$comment", pages[1].path)
        assertEquals(Destination.Comments(CommentKind.Lore, comment), destinationOf("/universes/$ID/lore/$comment#comments"))
    }

    @Test
    fun `other marks on a page, and comments the app has no page for, open the site`() {
        val paths = listOf("/stories/$ID#chapters", "/universes/$ID/lore#comments", "/series/$ID#comments", "/suggestions/$ID#comment-$ID", "/messages/$ID#message-$ID")

        for (path in paths) {
            assertEquals(Destination.OnSite(path), destinationOf(path))
        }
    }

    @Test
    fun `everything else opens the site`() {
        val writing = listOf("/universes/new", "/universes/$ID/settings", "/universes/$ID/lore/new", "/characters/$ID/edit", "/users/wren/drafts")

        for (path in writing + listOf("/stories/new", "/stories/$ID/edit", "/stories/$ID#comment-1", "/stories/$ID/chapters/99999999999")) {
            assertEquals(Destination.OnSite(path), destinationOf(path))
        }
    }
}
