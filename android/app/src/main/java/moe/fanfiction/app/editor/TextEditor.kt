package moe.fanfiction.app.editor

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.OutputTransformation
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.inkBorder

private val editorShape = RoundedCornerShape(12.dp)
private val styles = listOf(MarkKind.Bold to R.string.editor_bold, MarkKind.Italic to R.string.editor_italic, MarkKind.Strike to R.string.editor_strike)
private val lines = listOf(LineKind.Quote to R.string.editor_quote, LineKind.Bullets to R.string.editor_bullets, LineKind.Numbers to R.string.editor_numbers)

private class Styling(val length: Int, val hash: Int, val marks: List<Mark>, val styles: Map<Int, LineStyle>)

@Stable
class EditorState(private val original: String, rich: Boolean = false, start: Draft = draftOf(original, rich)) {
    private val untouched = draftOf(original, rich)
    private val beforeDeleting = mutableListOf<Styling>()
    private var kept by mutableStateOf(start)

    val input = TextFieldState(start.text, TextRange(start.from, start.to))
    val losesShape = changesShape(original, rich)

    val draft: Draft
        get() = at(input.text.toString(), input.selection)

    val isChanged: Boolean
        get() = html != original

    val html: String
        get() {
            (val text, val marks, val styles) = draft

            return if (text == untouched.text && marks == untouched.marks && styles == untouched.styles) original else draft.toHtml()
        }

    val keepUp = InputTransformation {
        val before = at(originalText.toString(), originalSelection)
        val now = asCharSequence().toString()
        val next = before.typed(now, selection.min, selection.max)

        if (now.length < before.text.length && (before.marks.isNotEmpty() || before.styles.isNotEmpty())) {
            beforeDeleting += Styling(before.text.length, before.text.hashCode(), before.marks, before.styles)
        }
        if (next.text != now) {
            replace(0, length, next.text)
            selection = TextRange(next.from, next.to)
        }
        kept = next
    }

    fun change(edit: Draft.() -> Draft) {
        val next = draft.edit()

        beforeDeleting.clear()
        input.edit {
            if (next.text != asCharSequence().toString()) {
                replace(0, length, next.text)
            }
            selection = TextRange(next.from, next.to)
        }
        kept = next
    }

    private fun at(text: String, selection: TextRange): Draft {
        val undone = if (text == kept.text) {
            null
        } else {
            beforeDeleting.lastOrNull { it.length == text.length && it.hash == text.hashCode() }?.let { Draft(text, it.marks, styles = it.styles) }
        }

        return (undone ?: kept).follow(text, selection.min, selection.max)
    }
}

fun styleOf(mark: Mark, accent: Color): SpanStyle = when (mark.kind) {
    MarkKind.Link -> SpanStyle(color = accent, textDecoration = TextDecoration.Underline)
    MarkKind.Bold -> SpanStyle(fontWeight = FontWeight.Bold)
    MarkKind.Italic -> SpanStyle(fontStyle = FontStyle.Italic)
    MarkKind.Strike -> SpanStyle(textDecoration = TextDecoration.LineThrough)
    MarkKind.Underline -> SpanStyle(textDecoration = TextDecoration.Underline)
    MarkKind.Code -> SpanStyle(fontFamily = FontFamily.Monospace)
    MarkKind.Colour -> colourValue(mark.address)?.let { SpanStyle(color = Color(it)) } ?: SpanStyle()
}

@Composable
fun rememberEditor(html: String): EditorState = rememberSaveable(
    html,
    saver = Saver(
        save = { siteJson.encodeToString(it.draft) },
        restore = { EditorState(html, start = siteJson.decodeFromString(it)) },
    ),
) { EditorState(html) }

@Composable
fun TextEditor(
    label: String,
    editor: EditorState,
    modifier: Modifier = Modifier,
    hint: String = "",
    tools: @Composable () -> Unit = {},
    below: @Composable () -> Unit = {},
) {
    (val paper, val ink, val muted, val accent) = Site.colours
    val styled = remember(editor, accent) {
        OutputTransformation {
            for (mark in editor.draft.marks) {
                if (mark.start < length) {
                    addStyle(styleOf(mark, accent), mark.start, minOf(mark.end, length))
                }
            }
        }
    }

    Column(modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(label, style = SiteText.small)
        if (hint.isNotEmpty()) {
            Text(hint, style = SiteText.small, color = muted)
        }
        if (editor.losesShape) {
            Text(stringResource(R.string.editor_list_loses_shape), style = SiteText.small)
        }
        Box(Modifier.fillMaxWidth().inkBorder(editorShape, ink).background(paper, editorShape).padding(14.dp)) {
            BasicTextField(
                state = editor.input,
                inputTransformation = editor.keepUp,
                outputTransformation = styled,
                textStyle = SiteText.body.copy(color = ink),
                cursorBrush = SolidColor(accent),
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                modifier = Modifier.fillMaxWidth().heightIn(min = 110.dp).semantics { contentDescription = label },
            )
        }
        below()
        EditorTools(editor, tools)
    }
}

@Composable
private fun EditorTools(editor: EditorState, tools: @Composable () -> Unit) {
    var linking by rememberSaveable { mutableStateOf(false) }
    var formatting by rememberSaveable { mutableStateOf(false) }
    val draft = editor.draft

    fun choose(change: () -> Unit) {
        formatting = false
        change()
    }

    if (linking) {
        LinkDialog(
            address = draft.linkHere()?.address.orEmpty(),
            onSave = {
                linking = false
                editor.change { link(it) }
            },
            onClose = { linking = false },
        )
    }
    if (formatting) {
        SiteSheet(stringResource(R.string.editor_format), { formatting = false }) {
            Column {
                for ([kind, name] in styles) {
                    MenuRow(stringResource(name), onOrOff(draft.isOn(kind))) { choose { editor.change { toggle(kind) } } }
                }
                for ([kind, name] in lines) {
                    MenuRow(stringResource(name), onOrOff(draft.isOn(kind))) { choose { editor.change { toggle(kind) } } }
                }
                MenuRow(stringResource(R.string.editor_link), onOrOff(draft.isOn(MarkKind.Link))) { choose { linking = true } }
            }
        }
    }

    FlowRow(
        horizontalArrangement = Arrangement.spacedBy(14.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
        itemVerticalAlignment = Alignment.CenterVertically,
    ) {
        SiteButton(stringResource(R.string.editor_format), { formatting = true }, primary = false, small = true)
        tools()
    }
}

@Composable
private fun onOrOff(on: Boolean): String = if (on) stringResource(R.string.editor_on) else ""

@Composable
private fun LinkDialog(address: String, onSave: (String) -> Unit, onClose: () -> Unit) {
    val typed = rememberTextFieldState(address.ifEmpty { "https://" })

    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton(stringResource(R.string.editor_save_link), { onSave(typed.text.toString().takeIf { it != "https://" }.orEmpty()) }) },
        dismissButton = {
            if (address.isEmpty()) {
                SiteButton(stringResource(R.string.cancel), onClose, primary = false)
            } else {
                SiteButton(stringResource(R.string.editor_remove_link), { onSave("") }, primary = false)
            }
        },
        title = { Text(stringResource(R.string.editor_link), style = SiteText.heading, color = Site.colours.ink) },
        text = { SiteField(stringResource(R.string.editor_address), typed, keyboard = KeyboardOptions(keyboardType = KeyboardType.Uri)) },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}
