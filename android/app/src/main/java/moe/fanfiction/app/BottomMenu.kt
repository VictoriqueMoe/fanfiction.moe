package moe.fanfiction.app

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavHostController
import androidx.navigation.compose.currentBackStackEntryAsState
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.hardShadow
import moe.fanfiction.app.ui.inkBorder

private val tabShape = RoundedCornerShape(12.dp)
private val browsePages = listOf(BrowseRoute::class, KindRoute::class, NoFandomRoute::class, FandomRoute::class, CastRoute::class, SearchRoute::class)

private enum class Tab(val route: Any) {
    Home(HomeRoute),
    Browse(BrowseRoute),
    Inbox(InboxRoute),
}

private fun tabOf(page: NavDestination?): Tab? = when {
    page == null -> null
    page.hasRoute<HomeRoute>() -> Tab.Home
    page.hasRoute<InboxRoute>() -> Tab.Inbox
    browsePages.any { page.hasRoute(it) } -> Tab.Browse
    else -> null
}

private fun NavHostController.switchTo(tab: Tab, from: Tab) {
    val leavingTab = tab != from

    if (currentDestination?.hasRoute(tab.route::class) == true || popBackStack(tab.route, inclusive = false, saveState = leavingTab)) {
        return
    }

    navigate(tab.route) {
        popUpTo(HomeRoute) { saveState = leavingTab }
        launchSingleTop = true
        restoreState = leavingTab
    }
}

@Composable
fun BottomMenu(model: MainViewModel, navigation: NavHostController) {
    val entry by navigation.currentBackStackEntryAsState()
    val reader by model.reader.collectAsStateWithLifecycle()
    val unread by model.unread.collectAsStateWithLifecycle()
    val here = tabOf(entry?.destination)

    LaunchedEffect(reader, here) {
        if (reader is Reader.Guest && here == Tab.Inbox) {
            navigation.popBackStack(HomeRoute, inclusive = false)
        }
    }

    if (here == null) {
        return
    }

    Row(
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier.fillMaxWidth().background(Site.colours.paper).navigationBarsPadding().padding(horizontal = 12.dp, vertical = 8.dp),
    ) {
        MenuTab("Home", here == Tab.Home, Modifier.weight(1f)) { navigation.switchTo(Tab.Home, here) }
        MenuTab("Browse", here == Tab.Browse, Modifier.weight(1f)) { navigation.switchTo(Tab.Browse, here) }
        if (reader is Reader.Member) {
            MenuTab(if (unread > 0) "Inbox ($unread)" else "Inbox", here == Tab.Inbox, Modifier.weight(1f)) { navigation.switchTo(Tab.Inbox, here) }
        } else if (reader is Reader.Guest) {
            MenuTab("Log in", false, Modifier.weight(1f)) { navigation.navigate(LoginRoute) }
        }
    }
}

@Composable
private fun MenuTab(text: String, chosen: Boolean, modifier: Modifier, onClick: () -> Unit) {
    (val paper, val ink, val hardShadow, val radish) = Site.colours
    val raised = if (chosen) modifier.hardShadow(tabShape, hardShadow, 2.dp).inkBorder(tabShape, ink) else modifier

    Box(
        contentAlignment = Alignment.Center,
        modifier = raised
            .clip(tabShape)
            .background(if (chosen) radish else paper)
            .selectable(selected = chosen, role = Role.Tab, onClick = onClick)
            .defaultMinSize(minHeight = 48.dp)
            .padding(horizontal = 4.dp, vertical = 10.dp),
    ) {
        Text(text, textAlign = TextAlign.Center)
    }
}
