package moe.fanfiction.app

import android.widget.Toast
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.UriHandler
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavGraphBuilder
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.LoginScreen
import moe.fanfiction.app.account.TwoFactorScreen
import moe.fanfiction.app.browse.BrowseScreen
import moe.fanfiction.app.browse.CastScreen
import moe.fanfiction.app.browse.FandomScreen
import moe.fanfiction.app.browse.KindScreen
import moe.fanfiction.app.browse.NoFandomScreen
import moe.fanfiction.app.comment.CommentsScreen
import moe.fanfiction.app.home.HomeScreen
import moe.fanfiction.app.home.LanguagesScreen
import moe.fanfiction.app.inbox.InboxScreen
import moe.fanfiction.app.menu.MenuScreen
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.offline.lostWords
import moe.fanfiction.app.people.ProfileScreen
import moe.fanfiction.app.push.AskForNotifications
import moe.fanfiction.app.search.SearchScreen
import moe.fanfiction.app.shelf.ShelfScreen
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.story.LocalShortCards
import moe.fanfiction.app.story.ReaderScreen
import moe.fanfiction.app.story.StoryScreen
import moe.fanfiction.app.story.WholeStoryScreen
import moe.fanfiction.app.ui.NoticeDialog
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.openOnSite
import moe.fanfiction.app.update.UpdateNeed
import moe.fanfiction.app.world.AnnouncementScreen
import moe.fanfiction.app.world.AnnouncementsScreen
import moe.fanfiction.app.world.CharacterScreen
import moe.fanfiction.app.world.LoreScreen
import moe.fanfiction.app.world.SeriesScreen
import moe.fanfiction.app.world.UniverseScreen
import moe.fanfiction.app.world.UniversesScreen
import moe.fanfiction.app.update.UpdateRequired

@Composable
fun AppNavigation(model: MainViewModel, navigation: NavHostController = rememberNavController()) {
    val go = rememberOpen(model, navigation)
    val open: (Destination) -> Unit = remember(go) { { destination -> navigation.unlessMoving { go(destination) } } }
    val update by model.update.collectAsStateWithLifecycle()
    val reader by model.reader.collectAsStateWithLifecycle()
    val tapped by model.tapped.collectAsStateWithLifecycle()
    val shortCards by model.shortCards.collectAsStateWithLifecycle()
    val lost by model.downloads.lost.collectAsStateWithLifecycle()
    val downloaded by model.downloaded.collectAsStateWithLifecycle()
    val exported by model.downloads.exported.collectAsStateWithLifecycle()

    if (update == UpdateNeed.Required) {
        Box(Modifier.fillMaxSize().background(Site.colours.page).statusBarsPadding()) {
            UpdateRequired(model.downloadUrl)
        }
        return
    }

    if (reader is Account.Member) {
        AskForNotifications(model::registerPhone)
    }

    lost.firstOrNull()?.let { gone ->
        NoticeDialog(lostWords(gone)) { model.downloads.lostSeen(gone.storyId) }
    }

    exported.firstOrNull()?.let { done ->
        (val title, val problem) = done

        if (problem == null) {
            NoticeDialog("“$title” was exported. The file is where you chose to save it.") { model.downloads.exportSeen(done) }
        } else {
            ProblemDialog("“$title” could not be exported.", problem) { model.downloads.exportSeen(done) }
        }
    }

    LaunchedEffect(tapped) {
        tapped?.let { path ->
            go(destinationOf(path))
            model.tapHandled()
        }
    }

    CompositionLocalProvider(LocalUriHandler provides rememberLinks(open), LocalShortCards provides shortCards, LocalDownloaded provides downloaded) {
        Column(Modifier.fillMaxSize().background(Site.colours.page)) {
            NavHost(navigation, startDestination = HomeRoute, modifier = Modifier.weight(1f)) {
                tabPages(model, navigation, open, newVersionUrl = model.downloadUrl.takeIf { update == UpdateNeed.Available })
                browsePages(navigation, open, go)
                worldPages(navigation, open, go)
                accountPages(model, navigation, open)
                storyPages(navigation, open)
            }
            BottomMenu(model, navigation)
        }
    }
}

