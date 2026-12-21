package moe.fanfiction.app

import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.shelf.ShelfTab
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

private const val ID = "0b8f4c9e-6a51-4f1e-9d0a-2f6f1f0f7a11"
private const val PAGE = "5d2a9b7c-1e43-4c8b-8f2d-7a6e5b4c3d21"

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

        assertEquals(Destination.Home, destinationOf("/"))
        assertEquals(Destination.Home, destinationOf(""))
        assertEquals(Destination.Browse, destinationOf("/browse"))
        assertEquals(Destination.Browse, destinationOf("/stories"))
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
    fun `other marks on a page, and comments the app has no page for, open the page itself`() {
        assertEquals(Destination.Story(ID), destinationOf("/stories/$ID#chapters"))
        assertEquals(Destination.Story(ID), destinationOf("/stories/$ID#comment-1"))
        assertEquals(Destination.Universe(ID, "lore"), destinationOf("/universes/$ID/lore#comments"))
        assertEquals(Destination.Series(ID), destinationOf("/series/$ID#comments"))
        assertEquals(Destination.Suggestions, destinationOf("/suggestions#comments"))
        assertEquals(Destination.Conversation(ID), destinationOf("/messages/$ID#comments"))
    }

    @Test
    fun `logging in, signing up and the account pages open in the app`() {
        assertEquals(Destination.LogIn, destinationOf("/login"))
        assertEquals(Destination.LogIn, destinationOf("/login/verify"))
        assertEquals(Destination.Register, destinationOf("/register"))
        assertEquals(Destination.ForgotPassword, destinationOf("/forgot-password"))
        assertEquals(Destination.Account(), destinationOf("/account"))
        assertEquals(Destination.Account("sign-in"), destinationOf("/account/sign-in"))
        assertEquals(Destination.Account("data"), destinationOf(Destination.Account("data").path))
        assertEquals(Destination.OnSite("/account/other"), destinationOf("/account/other"))
    }

    @Test
    fun `letters open in the app, from the list, a member or a note about one letter`() {
        assertEquals(Destination.Letters, destinationOf("/messages"))
        assertEquals(Destination.NewLetter, destinationOf("/messages/new"))
        assertEquals(Destination.LetterTo(ID), destinationOf("/messages/to/$ID"))
        assertEquals(Destination.Conversation(ID), destinationOf("/messages/$ID"))
        assertEquals(Destination.Conversation(ID), destinationOf("/messages/$ID#message-$ID"))
        assertEquals(Destination.Conversation(ID), destinationOf(Destination.Conversation(ID).path))
    }

    @Test
    fun `the links in the site's emails open in the app with their code`() {
        assertEquals(Destination.ResetPassword("abc.DEF-123"), destinationOf("/reset-password#token=abc.DEF-123"))
        assertEquals(Destination.VerifyEmail("xyz"), destinationOf("/verify-email#token=xyz"))
        assertEquals(Destination.VerifyEmail("xyz"), destinationOf(Destination.VerifyEmail("xyz").path))
        assertEquals(Destination.ResetPassword(""), destinationOf("/reset-password"))
        assertEquals(Destination.VerifyEmail(""), destinationOf("/verify-email#comments"))
    }

    @Test
    fun `a link the phone hands over keeps its question and its code`() {
        assertEquals("/reset-password#token=abc", pathOf("/reset-password", null, "token=abc"))
        assertEquals("/search?q=wren", pathOf("/search", "q=wren", null))
        assertEquals("", pathOf(null, null, null))
    }

    @Test
    fun `a link the phone hands over opens only when the app has a page for it`() {
        assertTrue(opensInApp("/reset-password#token=abc"))
        assertTrue(opensInApp("/stories/$ID"))
        assertFalse(opensInApp("/reset%2Dpassword"))
        assertTrue(opensInApp("/admin/reports"))
        assertFalse(opensInApp("/users/wren/drafts"))
        assertFalse(opensInApp("//elsewhere.example/reset-password"))
        assertFalse(opensInApp("reset-password"))
    }

    @Test
    fun `suggestions and the help pages open in the app`() {
        assertEquals(Destination.Suggestions, destinationOf("/suggestions"))
        assertEquals(Destination.Suggestion(ID), destinationOf("/suggestions/$ID"))
        assertEquals(Destination.Comments(CommentKind.Suggestion, ID), destinationOf("/suggestions/$ID#comments"))
        assertEquals(Destination.Comments(CommentKind.Suggestion, ID, ID), destinationOf("/suggestions/$ID#comment-$ID"))
        assertEquals(Destination.Suggestion(ID), destinationOf(Destination.Suggestion(ID).path))

        for (slug in listOf("about", "help", "terms", "privacy", "content-policy")) {
            assertEquals(Destination.Help(slug), destinationOf("/$slug"))
            assertEquals(Destination.Help(slug), destinationOf(Destination.Help(slug).path))
        }
    }

    @Test
    fun `the site's page about the app opens the app's own help`() {
        assertEquals(Destination.Help("help"), destinationOf("/app"))
    }

    @Test
    fun `a path this version of the app does not know opens the site`() {
        for (path in listOf("/users/wren/drafts", "/stories/$ID/chapters/99999999999")) {
            assertEquals(Destination.OnSite(path), destinationOf(path))
        }
    }

    @Test
    fun `chapters, characters, universes and lore are written in the app`() {
        assertEquals(Destination.AddChapter(ID), destinationOf("/stories/$ID/chapters/new"))
        assertEquals(Destination.EditChapter(ID, 3), destinationOf("/stories/$ID/chapters/3/edit"))
        assertEquals(Destination.EditCharacter(ID), destinationOf("/characters/$ID/edit"))
        assertEquals(Destination.StartUniverse, destinationOf("/universes/new"))
        assertEquals(Destination.UniverseSettings(ID), destinationOf("/universes/$ID/settings"))
        assertEquals(Destination.AddLore(ID), destinationOf("/universes/$ID/lore/new"))
        assertEquals(Destination.EditLore(ID, PAGE), destinationOf("/universes/$ID/lore/$PAGE/edit"))
        assertEquals(Destination.EditLore(ID, PAGE), destinationOf(Destination.EditLore(ID, PAGE).path))
    }

    @Test
    fun `the back office and each of its sections open in the app`() {
        assertEquals(Destination.Staff(), destinationOf("/admin"))
        assertEquals(Destination.Staff("users"), destinationOf("/admin/users"))
        assertEquals(Destination.Staff("users", ID), destinationOf("/admin/users/$ID"))
        assertEquals(Destination.Staff("banned-gifs"), destinationOf("/admin/banned-gifs"))
        assertEquals(Destination.Staff("wrangling"), destinationOf("/admin/wrangling"))
        assertEquals(Destination.MoveStories(ID), destinationOf("/admin/wrangling/fandoms/$ID/move"))
        assertEquals(Destination.MoveStories(ID), destinationOf(Destination.MoveStories(ID).path))
        assertEquals("/admin/users/$ID", Destination.Staff("users", ID).path)
        assertEquals("/admin", Destination.Staff().path)
    }

    @Test
    fun `posting and editing a story open in the app`() {
        assertEquals(Destination.PostStory(), destinationOf("/stories/new"))
        assertEquals(Destination.PostStory(ID), destinationOf("/stories/new?category=$ID"))
        assertEquals(Destination.PostStory(ID), destinationOf(Destination.PostStory(ID).path))
        assertEquals(Destination.EditStory(ID), destinationOf("/stories/$ID/edit"))
    }
}
