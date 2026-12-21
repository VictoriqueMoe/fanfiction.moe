package moe.fanfiction.app.world

import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.maxLengthReject
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import moe.fanfiction.app.Destination
import moe.fanfiction.app.ProblemView
import moe.fanfiction.app.R
import moe.fanfiction.app.account.Hint
import moe.fanfiction.app.account.SectionTitle
import moe.fanfiction.app.editor.RichEditor
import moe.fanfiction.app.editor.TextEditor
import moe.fanfiction.app.paging.counted
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.ConfirmDialog
import moe.fanfiction.app.ui.PageHead
import moe.fanfiction.app.ui.Portrait
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteCheckbox
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SitePickOne
import moe.fanfiction.app.ui.StatusBarCover
import moe.fanfiction.app.ui.dashedLine
import moe.fanfiction.app.ui.textOf
import moe.fanfiction.app.ui.words
import androidx.compose.runtime.key
import moe.fanfiction.app.write.FormField
import moe.fanfiction.app.write.KeptNotice
import moe.fanfiction.app.write.leaveWords
import moe.fanfiction.app.write.textLength

@Composable
fun CharacterEditScreen(
    onBack: () -> Unit,
    onLogIn: () -> Unit,
    onCharacter: (String) -> Unit,
    onGone: (Destination?) -> Unit,
    model: CharacterEditViewModel = hiltViewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    (val loaded, val problem, val denied, val character, val changed, val offered, val notKept, val saved, val deleted, val after) = state
    val fields = model.fields
    val page = rememberScrollState()
    var leaving by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(saved, denied, deleted) {
        when {
            deleted -> onGone(after)
            saved || denied -> onCharacter(model.id)
        }
    }
    BackHandler(enabled = changed) { leaving = true }

    Column(Modifier.fillMaxSize().imePadding()) {
        Box(Modifier.weight(1f)) {
            Column(Modifier.fillMaxSize().verticalScroll(page)) {
                PageHead(
                    title = stringResource(R.string.world_edit_profile),
                    fill = Site.colours.butter,
                    onBack = {
                        if (changed) {
                            leaving = true
                        } else {
                            onBack()
                        }
                    },
                    crumb = character?.name.orEmpty(),
                    back = stringResource(R.string.cancel),
                )
                Column(verticalArrangement = Arrangement.spacedBy(26.dp), modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 24.dp)) {
                    when {
                        problem != null -> ProblemView(problem, model::load, onLogIn)
                        !loaded || fields == null || character == null -> Text(stringResource(R.string.loading), color = Site.colours.muted)
                        else -> {
                            Notices(state, model)
                            Profile(state, fields, model)
                            Relationships(state, model)
                            Picture(state, model)
                            Removal(state, model)
                        }
                    }
                }
            }
            StatusBarCover(page, Site.colours.page)
        }
        if (loaded && problem == null && fields != null) {
            SaveBar(state, fields, model)
        }
    }

    if (leaving) {
        ConfirmDialog(
            text = textOf(leaveWords(words(R.string.write_what_profile), offered, notKept)),
            yes = stringResource(R.string.leave),
            no = stringResource(R.string.world_keep_writing),
            onYes = {
                leaving = false
                onBack()
            },
            onNo = { leaving = false },
        )
    }
}

@Composable
private fun Notices(state: CharacterEditState, model: CharacterEditViewModel) {
    (val kept, val offered, val notKept) = state

    KeptNotice(kept?.let { textOf(it) }, offered, model::carryOn, model::discard)
    if (notKept) {
        Text(stringResource(R.string.world_profile_not_kept), color = Site.colours.danger)
    }
}

@Composable
private fun Profile(state: CharacterEditState, fields: CharacterWriting, model: CharacterEditViewModel) {
    (val character, val isOpen) = state
    val length = textLength(fields.description.draft.text)

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.world_profile))
        SiteField(stringResource(R.string.world_name), fields.name, limit = InputTransformation.maxLengthReject(CHARACTER_NAME_LENGTH))
        TextEditor(stringResource(R.string.world_short_description), fields.description, hint = stringResource(R.string.world_short_description_hint), below = {
            Text(
                stringResource(R.string.world_characters_used, counted(length), counted(DESCRIPTION_LENGTH)),
                color = if (length > DESCRIPTION_LENGTH) Site.colours.danger else Site.colours.muted,
            )
        })
        RichEditor(stringResource(R.string.world_backstory), fields.backstory, stringResource(R.string.world_backstory_hint))
        if (character?.isOriginal == true) {
            SiteCheckbox(
                label = stringResource(R.string.world_character_open),
                checked = isOpen,
                onChange = model::open,
                hint = stringResource(R.string.world_character_open_hint),
            )
        }
    }
}