@Composable
private fun rememberOpen(model: MainViewModel, navigation: NavHostController): (Destination) -> Unit {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    return remember(navigation) {
        fun go(destination: Destination) {
            when (destination) {
                is Destination.Story -> navigation.navigate(StoryRoute(destination.id))
                is Destination.Chapter -> navigation.navigate(ChapterRoute(destination.storyId, destination.number))
                is Destination.WholeStory -> navigation.navigate(WholeStoryRoute(destination.storyId))
                is Destination.ChapterLink -> scope.launch { go(model.chapterOf(destination)) }
                Destination.Inbox -> navigation.navigate(InboxRoute) { launchSingleTop = true }
                Destination.Browse -> navigation.navigate(BrowseRoute) { launchSingleTop = true }
                is Destination.Kind -> navigation.navigate(KindRoute(destination.slug))
                Destination.NoFandom -> navigation.navigate(NoFandomRoute)
                is Destination.Fandom -> navigation.navigate(FandomRoute(destination.id))
                is Destination.Cast -> navigation.navigate(CastRoute(destination.fandomId))
                is Destination.Search -> navigation.navigate(destination.asked)
                is Destination.Shelf -> navigation.navigate(ShelfRoute(destination.tab))
                is Destination.Character -> navigation.navigate(CharacterRoute(destination.id))
                is Destination.Series -> navigation.navigate(SeriesRoute(destination.id))
                is Destination.Profile -> navigation.navigate(ProfileRoute(destination.username, destination.tab))
                Destination.Universes -> navigation.navigate(UniversesRoute)
                is Destination.Universe -> navigation.navigate(UniverseRoute(destination.id, destination.tab))
                is Destination.Lore -> navigation.navigate(LoreRoute(destination.pageId))
                Destination.Announcements -> navigation.navigate(AnnouncementsRoute)
                is Destination.Announcement -> navigation.navigate(AnnouncementRoute(destination.id))
                is Destination.Comments -> {
                    (val kind, val id, val comment, val storyId, val number, val title) = destination

                    navigation.navigate(CommentsRoute(kind, id, comment, storyId, number, title))
                }
                is Destination.OnSite -> {
                    model.visits.opened()
                    openOnSite(context, destination.path)
                }
            }
        }

        ::go
    }
}

private fun NavHostController.unlessMoving(go: () -> Unit) {
    if (currentBackStackEntry?.lifecycle?.currentState == Lifecycle.State.RESUMED) {
        go()
    }
}

private fun NavHostController.backTo(page: Destination): Boolean {
    val before = previousBackStackEntry ?: return false
    val there = before.destination
    val same = when (page) {
        is Destination.Story -> (there.hasRoute<StoryRoute>() && before.toRoute<StoryRoute>().id == page.id) ||
            (there.hasRoute<WholeStoryRoute>() && before.toRoute<WholeStoryRoute>().storyId == page.id)
        is Destination.Chapter -> there.hasRoute<ChapterRoute>() && before.toRoute<ChapterRoute>().copy(fromEnd = false) == ChapterRoute(page.storyId, page.number)
        is Destination.Universe -> there.hasRoute<UniverseRoute>() && before.toRoute<UniverseRoute>().id == page.id
        is Destination.Lore -> there.hasRoute<LoreRoute>() && before.toRoute<LoreRoute>().pageId == page.pageId
        is Destination.Character -> there.hasRoute<CharacterRoute>() && before.toRoute<CharacterRoute>().id == page.id
        is Destination.Announcement -> there.hasRoute<AnnouncementRoute>() && before.toRoute<AnnouncementRoute>().id == page.id
        else -> false
    }

    return same && popBackStack()
}

@Composable
private fun rememberLinks(open: (Destination) -> Unit): UriHandler {
    val system = LocalUriHandler.current
    val context = LocalContext.current

    return remember(open) {
        object : UriHandler {
            override fun openUri(uri: String) {
                if (uri.startsWith("${BuildConfig.BASE_URL}/")) {
                    open(destinationOf(uri.removePrefix(BuildConfig.BASE_URL)))
                    return
                }

                try {
                    system.openUri(uri)
                } catch (_: IllegalArgumentException) {
                    Toast.makeText(context, "Nothing on this phone can open that link.", Toast.LENGTH_LONG).show()
                }
            }
        }
    }
}

private fun NavHostController.logIn() {
    navigate(LoginRoute)
}

private inline fun <reified T : Any> NavHostController.backToStory(storyId: String) {
    if (!popBackStack(StoryRoute(storyId), inclusive = false)) {
        navigate(StoryRoute(storyId)) {
            popUpTo<T> { inclusive = true }
        }
    }
}

