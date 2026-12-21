package moe.fanfiction.app

import android.widget.Toast
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.material3.Text
import androidx.compose.ui.unit.dp
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.UriHandler
import androidx.compose.ui.res.stringResource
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
import moe.fanfiction.app.account.AccountScreen
import moe.fanfiction.app.account.AccountTab
import moe.fanfiction.app.account.ForgotPasswordScreen
import moe.fanfiction.app.account.LoginScreen
import moe.fanfiction.app.account.RegisterScreen
import moe.fanfiction.app.account.ResetPasswordScreen
import moe.fanfiction.app.account.TwoFactorScreen
import moe.fanfiction.app.account.VerifyEmailScreen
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
import moe.fanfiction.app.letters.ConversationScreen
import moe.fanfiction.app.letters.LettersScreen
import moe.fanfiction.app.help.HelpScreen
import moe.fanfiction.app.letters.NewLetterScreen
import moe.fanfiction.app.offline.LocalDownloaded
import moe.fanfiction.app.offline.lostWords
import moe.fanfiction.app.people.ProfileScreen
import moe.fanfiction.app.people.ProfileTab
import moe.fanfiction.app.push.AskForNotifications
import moe.fanfiction.app.search.SearchScreen
import moe.fanfiction.app.shelf.ShelfScreen
import moe.fanfiction.app.staff.AuditLogScreen
import moe.fanfiction.app.staff.BackOfficeScreen
import moe.fanfiction.app.staff.BannedGifsScreen
import moe.fanfiction.app.staff.GenresScreen
import moe.fanfiction.app.staff.InvitesScreen
import moe.fanfiction.app.staff.MemberScreen
import moe.fanfiction.app.staff.MembersScreen
import moe.fanfiction.app.staff.MoveStoriesScreen
import moe.fanfiction.app.staff.WranglingScreen
import moe.fanfiction.app.staff.ReportsScreen
import moe.fanfiction.app.staff.RolesScreen
import moe.fanfiction.app.staff.SiteSettingsScreen
import moe.fanfiction.app.staff.StaffAnnouncementsScreen
import moe.fanfiction.app.staff.StaffSection
import moe.fanfiction.app.staff.VIEW_ADMIN_PANEL
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.story.LocalShortCards
import moe.fanfiction.app.story.ReaderScreen
import moe.fanfiction.app.story.StoryScreen
import moe.fanfiction.app.story.WholeStoryScreen
import moe.fanfiction.app.ui.NoticeDialog
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.openOnSite
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.update.UpdateNeed
import moe.fanfiction.app.suggestion.SuggestionScreen
import moe.fanfiction.app.suggestion.SuggestionsScreen
import moe.fanfiction.app.world.AnnouncementScreen
import moe.fanfiction.app.write.ChapterEditorScreen
import moe.fanfiction.app.write.ImportScreen
import moe.fanfiction.app.write.StoryFormScreen
import moe.fanfiction.app.world.AnnouncementsScreen
import moe.fanfiction.app.world.CharacterEditScreen
import moe.fanfiction.app.world.CharacterScreen
import moe.fanfiction.app.world.LoreEditScreen
import moe.fanfiction.app.world.LoreScreen
import moe.fanfiction.app.world.UniverseFormScreen
import moe.fanfiction.app.world.UniverseTab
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
    val saved by model.saver.saved.collectAsStateWithLifecycle()
    val unopened by model.unopened.collectAsStateWithLifecycle()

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
        NoticeDialog(textOf(lostWords(gone))) { model.downloads.lostSeen(gone.storyId) }
    }

    unopened?.let { words ->
        NoticeDialog(textOf(words), model::unopenedSeen)
    }

    saved.firstOrNull()?.let { file ->
        (val done, val failed, val problem) = file

        if (problem == null) {
            NoticeDialog(textOf(done)) { model.saver.seen(file) }
        } else {
            ProblemDialog(textOf(failed), problem) { model.saver.seen(file) }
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
                staffPages(model, navigation, open)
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
                is Destination.ChapterLink -> scope.launch { model.chapterOf(destination)?.let(::go) }
                Destination.Home -> navigation.popBackStack(HomeRoute, inclusive = false)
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
                is Destination.EditCharacter -> navigation.navigate(CharacterEditRoute(destination.id)) { launchSingleTop = true }
                Destination.StartUniverse -> navigation.navigate(UniverseFormRoute()) { launchSingleTop = true }
                is Destination.UniverseSettings -> navigation.navigate(UniverseFormRoute(destination.id)) { launchSingleTop = true }
                is Destination.AddLore -> navigation.navigate(LoreEditRoute(destination.universeId)) { launchSingleTop = true }
                is Destination.EditLore -> navigation.navigate(LoreEditRoute(destination.universeId, destination.pageId)) { launchSingleTop = true }
                Destination.Announcements -> navigation.navigate(AnnouncementsRoute)
                is Destination.Announcement -> navigation.navigate(AnnouncementRoute(destination.id))
                is Destination.PostStory -> navigation.navigate(StoryFormRoute(categoryId = destination.categoryId)) { launchSingleTop = true }
                is Destination.EditStory -> navigation.navigate(StoryFormRoute(storyId = destination.id)) { launchSingleTop = true }
                is Destination.AddChapter -> navigation.navigate(ChapterEditorRoute(destination.storyId)) { launchSingleTop = true }
                is Destination.EditChapter -> navigation.navigate(ChapterEditorRoute(destination.storyId, destination.number)) { launchSingleTop = true }
                Destination.Suggestions -> navigation.navigate(SuggestionsRoute) { launchSingleTop = true }
                is Destination.Suggestion -> navigation.navigate(SuggestionRoute(destination.id))
                is Destination.Help -> navigation.navigate(HelpRoute(destination.slug))
                is Destination.Comments -> {
                    (val kind, val id, val comment, val storyId, val number, val title) = destination

                    navigation.navigate(CommentsRoute(kind, id, comment, storyId, number, title))
                }
                Destination.LogIn -> navigation.logIn()
                Destination.Register -> navigation.navigate(RegisterRoute) { launchSingleTop = true }
                Destination.ForgotPassword -> navigation.navigate(ForgotPasswordRoute) { launchSingleTop = true }
                is Destination.ResetPassword -> navigation.navigate(ResetPasswordRoute(destination.token))
                is Destination.VerifyEmail -> navigation.navigate(VerifyEmailRoute(destination.token))
                is Destination.Account -> navigation.navigate(AccountRoute(destination.tab))
                is Destination.Staff -> navigation.navigate(StaffRoute(destination.section, destination.id))
                is Destination.MoveStories -> navigation.navigate(MoveStoriesRoute(destination.fandomId))
                Destination.Letters -> navigation.toLetters()
                Destination.NewLetter -> navigation.navigate(NewLetterRoute) { launchSingleTop = true }
                is Destination.LetterTo -> navigation.navigate(ConversationRoute(userId = destination.userId)) { popUpTo<NewLetterRoute> { inclusive = true } }
                is Destination.Conversation -> navigation.navigate(ConversationRoute(roomId = destination.roomId))
                Destination.Import -> navigation.navigate(ImportRoute) { launchSingleTop = true }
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
        is Destination.Suggestion -> there.hasRoute<SuggestionRoute>() && before.toRoute<SuggestionRoute>().id == page.id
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
                    Toast.makeText(context, R.string.app_link_cannot_open, Toast.LENGTH_LONG).show()
                }
            }
        }
    }
}

