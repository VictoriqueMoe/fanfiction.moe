package moe.fanfiction.app.world

import androidx.lifecycle.SavedStateHandle
import androidx.navigation.toRoute
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.coVerifyOrder
import io.mockk.every
import io.mockk.mockk
import io.mockk.mockkStatic
import io.mockk.unmockkStatic
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.CharacterEditRoute
import moe.fanfiction.app.Destination
import moe.fanfiction.app.LoreEditRoute
import moe.fanfiction.app.MainDispatcherRule
import moe.fanfiction.app.R
import moe.fanfiction.app.SiteRepository
import moe.fanfiction.app.UniverseFormRoute
import moe.fanfiction.app.english
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.dto.CastMemberDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.CharacterSaveDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.LorePageDto
import moe.fanfiction.app.net.dto.LoreSaveDto
import moe.fanfiction.app.net.dto.NewUniverseDto
import moe.fanfiction.app.net.dto.RelatedDto
import moe.fanfiction.app.net.dto.RelationshipDto
import moe.fanfiction.app.net.dto.SiteInfoDto
import moe.fanfiction.app.net.dto.UniverseSaveDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.ui.Fixed
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.words
import moe.fanfiction.app.write.CoverChoice
import moe.fanfiction.app.write.UnsavedStore
import moe.fanfiction.app.write.WriteRepository
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

private const val ROUTES = "androidx.navigation.SavedStateHandleKt"

class WorldEditingTest {
    @get:Rule
    val main = MainDispatcherRule()

    private val world = mockk<WorldRepository>()
    private val writing = mockk<WorldWriting>()
    private val write = mockk<WriteRepository>()
    private val site = mockk<SiteRepository>()
    private val account = mockk<AccountRepository>()
    private val unsaved = mockk<UnsavedStore>(relaxUnitFun = true)
    private val wren = UserDto(id = "1", username = "wren")
    private val universe = FandomDto(id = "u1", name = "Ashfall", kind = "universe", owner = wren, isOpen = true, canEdit = true)
    private val mira = CharacterProfileDto(
        id = "c1",
        categoryId = "u1",
        name = "Mira",
        isOriginal = true,
        owner = wren,
        isOpen = true,
        relationships = listOf(RelationshipDto("c2", "Tam", "sister of", "to"), RelationshipDto("c3", "Ode", "mentor of", "from")),
        canEdit = true,
        canDelete = true,
    )

