package moe.fanfiction.app.home

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.net.ReaderLanguages
import moe.fanfiction.app.net.dto.LanguageDto
import moe.fanfiction.app.story.StoryRepository
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteText

data class LanguagesState(val languages: List<LanguageDto> = emptyList(), val loading: Boolean = true, val problem: Throwable? = null)

@HiltViewModel
class LanguagesViewModel @Inject constructor(private val stories: StoryRepository, private val reader: ReaderLanguages) : ViewModel() {
    private val _state = MutableStateFlow(LanguagesState())

    val state: StateFlow<LanguagesState> = _state
    val chosen: StateFlow<List<String>> = reader.chosen

    init {
        load()
    }

    fun load() {
        _state.value = LanguagesState()
        viewModelScope.launch {
            stories.languages()
                .onSuccess { languages -> _state.update { it.copy(languages = languages, loading = false) } }
                .onFailure { problem -> _state.update { it.copy(problem = problem, loading = false) } }
        }
    }

    fun toggle(code: String, on: Boolean) {
        reader.choose(if (on) reader.chosen.value + code else reader.chosen.value - code)
    }
}

@Composable
fun LanguagesScreen(onBack: () -> Unit, onLogIn: () -> Unit, model: LanguagesViewModel = hiltViewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val chosen by model.chosen.collectAsStateWithLifecycle()

    LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        item { SiteButton("Back", onBack, primary = false) }
        item { Text("Only show stories in", style = SiteText.title, modifier = Modifier.semantics { heading() }) }
        item {
            Text(
                if (chosen.isEmpty()) {
                    "You see stories in every language. Pick languages to hide the rest everywhere, numbers included."
                } else {
                    "Stories in other languages are hidden everywhere, numbers included."
                },
            )
        }
        state.problem?.let { problem ->
            item { ProblemView(problem, model::load, onLogIn) }
        }
        items(state.languages, key = { it.code }) { language ->
            SiteCheckbox(language.name, language.code in chosen, { model.toggle(language.code, it) })
        }
    }
}
