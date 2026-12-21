package moe.fanfiction.app.menu

import androidx.compose.foundation.ScrollState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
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
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.help.HelpPage
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.settings.FULL_CARDS
import moe.fanfiction.app.settings.SHORT_CARDS
import moe.fanfiction.app.shelf.ShelfTab
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.staff.VIEW_ADMIN_PANEL
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.ui.textOf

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
    val newAnnouncement by model.newAnnouncement.collectAsStateWithLifecycle()

    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        model.shown()
    }
    val problem by model.problem.collectAsStateWithLifecycle()
    val member = (reader as? Account.Member)?.user

    val page = rememberScrollState()

    Box(Modifier.fillMaxSize()) {
        MenuRows(member, newAnnouncement, colours, cards, problem, page, model, onOpen, onBack, onLogIn, onLogOut, onLanguages)
        StatusBarCover(page, Site.colours.page)
    }
}

@Composable
private fun MenuRows(
    member: UserDto?,
    newAnnouncement: Boolean,
    colours: String,
    cards: String,
    problem: Throwable?,
    page: ScrollState,
    model: MenuViewModel,
    onOpen: (Destination) -> Unit,
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onLogOut: () -> Unit,
    onLanguages: () -> Unit,
) {
    val lettersNew by model.lettersUnread.collectAsStateWithLifecycle()

    Column(Modifier.fillMaxSize().verticalScroll(page)) {
        PageHead(stringResource(R.string.menu), Site.colours.butter, onBack)
        Column(
            verticalArrangement = Arrangement.spacedBy(22.dp),
            modifier = Modifier.navigationBarsPadding().padding(start = 18.dp, end = 18.dp, top = 8.dp, bottom = 24.dp),
        ) {
            if (member != null) {
                Column {
                    MenuRow(stringResource(R.string.menu_your_profile), "@${member.username}") { onOpen(Destination.Profile(member.username)) }
                    MenuRow(stringResource(R.string.menu_post_story)) { onOpen(Destination.PostStory()) }
                    MenuRow(stringResource(R.string.menu_letters), if (lettersNew > 0) textOf(plainPluralWords(R.plurals.menu_letters_new, lettersNew)) else "") {
                        onOpen(Destination.Letters)
                    }
                    MenuRow(stringResource(R.string.menu_settings), stringResource(R.string.menu_settings_detail)) { onOpen(Destination.Account()) }
                    if (VIEW_ADMIN_PANEL in member.private?.permissions.orEmpty()) {
                        MenuRow(stringResource(R.string.menu_admin), stringResource(R.string.menu_admin_detail)) { onOpen(Destination.Staff()) }
                    }
                }
            } else {
                Column {
                    MenuRow(stringResource(R.string.log_in), "", onLogIn)
                    MenuRow(stringResource(R.string.menu_create_account)) { onOpen(Destination.Register) }
                    MenuRow(stringResource(R.string.menu_languages), stringResource(R.string.menu_languages_detail), onLanguages)
                }
            }
            Column {
                MenuRow(stringResource(R.string.menu_downloads), stringResource(R.string.menu_downloads_detail)) {
                    onOpen(Destination.Shelf(ShelfTab.Downloads.address))
                }
                MenuRow(stringResource(R.string.menu_announcements), if (newAnnouncement) stringResource(R.string.menu_announcements_new) else "") {
                    onOpen(Destination.Announcements)
                }
                MenuRow(stringResource(R.string.menu_suggestions), stringResource(R.string.menu_suggestions_detail)) { onOpen(Destination.Suggestions) }
                MenuRow(stringResource(R.string.menu_help)) { onOpen(Destination.Help(HelpPage.Help.slug)) }
                MenuRow(stringResource(R.string.menu_about), stringResource(R.string.menu_about_detail)) { onOpen(Destination.Help(HelpPage.About.slug)) }
            }
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(stringResource(R.string.menu_colours), style = SiteText.heading, modifier = Modifier.semantics { heading() })
                SiteChoices(
                    choices = colourChoices.map { [value, label] -> Choice(value, stringResource(label)) },
                    chosen = colours,
                    onChoose = model::chooseColours,
                )
            }
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(stringResource(R.string.menu_story_lists), style = SiteText.heading, modifier = Modifier.semantics { heading() })
                SiteChoices(
                    choices = listOf(
                        Choice(FULL_CARDS, stringResource(R.string.menu_cards_with_covers)),
                        Choice(SHORT_CARDS, stringResource(R.string.menu_plain_list)),
                    ),
                    chosen = cards,
                    onChoose = model::chooseCards,
                )
                problem?.let {
                    Text(stringResource(R.string.menu_not_saved, textOf(problemOf(it).text)), color = Site.colours.danger)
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
            text = stringResource(R.string.menu_log_out_question),
            yes = stringResource(R.string.menu_log_out),
            no = stringResource(R.string.menu_stay_logged_in),
            onYes = {
                asking = false
                onLogOut()
            },
            onNo = { asking = false },
        )
    }

    SiteButton(stringResource(R.string.menu_log_out), { asking = true }, primary = false)
}