private fun NavGraphBuilder.tabPages(
    model: MainViewModel,
    navigation: NavHostController,
    open: (Destination) -> Unit,
    newVersionUrl: String?,
) {
    composable<HomeRoute> {
        Box(Modifier.statusBarsPadding()) {
            HomeScreen(open, navigation::logIn, { navigation.navigate(MenuRoute) }, newVersionUrl)
        }
    }
    composable<InboxRoute> {
        Box(Modifier.statusBarsPadding()) {
            InboxScreen(open, navigation::logIn)
        }
    }
    composable<ShelfRoute> { entry ->
        val address = entry.toRoute<ShelfRoute>().tab
        val tab = ShelfTab.entries.firstOrNull { it.address == address } ?: ShelfTab.Bookmarks
        val reader by model.reader.collectAsStateWithLifecycle()

        ShelfScreen(tab, reader is Account.Member, open, { navigation.navigate(MenuRoute) }, navigation::logIn)
    }
    composable<MenuRoute> {
        MenuScreen(
            onOpen = open,
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onLogOut = {
                model.logOut()
                navigation.popBackStack(HomeRoute, inclusive = false)
            },
            onLanguages = { navigation.navigate(LanguagesRoute) },
        )
    }
}

private fun NavGraphBuilder.browsePages(navigation: NavHostController, open: (Destination) -> Unit, go: (Destination) -> Unit) {
    composable<BrowseRoute> {
        BrowseScreen(open, { navigation.navigate(MenuRoute) }, navigation::logIn)
    }
    composable<KindRoute> {
        KindScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<NoFandomRoute> {
        NoFandomScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<FandomRoute> {
        FandomScreen(
            onOpen = open,
            onMoved = { destination ->
                navigation.popBackStack()
                go(destination)
            },
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
        )
    }
    composable<CastRoute> {
        CastScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<SearchRoute> {
        SearchScreen(open, navigation::navigateUp, navigation::logIn)
    }
}

private fun NavGraphBuilder.worldPages(navigation: NavHostController, open: (Destination) -> Unit, go: (Destination) -> Unit) {
    composable<CharacterRoute> {
        CharacterScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<SeriesRoute> {
        SeriesScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<ProfileRoute> {
        ProfileScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<UniversesRoute> {
        UniversesScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<UniverseRoute> {
        UniverseScreen(
            onOpen = open,
            onMoved = { destination ->
                navigation.popBackStack()
                go(destination)
            },
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
        )
    }
    composable<LoreRoute> {
        LoreScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<AnnouncementsRoute> {
        AnnouncementsScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<AnnouncementRoute> {
        AnnouncementScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<CommentsRoute> {
        CommentsScreen(
            onOpen = open,
            onPage = { page ->
                navigation.unlessMoving {
                    if (!navigation.backTo(page)) {
                        go(page)
                    }
                }
            },
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
        )
    }
}

private fun NavGraphBuilder.accountPages(model: MainViewModel, navigation: NavHostController, open: (Destination) -> Unit) {
    val finishLogin: () -> Unit = { navigation.popBackStack<LoginRoute>(inclusive = true) }

    composable<LanguagesRoute> {
        Box(Modifier.statusBarsPadding()) {
            LanguagesScreen(navigation::navigateUp, navigation::logIn)
        }
    }
    composable<LoginRoute> {
        LoginScreen(finishLogin, { navigation.navigate(TwoFactorRoute) }, navigation::navigateUp)
    }
    composable<TwoFactorRoute> {
        TwoFactorScreen(finishLogin, navigation::navigateUp)
    }
}

private fun NavGraphBuilder.storyPages(navigation: NavHostController, open: (Destination) -> Unit) {
    composable<StoryRoute> { entry ->
        val story = entry.toRoute<StoryRoute>()
        StoryScreen(open, { open(Destination.Chapter(story.id, it)) }, navigation::navigateUp, navigation::logIn)
    }
    composable<ChapterRoute>(
        enterTransition = { if (initialState.destination.hasRoute<ChapterRoute>()) EnterTransition.None else null },
        exitTransition = { if (targetState.destination.hasRoute<ChapterRoute>()) ExitTransition.None else null },
    ) { entry ->
        (val storyId) = entry.toRoute<ChapterRoute>()

        ReaderScreen(
            onChapter = { number, fromEnd ->
                navigation.navigate(ChapterRoute(storyId, number, fromEnd)) {
                    popUpTo<ChapterRoute> { inclusive = true }
                }
            },
            onStory = { navigation.backToStory<ChapterRoute>(storyId) },
            onOpen = open,
            onLogIn = navigation::logIn,
        )
    }
    composable<WholeStoryRoute> { entry ->
        (val storyId) = entry.toRoute<WholeStoryRoute>()

        WholeStoryScreen(
            onChapter = { number -> open(Destination.Chapter(storyId, number)) },
            onStory = { navigation.backToStory<WholeStoryRoute>(storyId) },
            onOpen = open,
            onLogIn = navigation::logIn,
        )
    }
}