@Composable
private fun Relationships(state: CharacterEditState, model: CharacterEditViewModel) {
    (val others, val rows, val restores) = state
    val offered = listOf(Choice("", stringResource(R.string.world_pick_character))) + others.map { Choice(it.id, it.name) }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.world_relationships))
        for ((val key, val label, val relatedId, val name) in rows) {
            val listed = relatedId.isEmpty() || others.any { it.id == relatedId }
            val choices = if (listed) offered else offered + Choice(relatedId, name.ifEmpty { stringResource(R.string.world_character_not_listed) })

            key(key) {
                Column(Modifier.fillMaxWidth().dashedLine(Site.colours.rule), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    FormField(
                        label = stringResource(R.string.world_relation_is),
                        value = label,
                        onChange = { typed -> model.changeRow(key) { copy(label = typed) } },
                        restored = restores,
                        limit = InputTransformation.maxLengthReject(LABEL_LENGTH),
                    )
                    SitePickOne(stringResource(R.string.world_relation_of), choices, relatedId, { chosen -> model.changeRow(key) { copy(relatedId = chosen, name = "") } })
                    SiteButton(stringResource(R.string.remove), { model.removeRow(key) }, primary = false, small = true)
                }
            }
        }
        SiteButton(stringResource(R.string.world_add_relationship), model::addRow, primary = false, small = true, enabled = rows.size < MOST_RELATIONSHIPS)
    }
}

@Composable
private fun Picture(state: CharacterEditState, model: CharacterEditViewModel) {
    (val character, val picture, val pictureNote, val pictureProblem, val uploading) = state
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { picked ->
        if (picked != null) {
            model.pickPicture(picked)
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.world_picture))
        if (picture.isNotEmpty()) {
            Portrait(picture, character?.name.orEmpty(), 124.dp, caption = character?.name.orEmpty())
        }
        if (pictureNote != null) {
            Text(textOf(pictureNote))
        }
        if (pictureProblem != null) {
            Text(textOf(pictureProblem), color = Site.colours.danger)
        }
        Hint(stringResource(R.string.world_picture_saved_at_once))
        SiteButton(
            text = stringResource(
                when {
                    uploading -> R.string.world_uploading
                    picture.isEmpty() -> R.string.world_add_picture
                    else -> R.string.world_change_picture
                },
            ),
            onClick = { picker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) },
            primary = false,
            enabled = !uploading,
        )
    }
}

@Composable
private fun Removal(state: CharacterEditState, model: CharacterEditViewModel) {
    (val character, val mine, val busy) = state
    var deleting by rememberSaveable { mutableStateOf(false) }

    if (character == null || !(character.canDelete || mine)) {
        return
    }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionTitle(stringResource(R.string.delete))
        if (character.canDelete) {
            SiteButton(stringResource(R.string.world_delete_character), { deleting = true }, primary = false, enabled = !busy)
        } else {
            Text(stringResource(R.string.world_character_in_stories, character.name))
        }
    }

    if (deleting) {
        ConfirmDialog(
            text = stringResource(R.string.world_delete_character_question, character.name),
            yes = stringResource(R.string.world_delete_them),
            no = stringResource(R.string.world_keep_them),
            onYes = {
                deleting = false
                model.delete()
            },
            onNo = { deleting = false },
        )
    }
}

@Composable
private fun SaveBar(state: CharacterEditState, fields: CharacterWriting, model: CharacterEditViewModel) {
    (val busy, val saveProblem) = state

    Column(
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier
            .fillMaxWidth()
            .dashedLine(Site.colours.rule)
            .navigationBarsPadding()
            .padding(horizontal = 16.dp, vertical = 10.dp),
    ) {
        if (saveProblem != null) {
            Text(textOf(saveProblem), color = Site.colours.danger)
        }
        SiteButton(stringResource(if (busy) R.string.saving else R.string.world_save_profile), model::save, enabled = !busy && fields.name.text.isNotBlank())
    }
}