private fun NavHostController.logIn() {
    navigate(LoginRoute)
}

private fun NavHostController.toLetters() {
    if (!popBackStack<LettersRoute>(inclusive = false)) {
        navigate(LettersRoute) {
            popUpTo<ConversationRoute> { inclusive = true }
        }
    }
}

private fun NavHostController.shows(page: Destination): Boolean {
    val there = currentBackStackEntry ?: return false
    val route = there.destination

    return when (page) {
        is Destination.Universe -> route.hasRoute<UniverseRoute>() && there.toRoute<UniverseRoute>().id == page.id
        is Destination.Cast -> route.hasRoute<CastRoute>() && there.toRoute<CastRoute>().fandomId == page.fandomId
        is Destination.Profile -> route.hasRoute<ProfileRoute>() && there.toRoute<ProfileRoute>().username == page.username
        else -> false
    }
}

private inline fun <reified T : Any> NavHostController.backToUniverse(universeId: String, tab: String) {
    popBackStack<T>(inclusive = true)
    while (currentDestination?.hasRoute<LoreRoute>() == true) {
        popBackStack()
    }

    if (!shows(Destination.Universe(universeId))) {
        navigate(UniverseRoute(universeId, tab))
    }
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
        CharacterScreen(
            onOpen = open,
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onMoved = { destination ->
                navigation.popBackStack()
                go(destination)
            },
        )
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
        LoreScreen(
            onOpen = open,
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onDeleted = { universeId -> navigation.backToUniverse<LoreRoute>(universeId, UniverseTab.Lore.address) },
        )
    }
    composable<CharacterEditRoute> {
        CharacterEditScreen(
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onCharacter = { id ->
                navigation.popBackStack<CharacterEditRoute>(inclusive = true)
                if (navigation.currentDestination?.hasRoute<CharacterRoute>() != true) {
                    navigation.navigate(CharacterRoute(id))
                }
            },
            onGone = { destination ->
                navigation.popBackStack<CharacterEditRoute>(inclusive = true)
                if (navigation.currentDestination?.hasRoute<CharacterRoute>() == true) {
                    navigation.popBackStack()
                }

                if (destination == null) {
                    navigation.popBackStack(HomeRoute, inclusive = false)
                } else if (!navigation.shows(destination)) {
                    go(destination)
                }
            },
        )
    }
    composable<UniverseFormRoute> {
        UniverseFormScreen(
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onUniverse = { id -> navigation.backToUniverse<UniverseFormRoute>(id, "") },
            onDeleted = { username ->
                navigation.popBackStack<UniverseFormRoute>(inclusive = true)
                if (navigation.currentDestination?.hasRoute<UniverseRoute>() == true) {
                    navigation.popBackStack()
                }

                val profile = Destination.Profile(username, ProfileTab.Universes.address)

                if (!navigation.shows(profile)) {
                    go(profile)
                }
            },
        )
    }
    composable<LoreEditRoute> {
        LoreEditScreen(
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onUniverse = { universeId -> navigation.backToUniverse<LoreEditRoute>(universeId, UniverseTab.Lore.address) },
            onPage = { pageId ->
                navigation.popBackStack<LoreEditRoute>(inclusive = true)
                if (navigation.currentDestination?.hasRoute<LoreRoute>() != true) {
                    navigation.navigate(LoreRoute(pageId))
                }
            },
        )
    }
    composable<AnnouncementsRoute> {
        AnnouncementsScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<AnnouncementRoute> {
        AnnouncementScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<StoryFormRoute> {
        StoryFormScreen(
            onOpen = open,
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onStory = { storyId ->
                navigation.navigate(StoryRoute(storyId)) {
                    popUpTo<StoryFormRoute> { inclusive = true }
                }
            },
        )
    }
    composable<ChapterEditorRoute> {
        ChapterEditorScreen(
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onStory = { storyId ->
                navigation.popBackStack<ChapterEditorRoute>(inclusive = true)
                if (navigation.currentDestination?.hasRoute<ChapterRoute>() == true) {
                    navigation.popBackStack()
                }

                val there = navigation.currentBackStackEntry

                if (there?.destination?.hasRoute<StoryRoute>() != true || there.toRoute<StoryRoute>().id != storyId) {
                    navigation.navigate(StoryRoute(storyId))
                }
            },
            onChapter = { storyId, number ->
                navigation.popBackStack<ChapterEditorRoute>(inclusive = true)
                if (navigation.currentDestination?.hasRoute<ChapterRoute>() == true) {
                    navigation.popBackStack()
                }

                navigation.navigate(ChapterRoute(storyId, number))
            },
        )
    }
    composable<ImportRoute> {
        ImportScreen(open, navigation::navigateUp)
    }
    composable<SuggestionsRoute> {
        SuggestionsScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<SuggestionRoute> {
        SuggestionScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<HelpRoute> {
        HelpScreen(open, navigation::navigateUp, navigation::logIn)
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
    val toLogIn: () -> Unit = {
        if (!navigation.popBackStack<LoginRoute>(inclusive = false)) {
            navigation.navigate(LoginRoute) { popUpTo<HomeRoute>() }
        }
    }
    val toHome: () -> Unit = { navigation.popBackStack<HomeRoute>(inclusive = false) }

    composable<LoginRoute> {
        LoginScreen(finishLogin, { navigation.navigate(TwoFactorRoute) }, open, navigation::navigateUp)
    }
    composable<TwoFactorRoute> {
        TwoFactorScreen(finishLogin, navigation::navigateUp)
    }
    composable<RegisterRoute> {
        RegisterScreen(
            onDone = {
                if (!navigation.popBackStack<LoginRoute>(inclusive = true)) {
                    navigation.popBackStack()
                }
            },
            onLogIn = toLogIn,
            onOpen = open,
            onBack = navigation::navigateUp,
        )
    }
    composable<ForgotPasswordRoute> {
        ForgotPasswordScreen(toLogIn, navigation::navigateUp)
    }
    composable<ResetPasswordRoute> {
        ResetPasswordScreen(toLogIn, { navigation.navigate(ForgotPasswordRoute) }, navigation::navigateUp)
    }
    composable<VerifyEmailRoute> {
        VerifyEmailScreen(toLogIn, toHome, navigation::navigateUp)
    }
    composable<LettersRoute> {
        LettersScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<NewLetterRoute> {
        NewLetterScreen(open, navigation::navigateUp)
    }
    composable<ConversationRoute> {
        ConversationScreen(open, navigation::navigateUp, navigation::logIn)
    }
    composable<AccountRoute> { entry ->
        val address = entry.toRoute<AccountRoute>().tab
        val tab = AccountTab.entries.firstOrNull { it.address == address } ?: AccountTab.Profile

        AccountScreen(tab, open, navigation::navigateUp, navigation::logIn, toHome)
    }
}

@Composable
private fun StaffOnly(model: MainViewModel, permission: String, navigation: NavHostController, content: @Composable (List<String>) -> Unit) {
    val reader by model.reader.collectAsStateWithLifecycle()
    val permissions = (reader as? Account.Member)?.user?.private?.permissions.orEmpty()
    val allowed = VIEW_ADMIN_PANEL in permissions && permission in permissions
    val unchecked by model.loginUnchecked.collectAsStateWithLifecycle()
    var asked by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(reader, allowed) {
        when {
            reader == Account.Unknown || allowed -> Unit
            reader == Account.Guest && !asked -> {
                asked = true
                navigation.logIn()
            }
            else -> navigation.popBackStack()
        }
    }

    when {
        allowed -> content(permissions)
        reader == Account.Unknown -> Column(Modifier.safeDrawingPadding().padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            if (unchecked) {
                Text(stringResource(R.string.app_login_unchecked))
                SiteButton(stringResource(R.string.try_again), model::checkLogin)
            } else {
                Text(stringResource(R.string.app_checking_login), color = Site.colours.muted)
            }
            SiteButton(stringResource(R.string.back), navigation::navigateUp, primary = false)
        }
    }
}

private fun NavGraphBuilder.staffPages(model: MainViewModel, navigation: NavHostController, open: (Destination) -> Unit) {
    composable<StaffRoute> { entry ->
        (val section, val id) = entry.toRoute<StaffRoute>()
        val chosen = StaffSection.entries.firstOrNull { it.address == section }
        val back: () -> Unit = navigation::navigateUp
        val logIn: () -> Unit = navigation::logIn

        StaffOnly(model, chosen?.permission ?: VIEW_ADMIN_PANEL, navigation) { permissions ->
            when (chosen) {
                null -> BackOfficeScreen(permissions, open, back)
                StaffSection.Members -> if (id.isEmpty()) {
                    MembersScreen(open, back, logIn)
                } else {
                    MemberScreen(open, back, logIn)
                }
                StaffSection.Reports -> ReportsScreen(open, back, logIn)
                StaffSection.AuditLog -> AuditLogScreen(open, back, logIn)
                StaffSection.Invites -> InvitesScreen(back, logIn)
                StaffSection.Roles -> RolesScreen(back, logIn)
                StaffSection.Announcements -> StaffAnnouncementsScreen(open, back, logIn)
                StaffSection.Genres -> GenresScreen(back, logIn)
                StaffSection.BannedGifs -> BannedGifsScreen(back, logIn)
                StaffSection.Settings -> SiteSettingsScreen(back, logIn)
                StaffSection.Wrangling -> WranglingScreen(open, back, logIn)
            }
        }
    }
    composable<MoveStoriesRoute> {
        StaffOnly(model, StaffSection.Wrangling.permission, navigation) {
            MoveStoriesScreen(navigation::navigateUp, navigation::logIn)
        }
    }
}

private fun NavGraphBuilder.storyPages(navigation: NavHostController, open: (Destination) -> Unit) {
    composable<StoryRoute> { entry ->
        val story = entry.toRoute<StoryRoute>()
        StoryScreen(
            onOpen = open,
            onRead = { open(Destination.Chapter(story.id, it)) },
            onBack = navigation::navigateUp,
            onLogIn = navigation::logIn,
            onRemoved = { writer ->
                if (writer == null) {
                    navigation.popBackStack(HomeRoute, inclusive = false)
                } else {
                    navigation.navigate(ProfileRoute(writer, ProfileTab.Stories.address)) {
                        popUpTo<StoryRoute> { inclusive = true }
                    }
                }
            },
        )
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