    private fun character(): CharacterEditViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<CharacterEditRoute>() } returns CharacterEditRoute("c1")

        return CharacterEditViewModel(saved, world, writing, write, site, account, unsaved, mockk<PictureFiles>())
    }

    private fun universeForm(id: String = ""): UniverseFormViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<UniverseFormRoute>() } returns UniverseFormRoute(id)

        return UniverseFormViewModel(saved, writing, write, site, account, mockk<PictureFiles>())
    }

    private fun lore(pageId: String = ""): LoreEditViewModel {
        val saved = SavedStateHandle()
        every { saved.toRoute<LoreEditRoute>() } returns LoreEditRoute("u1", pageId)

        return LoreEditViewModel(saved, world, writing, write, account, unsaved)
    }

    @Before
    fun setUp() {
        mockkStatic(ROUTES)
        coEvery { account.known() } returns Result.success(Account.Member(wren))
        every { site.info } returns MutableStateFlow(SiteInfoDto())
        every { account.memberId } returns MutableStateFlow("1")
        every { writing.changed } returns MutableSharedFlow()
        coEvery { world.character("c1") } returns Result.success(mira)
        coEvery { write.fandom("u1") } returns Result.success(universe)
        coEvery { write.cast(listOf("u1")) } returns Result.success(listOf(CastMemberDto("c1", "Mira"), CastMemberDto("c2", "Tam")))
        coEvery { unsaved.read(any()) } returns null
        coEvery { unsaved.keep(any(), any()) } returns Result.success(Unit)
    }

    @After
    fun tearDown() {
        unmockkStatic(ROUTES)
    }

    @Test
    fun `only the relationships going out from a character are edited, and unfinished rows are not sent`() {
        assertEquals(listOf(RelationRow(0, "sister of", "c2", "Tam")), outgoing(mira))
        assertEquals(
            listOf(RelatedDto("c2", "sister of")),
            relatedOf(listOf(RelationRow(0, " sister of ", "c2"), RelationRow(1, "friend of", ""), RelationRow(2, " ", "c4"))),
        )
    }

    @Test
    fun `after a character is deleted the app goes to its universe, its fandom's cast, or its owner's profile`() {
        assertEquals(Destination.Universe("u1", "characters"), afterDeleting(mira, universe))
        assertEquals(Destination.Cast("f1"), afterDeleting(mira, FandomDto(id = "f1", kind = "media")))
        assertEquals(Destination.Profile("wren"), afterDeleting(mira, null))
        assertNull(afterDeleting(mira.copy(owner = null), null))
    }

    @Test
    fun `a character's profile is saved before its relationships, and the other characters offered leave it out`() {
        coEvery { writing.saveCharacter("c1", "u1", any()) } returns Result.success(Unit)
        coEvery { writing.saveRelationships("c1", any()) } returns Result.success(Unit)
        val model = character()

        assertEquals(listOf("c2"), model.state.value.others.map { it.id })
        model.open(false)
        model.save()

        coVerifyOrder {
            writing.saveCharacter("c1", "u1", CharacterSaveDto("Mira", "", "", isOpen = false))
            writing.saveRelationships("c1", listOf(RelatedDto("c2", "sister of")))
        }
        assertTrue(model.state.value.saved)
        coVerify { unsaved.clear("character-c1") }
    }

    @Test
    fun `when the relationships fail the profile page stays open with the reason`() {
        coEvery { writing.saveCharacter("c1", "u1", any()) } returns Result.success(Unit)
        coEvery { writing.saveRelationships("c1", any()) } returns Result.failure(ApiError.Offline())
        val model = character()

        model.save()

        assertFalse(model.state.value.saved)
        assertEquals(words(R.string.problem_offline), model.state.value.saveProblem)
    }

    @Test
    fun `a character you may not edit is refused, and a deleted one says where to go`() {
        coEvery { world.character("c1") } returns Result.success(mira.copy(canEdit = false))
        assertTrue(character().state.value.denied)

        coEvery { world.character("c1") } returns Result.success(mira)
        coEvery { writing.deleteCharacter("c1", "u1") } returns Result.success(Unit)
        val model = character()

        model.delete()

        assertTrue(model.state.value.deleted)
        assertEquals(Destination.Universe("u1", "characters"), model.state.value.after)
    }

    @Test
    fun `a new universe is created before its cover, and opens when both worked`() {
        coEvery { writing.startUniverse(NewUniverseDto("Ashfall", "", "")) } returns Result.success(universe)
        coEvery { writing.universeCover("u1", CoverChoice.Keep) } returns Result.success(Unit)
        val model = universeForm()
        requireNotNull(model.fields).name.edit { append(" Ashfall ") }

        model.save()

        coVerifyOrder {
            writing.startUniverse(NewUniverseDto("Ashfall", "", ""))
            writing.universeCover("u1", CoverChoice.Keep)
        }
        assertEquals("u1", model.state.value.created)
    }

    @Test
    fun `a new universe whose cover failed stays open as its settings with the reason`() {
        coEvery { writing.startUniverse(any()) } returns Result.success(universe)
        coEvery { writing.universeCover("u1", any()) } returns Result.failure(ApiError.Offline())
        val model = universeForm()
        requireNotNull(model.fields).name.edit { append("Ashfall") }

        model.save()

        assertNull(model.state.value.created)
        assertEquals("u1", model.state.value.universe?.id)
        assertEquals(R.string.world_universe_cover_failed, (model.state.value.saveProblem as Fixed).id)
        assertTrue(english(checkNotNull(model.state.value.saveProblem)).startsWith("The universe was created, but its cover was not ("))
        assertTrue(english(checkNotNull(model.state.value.saveProblem)).endsWith("). Choose it again below."))
        assertFalse(english(checkNotNull(model.state.value.saveProblem)).contains(".)"))
    }

    @Test
    fun `saving a universe changes the cover first and stops there when it fails`() {
        coEvery { writing.universeCover("u1", any()) } returns Result.failure(ApiError.Offline())
        val model = universeForm("u1")

        model.setCover(CoverChoice.Remove)
        model.save()

        coVerify(exactly = 0) { writing.saveUniverse(any(), any()) }
        assertEquals(Joined(listOf(words(R.string.problem_offline), words(R.string.world_nothing_else_changed))), model.state.value.saveProblem)

        coEvery { writing.universeCover("u1", any()) } returns Result.success(Unit)
        coEvery { writing.saveUniverse("u1", any()) } returns Result.success(Unit)
        model.open(false)
        model.save()

        coVerify { writing.saveUniverse("u1", UniverseSaveDto("Ashfall", "", "", "", isOpen = false)) }
        assertEquals(words(R.string.saved), model.state.value.note)
    }

    @Test
    fun `only the owner of a universe that still exists gets its settings`() {
        coEvery { write.fandom("u1") } returns Result.success(universe.copy(canEdit = false))
        assertTrue(universeForm("u1").state.value.denied)

        coEvery { write.fandom("u1") } returns Result.success(universe.copy(deleted = true))
        assertTrue(universeForm("u1").state.value.denied)

        coEvery { account.known() } returns Result.success(Account.Guest)
        assertTrue(universeForm().state.value.problem is ApiError.SignedOut)
    }

    @Test
    fun `a lore page is added to its universe or saved in place, and a page from another universe is not found`() {
        coEvery { writing.addLore("u1", LoreSaveDto("The Ash Wars", "")) } returns Result.success("p9")
        val fresh = lore()
        requireNotNull(fresh.fields).title.edit { append(" The Ash Wars ") }

        fresh.save()

        assertEquals("p9", fresh.state.value.saved)
        coVerify { unsaved.clear("lore-u1-new") }

        coEvery { world.lorePage("p1") } returns Result.success(LorePageDto(id = "p1", universeId = "u1", title = "Rivers", body = "<p>Wide.</p>"))
        coEvery { writing.saveLore("u1", "p1", LoreSaveDto("Rivers", "<p>Wide.</p>")) } returns Result.success(Unit)
        val existing = lore("p1")

        existing.save()

        assertEquals("p1", existing.state.value.saved)

        coEvery { world.lorePage("p2") } returns Result.success(LorePageDto(id = "p2", universeId = "other"))
        assertTrue(lore("p2").state.value.problem is ApiError.NotFound)
    }
}
