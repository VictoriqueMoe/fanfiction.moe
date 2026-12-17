package moe.fanfiction.app

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.UriHandler
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import kotlinx.coroutines.launch
import moe.fanfiction.app.account.LoginScreen
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.account.TwoFactorScreen
import moe.fanfiction.app.home.HomeScreen
import moe.fanfiction.app.home.LanguagesScreen
import moe.fanfiction.app.inbox.InboxScreen
import moe.fanfiction.app.push.AskForNotifications
import moe.fanfiction.app.push.INBOX_PATH
import moe.fanfiction.app.story.ReaderScreen
import moe.fanfiction.app.story.StoryScreen
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.hardShadow
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.openOnSite
import moe.fanfiction.app.update.UpdateNeed
import moe.fanfiction.app.update.UpdateRequired

private val tabShape = RoundedCornerShape(12.dp)

@Composable
fun AppNavigation(model: MainViewModel, navigation: NavHostController = rememberNavController()) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val system = LocalUriHandler.current
    val open = remember(navigation) {
        fun go(destination: Destination) {
            when (destination) {
                is Destination.Story -> navigation.navigate(StoryRoute(destination.id))
                is Destination.Chapter -> navigation.navigate(ChapterRoute(destination.storyId, destination.number))
                is Destination.ChapterLink -> scope.launch { go(model.chapterOf(destination)) }
                is Destination.OnSite -> if (destination.path == INBOX_PATH) {
                    navigation.navigate(InboxRoute) { launchSingleTop = true }
                } else {
                    openOnSite(context, destination.path)
                }
            }
        }

        ::go
    }
    val links = remember(open) {
        object : UriHandler {
            override fun openUri(uri: String) {
                if (uri.startsWith("${BuildConfig.BASE_URL}/")) {
                    open(destinationOf(uri.removePrefix(BuildConfig.BASE_URL)))
                } else {
                    system.openUri(uri)
                }
            }
        }
    }
    val logIn = { navigation.navigate(LoginRoute) }
    val finishLogin: () -> Unit = { navigation.popBackStack<LoginRoute>(inclusive = true) }
    val update by model.update.collectAsStateWithLifecycle()
    val reader by model.reader.collectAsStateWithLifecycle()
    val tapped by model.tapped.collectAsStateWithLifecycle()

    if (update == UpdateNeed.Required) {
        Box(Modifier.fillMaxSize().background(Site.colours.page).statusBarsPadding()) {
            UpdateRequired(model.downloadUrl)
        }
        return
    }

    if (reader is Reader.Member) {
        AskForNotifications(model::registerPhone)
    }

    LaunchedEffect(tapped) {
        tapped?.let { path ->
            open(destinationOf(path))
            model.tapHandled()
        }
    }

    CompositionLocalProvider(LocalUriHandler provides links) {
        Column(Modifier.fillMaxSize().background(Site.colours.page)) {
            NavHost(navigation, startDestination = HomeRoute, modifier = Modifier.weight(1f)) {
                composable<HomeRoute> {
                    Box(Modifier.statusBarsPadding()) {
                        HomeScreen(
                            onOpen = open,
                            onLogIn = logIn,
                            onLogOut = model::logOut,
                            onLanguages = { navigation.navigate(LanguagesRoute) },
                            newVersionUrl = model.downloadUrl.takeIf { update == UpdateNeed.Available },
                        )
                    }
                }
                composable<InboxRoute> {
                    Box(Modifier.statusBarsPadding()) {
                        InboxScreen(open, logIn)
                    }
                }
                composable<LanguagesRoute> {
                    Box(Modifier.statusBarsPadding()) {
                        LanguagesScreen(navigation::navigateUp, logIn)
                    }
                }
                composable<LoginRoute> {
                    LoginScreen(finishLogin, { navigation.navigate(TwoFactorRoute) }, navigation::navigateUp)
                }
                composable<TwoFactorRoute> {
                    TwoFactorScreen(finishLogin, navigation::navigateUp)
                }
                composable<StoryRoute> { entry ->
                    val story = entry.toRoute<StoryRoute>()
                    StoryScreen({ navigation.navigate(ChapterRoute(story.id, it)) }, navigation::navigateUp, logIn)
                }
                composable<ChapterRoute> { entry ->
                    val chapter = entry.toRoute<ChapterRoute>()
                    ReaderScreen(
                        onChapter = { number ->
                            navigation.navigate(ChapterRoute(chapter.storyId, number)) {
                                popUpTo<ChapterRoute> { inclusive = true }
                            }
                        },
                        onStory = {
                            if (!navigation.popBackStack(StoryRoute(chapter.storyId), inclusive = false)) {
                                navigation.navigate(StoryRoute(chapter.storyId)) {
                                    popUpTo<ChapterRoute> { inclusive = true }
                                }
                            }
                        },
                        onLogIn = logIn,
                    )
                }
            }
            Tabs(model, navigation, logIn)
        }
    }
}

@Composable
private fun Tabs(model: MainViewModel, navigation: NavHostController, onLogIn: () -> Unit) {
    val entry by navigation.currentBackStackEntryAsState()
    val reader by model.reader.collectAsStateWithLifecycle()
    val unread by model.unread.collectAsStateWithLifecycle()
    val onHome = entry?.destination?.hasRoute<HomeRoute>() == true
    val onInbox = entry?.destination?.hasRoute<InboxRoute>() == true

    LaunchedEffect(reader, onInbox) {
        if (reader is Reader.Guest && onInbox) {
            navigation.popBackStack(HomeRoute, inclusive = false)
        }
    }

    if (!onHome && !onInbox) {
        return
    }

    fun switchTo(route: Any) {
        navigation.navigate(route) {
            popUpTo(HomeRoute) { saveState = true }
            launchSingleTop = true
            restoreState = true
        }
    }

    Row(
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier.fillMaxWidth().background(Site.colours.paper).navigationBarsPadding().padding(horizontal = 12.dp, vertical = 8.dp),
    ) {
        MenuTab("Home", onHome, Modifier.weight(1f)) { switchTo(HomeRoute) }
        if (reader is Reader.Member) {
            MenuTab(if (unread > 0) "Inbox ($unread)" else "Inbox", onInbox, Modifier.weight(1f)) { switchTo(InboxRoute) }
        } else if (reader is Reader.Guest) {
            MenuTab("Log in", false, Modifier.weight(1f), onLogIn)
        }
    }
}

@Composable
private fun MenuTab(text: String, chosen: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val colours = Site.colours
    val raised = if (chosen) modifier.hardShadow(tabShape, colours.hardShadow, 2.dp).inkBorder(tabShape, colours.ink) else modifier

    Box(
        contentAlignment = Alignment.Center,
        modifier = raised
            .clip(tabShape)
            .background(if (chosen) colours.radish else colours.paper)
            .selectable(selected = chosen, role = Role.Tab, onClick = onClick)
            .defaultMinSize(minHeight = 48.dp)
            .padding(horizontal = 8.dp, vertical = 10.dp),
    ) {
        Text(text, textAlign = TextAlign.Center)
    }
}
