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
import androidx.compose.foundation.text.TextAutoSize
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavHostController
import androidx.navigation.compose.currentBackStackEntryAsState
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.hardShadow
import moe.fanfiction.app.ui.inkBorder

private val tabShape = RoundedCornerShape(12.dp)
private val browsePages = listOf(
    BrowseRoute::class, KindRoute::class, NoFandomRoute::class, FandomRoute::class, CastRoute::class, SearchRoute::class,
    CharacterRoute::class, SeriesRoute::class, ProfileRoute::class, UniversesRoute::class, UniverseRoute::class,
)

private enum class Tab(val route: Any) {
    Home(HomeRoute),
    Browse(BrowseRoute),
    Shelf(ShelfRoute()),
    Inbox(InboxRoute),
}

private val memberTabs = listOf(Tab.Inbox)

private fun tabOf(page: NavDestination?): Tab? = when {
    page == null -> null
    page.hasRoute<HomeRoute>() -> Tab.Home
    page.hasRoute<ShelfRoute>() -> Tab.Shelf
    page.hasRoute<InboxRoute>() -> Tab.Inbox
    browsePages.any { page.hasRoute(it) } -> Tab.Browse
    else -> null
}

private fun NavHostController.switchTo(tab: Tab, from: Tab) {
    val leavingTab = tab != from

    val saving = leavingTab && tab == Tab.Home

    if (currentDestination?.hasRoute(tab.route::class) == true || popBackStack(tab.route::class, inclusive = false, saveState = saving)) {
        return
    }

    navigate(tab.route) {
        popUpTo(HomeRoute) { saveState = leavingTab }
        launchSingleTop = true
        restoreState = leavingTab
    }

    if (tabOf(currentDestination) != tab) {
        popBackStack(tab.route::class, inclusive = false)
    }
}

@Composable
fun BottomMenu(model: MainViewModel, navigation: NavHostController) {
    val entry by navigation.currentBackStackEntryAsState()
    val reader by model.reader.collectAsStateWithLifecycle()
    val unread by model.unread.collectAsStateWithLifecycle()
    val here = tabOf(entry?.destination)

    LaunchedEffect(reader, here) {
        if (reader is Account.Guest && here in memberTabs) {
            navigation.popBackStack(HomeRoute, inclusive = false)
        }
    }

    if (here == null) {
        return
    }

    Row(
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier.fillMaxWidth().background(Site.colours.paper).navigationBarsPadding().padding(horizontal = 10.dp, vertical = 8.dp),
    ) {
        MenuTab(stringResource(R.string.app_tab_home), here == Tab.Home, Modifier.weight(1f)) { navigation.switchTo(Tab.Home, here) }
        MenuTab(stringResource(R.string.app_tab_browse), here == Tab.Browse, Modifier.weight(1f)) { navigation.switchTo(Tab.Browse, here) }
        MenuTab(stringResource(R.string.app_tab_shelf), here == Tab.Shelf, Modifier.weight(1f)) { navigation.switchTo(Tab.Shelf, here) }
        if (reader is Account.Member) {
            MenuTab(if (unread > 0) stringResource(R.string.app_tab_inbox_unread, unread) else stringResource(R.string.app_tab_inbox), here == Tab.Inbox, Modifier.weight(1f)) { navigation.switchTo(Tab.Inbox, here) }
        } else if (reader is Account.Guest) {
            MenuTab(stringResource(R.string.log_in), false, Modifier.weight(1f)) { navigation.navigate(LoginRoute) }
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
        Text(text, textAlign = TextAlign.Center, maxLines = 1, autoSize = TextAutoSize.StepBased(minFontSize = 8.sp, maxFontSize = SiteText.body.fontSize, stepSize = 1.sp))
    }
}
