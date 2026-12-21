package moe.fanfiction.app.letters

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import moe.fanfiction.app.Destination
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.browse.BrowseRepository
import moe.fanfiction.app.net.dto.SearchResultDto
import moe.fanfiction.app.problemOf
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.typingPause

private const val ENOUGH_TO_SEARCH = 2

data class PeopleFound(val people: List<SearchResultDto> = emptyList(), val searched: Boolean = false, val problem: Throwable? = null)

@HiltViewModel
class NewLetterViewModel @Inject constructor(private val browse: BrowseRepository, private val account: AccountRepository) : ViewModel() {
    private val _found = MutableStateFlow(PeopleFound())
    private var finding: Job? = null

    val to = TextFieldState()
    val found: StateFlow<PeopleFound> = _found

    fun find(typed: String) {
        val text = typed.trim()
        val me = (account.reader.value as? Account.Member)?.user?.id

        finding?.cancel()

        if (text.length < ENOUGH_TO_SEARCH) {
            _found.value = PeopleFound()
            return
        }

        finding = viewModelScope.launch {
            delay(typingPause)
            _found.value = browse.people(text).fold(
                onSuccess = { people -> PeopleFound(people.filter { it.id != me }, searched = true) },
                onFailure = { PeopleFound(problem = it) },
            )
        }
    }
}

@Composable
fun NewLetterScreen(onOpen: (Destination) -> Unit, onBack: () -> Unit, model: NewLetterViewModel = hiltViewModel()) {
    val found by model.found.collectAsStateWithLifecycle()
    (val people, val searched, val problem) = found
    (val muted, val rule, val danger) = Site.colours

    LaunchedEffect(model) {
        snapshotFlow { model.to.text.toString() }.distinctUntilChanged().collectLatest(model::find)
    }

    Column(Modifier.fillMaxSize().imePadding().verticalScroll(rememberScrollState())) {
        PageHead(stringResource(R.string.letters_a_new_letter), Site.colours.mint, onBack, crumb = stringResource(R.string.letters_letters))
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SiteField(stringResource(R.string.letters_to), model.to)
            Hint(stringResource(R.string.letters_start_typing))
            if (problem != null) {
                Text(stringResource(R.string.letters_people_not_searched, textOf(problemOf(problem).text)), color = danger)
            }
            if (searched && people.isEmpty()) {
                Text(stringResource(R.string.letters_nobody_found), color = muted)
            }
            Column {
                for ((val id, val title, val author) in people) {
                    (val username) = author

                    Column(
                        verticalArrangement = Arrangement.Center,
                        modifier = Modifier
                            .fillMaxWidth()
                            .dashedLine(rule)
                            .clickable(role = Role.Button) { onOpen(Destination.LetterTo(id)) }
                            .heightIn(min = 52.dp)
                            .padding(vertical = 8.dp),
                    ) {
                        Text(title.ifEmpty { username })
                        Text("@$username", style = SiteText.small, color = muted)
                    }
                }
            }
        }
    }
}
