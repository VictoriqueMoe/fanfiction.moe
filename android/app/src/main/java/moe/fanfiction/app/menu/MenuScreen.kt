package moe.fanfiction.app.menu

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.settings.FULL_CARDS
import moe.fanfiction.app.settings.SHORT_CARDS
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine

private const val OPENS_SITE = "opens the site"

@Composable
fun MenuScreen(
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onLogOut: () -> Unit,
    onLanguages: () -> Unit,
    model: MenuViewModel = hiltViewModel(),
) {
    val reader by model.reader.collectAsStateWithLifecycle()
    val colours by model.colours.collectAsStateWithLifecycle()
    val cards by model.cards.collectAsStateWithLifecycle()
    val problem by model.problem.collectAsStateWithLifecycle()
    val member = (reader as? Reader.Member)?.user

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        PageHead("Menu", Site.colours.butter, onBack)
        Column(
            verticalArrangement = Arrangement.spacedBy(22.dp),
            modifier = Modifier.navigationBarsPadding().padding(start = 18.dp, end = 18.dp, top = 8.dp, bottom = 24.dp),
        ) {
            if (member != null) {
                Column {
                    MenuRow("Your profile", "@${member.username}") { onOpen(Destination.OnSite("/users/${member.username}")) }
                    MenuRow("Letters", OPENS_SITE) { onOpen(Destination.OnSite("/messages")) }
                    MenuRow("Settings", OPENS_SITE) { onOpen(Destination.OnSite("/account")) }
                }
            } else {
                Column {
                    MenuRow("Log in", "", onLogIn)
                    MenuRow("Create an account", OPENS_SITE) { onOpen(Destination.OnSite("/register")) }
                    MenuRow("Languages", "which stories you see", onLanguages)
                }
            }
            Column {
                MenuRow("Announcements", OPENS_SITE) { onOpen(Destination.OnSite("/announcements")) }
                MenuRow("Suggestions", OPENS_SITE) { onOpen(Destination.OnSite("/suggestions")) }
                MenuRow("Help", OPENS_SITE) { onOpen(Destination.OnSite("/help")) }
                MenuRow("About and privacy", OPENS_SITE) { onOpen(Destination.OnSite("/about")) }
            }
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text("Colours", style = SiteText.heading, modifier = Modifier.semantics { heading() })
                SiteChoices(
                    choices = listOf(Choice(MATCH_PHONE, "Match phone"), Choice("light", "Light"), Choice("dark", "Dark")),
                    chosen = colours,
                    onChoose = model::chooseColours,
                )
            }
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text("Story lists", style = SiteText.heading, modifier = Modifier.semantics { heading() })
                SiteChoices(
                    choices = listOf(Choice(FULL_CARDS, "Cards with covers"), Choice(SHORT_CARDS, "Plain list")),
                    chosen = cards,
                    onChoose = model::chooseCards,
                )
                problem?.let {
                    Text("Your account did not save that. ${problemOf(it).text}", color = Site.colours.danger)
                }
            }
            if (member != null) {
                LogOut(onLogOut)
            }
        }
    }
}

@Composable
private fun LogOut(onLogOut: () -> Unit) {
    var asking by rememberSaveable { mutableStateOf(false) }

    if (asking) {
        ConfirmDialog(
            text = "Log out of the app? You stop getting notifications on this phone.",
            yes = "Log out",
            no = "Stay logged in",
            onYes = {
                asking = false
                onLogOut()
            },
            onNo = { asking = false },
        )
    }

    SiteButton("Log out", { asking = true }, primary = false)
}

@Composable
private fun MenuRow(text: String, detail: String, onClick: () -> Unit) {
    FlowRow(
        horizontalArrangement = Arrangement.SpaceBetween,
        itemVerticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .dashedLine(Site.colours.rule)
            .clickable(onClick = onClick)
            .heightIn(min = 52.dp)
            .padding(vertical = 12.dp),
    ) {
        Text(text)
        Text(detail, style = SiteText.hand, color = Site.colours.muted)
    }
}
