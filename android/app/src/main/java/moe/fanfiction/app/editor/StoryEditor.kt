package moe.fanfiction.app.editor

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.OutputTransformation
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.rememberSliderState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.ParagraphStyle
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import kotlinx.coroutines.launch
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.BlockView
import moe.fanfiction.app.ui.Choice
import moe.fanfiction.app.ui.FullPage
import moe.fanfiction.app.ui.MenuRow
import moe.fanfiction.app.ui.Site
import moe.fanfiction.app.ui.SiteButton
import moe.fanfiction.app.ui.SiteChoices
import moe.fanfiction.app.ui.SiteField
import moe.fanfiction.app.ui.SiteSheet
import moe.fanfiction.app.ui.SiteTextArea
import moe.fanfiction.app.ui.SiteText
import moe.fanfiction.app.ui.TextButton
import moe.fanfiction.app.ui.inkBorder
import moe.fanfiction.app.ui.richText
import moe.fanfiction.app.ui.textOf

const val FIRST_COLOUR = "#a3305a"

private const val HEADING_SIZE = 1.5f
private const val SUBHEADING_SIZE = 1.25f
private const val HUES = 360f
private val boxShape = RoundedCornerShape(12.dp)
private val modes = listOf(RICH to R.string.editor_rich_text, MARKDOWN to R.string.editor_markdown)
private val views = listOf(false to R.string.editor_write, true to R.string.editor_preview)
private val marks = listOf(MarkKind.Bold to R.string.editor_bold, MarkKind.Italic to R.string.editor_italic, MarkKind.Strike to R.string.editor_strike)
private val heads = listOf(Block.Heading to R.string.editor_heading, Block.Subheading to R.string.editor_subheading)
private val listed = listOf(LineKind.Quote to R.string.editor_quote, LineKind.Bullets to R.string.editor_bullets, LineKind.Numbers to R.string.editor_numbers)
private val sides = listOf(Align.Left to R.string.editor_left, Align.Centre to R.string.editor_centre, Align.Right to R.string.editor_right)
private val wrapped = listOf(
    Triple(R.string.editor_bold, "**", R.string.editor_bold_words),
    Triple(R.string.editor_italic, "*", R.string.editor_italic_words),
    Triple(R.string.editor_strike, "~~", R.string.editor_struck_words),
)
private val headed = listOf(R.string.editor_heading to "## ", R.string.editor_subheading to "### ")
private val starts = listOf(R.string.editor_quote to "> ", R.string.editor_bullets to "- ")
private val aligned = listOf(R.string.editor_centre to Align.Centre, R.string.editor_right to Align.Right)

private fun alignOf(align: Align): TextAlign = when (align) {
    Align.Left -> TextAlign.Start
    Align.Centre -> TextAlign.Center
    Align.Right -> TextAlign.End
    Align.Justify -> TextAlign.Justify
}

@Composable
private fun onOrOff(on: Boolean): String = if (on) stringResource(R.string.editor_on) else ""

@Composable
fun StoryEditor(label: String, chapter: ChapterText, onMode: (String) -> Unit, onPreview: () -> Unit) {
    val scope = rememberCoroutineScope()
    var previewing by rememberSaveable { mutableStateOf(false) }
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { picked ->
        if (picked == null) {
            chapter.replacing = null
        } else {
            scope.launch { chapter.addPicture(picked) }
        }
    }
    val images = PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)

    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text(label, style = SiteText.small)
        SiteChoices(modes.map { [value, label] -> Choice(value, stringResource(label)) }, chapter.mode, { mode ->
            chapter.switchTo(mode)
            onMode(mode)
        })
        if (chapter.mode == MARKDOWN) {
            SiteChoices(views.map { [value, label] -> Choice(value, stringResource(label)) }, previewing, { previewing = it })
        }
        if (chapter.uploading) {
            Text(stringResource(R.string.editor_uploading_picture), color = Site.colours.muted)
        }
        chapter.problem?.let { Text(textOf(it), color = Site.colours.danger) }
        if (chapter.losesShape) {
            Text(stringResource(R.string.editor_chapter_loses_shape), style = SiteText.small)
        }
        WaitingPictures(chapter) { waiting ->
            chapter.replacing = waiting
            picker.launch(images)
        }
        when {
            chapter.mode == RICH -> RichBox(label, chapter.rich, warns = false)
            previewing -> MarkdownPreview(chapter.html)
            else -> MarkdownBox(label, chapter)
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(14.dp), verticalArrangement = Arrangement.spacedBy(6.dp), itemVerticalAlignment = Alignment.CenterVertically) {
            if (chapter.mode == RICH) {
                RichFormat(chapter.rich)
            } else if (!previewing) {
                MarkdownFormat(chapter)
            }
            TextButton(stringResource(R.string.editor_add_pictures), {
                chapter.replacing = null
                picker.launch(images)
            })
            TextButton(stringResource(R.string.editor_preview_as_pages), onPreview)
        }
        if (chapter.mode == RICH) {
            Pictures(chapter)
        }
    }
}

@Composable
fun RichEditor(label: String, editor: EditorState, placeholder: String) {
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text(label, style = SiteText.small)
        RichBox(label, editor, placeholder)
        RichFormat(editor)
    }
}

@Composable
private fun RichBox(label: String, editor: EditorState, placeholder: String = stringResource(R.string.editor_write_your_story), warns: Boolean = true) {
    (val paper, val ink, val muted, val accent) = Site.colours
    val styled = remember(editor, accent, muted) {
        OutputTransformation {
            val draft = editor.draft

            for (mark in draft.marks) {
                if (mark.start < length) {
                    addStyle(styleOf(mark, accent), mark.start, minOf(mark.end, length))
                }
            }
            for ([index, line] in linesOf(draft.text).withIndex()) {
                val style = draft.styles[index] ?: continue
                val end = minOf(line.end, length)

                if (line.start >= end) {
                    continue
                }

                when (style.block) {
                    Block.Heading -> addStyle(SpanStyle(fontSize = HEADING_SIZE.em, fontWeight = FontWeight.Bold), line.start, end)
                    Block.Subheading -> addStyle(SpanStyle(fontSize = SUBHEADING_SIZE.em, fontWeight = FontWeight.Bold), line.start, end)
                    Block.Paragraph -> Unit
                    else -> addStyle(SpanStyle(color = muted), line.start, end)
                }
                if (style.align != Align.Left || style.block == Block.Divider) {
                    addStyle(ParagraphStyle(textAlign = if (style.block == Block.Divider) TextAlign.Center else alignOf(style.align)), line.start, end)
                }
            }
        }
    }

    if (warns && editor.losesShape) {
        Text(stringResource(R.string.editor_text_loses_shape), style = SiteText.small)
    }
    Box(Modifier.fillMaxWidth().inkBorder(boxShape, ink).background(paper, boxShape).padding(14.dp)) {
        if (editor.input.text.isEmpty()) {
            Text(placeholder, color = muted)
        }
        BasicTextField(
            state = editor.input,
            inputTransformation = editor.keepUp,
            outputTransformation = styled,
            textStyle = SiteText.body.copy(color = ink),
            cursorBrush = SolidColor(accent),
            keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
            modifier = Modifier.fillMaxWidth().heightIn(min = 220.dp).semantics { contentDescription = label },
        )
    }
}

@Composable
private fun MarkdownBox(label: String, chapter: ChapterText) {
    (val paper, val ink, val muted, val accent) = Site.colours
    val described = stringResource(R.string.editor_label_in_markdown, label)

    Text(
        stringResource(R.string.editor_markdown_help),
        style = SiteText.small,
        color = muted,
    )
    Box(Modifier.fillMaxWidth().inkBorder(boxShape, ink).background(paper, boxShape).padding(14.dp)) {
        if (chapter.markdown.text.isEmpty()) {
            Text(stringResource(R.string.editor_write_your_story), color = muted)
        }
        BasicTextField(
            state = chapter.markdown,
            textStyle = SiteText.body.copy(color = ink, fontFamily = FontFamily.Monospace),
            cursorBrush = SolidColor(accent),
            modifier = Modifier.fillMaxWidth().heightIn(min = 220.dp).semantics { contentDescription = described },
        )
    }
}

@Composable
private fun MarkdownPreview(html: String) {
    val blocks = remember(html) { richText(html, BuildConfig.BASE_URL, findLinks = true) }

    Column(Modifier.fillMaxWidth().inkBorder(boxShape, Site.colours.ink).background(Site.colours.paper, boxShape).padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        for (block in blocks) {
            BlockView(block, SiteText.body)
        }
        if (blocks.isEmpty()) {
            Text(stringResource(R.string.editor_nothing_written), color = Site.colours.muted)
        }
    }
}

@Composable
private fun RichFormat(editor: EditorState) {
    var formatting by rememberSaveable { mutableStateOf(false) }
    var linking by rememberSaveable { mutableStateOf(false) }
    var colouring by rememberSaveable { mutableStateOf(false) }
    val draft = editor.draft

    fun choose(change: Draft.() -> Draft) {
        formatting = false
        editor.change(change)
    }

    SiteButton(stringResource(R.string.editor_format), { formatting = true }, primary = false, small = true)

    if (formatting) {
        SiteSheet(stringResource(R.string.editor_format), { formatting = false }) {
            Column {
                for ([kind, name] in marks) {
                    MenuRow(stringResource(name), onOrOff(draft.isOn(kind))) { choose { toggle(kind) } }
                }
                for ([block, name] in heads) {
                    MenuRow(stringResource(name), onOrOff(draft.isBlock(block))) { choose { toggleBlock(block) } }
                }
                for ([kind, name] in listed) {
                    MenuRow(stringResource(name), onOrOff(draft.isOn(kind))) { choose { toggle(kind) } }
                }
                for ([align, name] in sides) {
                    MenuRow(stringResource(name), onOrOff(draft.alignment() == align)) { choose { align(align) } }
                }
                MenuRow(stringResource(R.string.editor_divider)) { choose { insert(LineStyle(Block.Divider)) } }
                MenuRow(stringResource(R.string.editor_link), onOrOff(draft.isOn(MarkKind.Link))) {
                    formatting = false
                    linking = true
                }
                MenuRow(stringResource(R.string.editor_text_colour), if (draft.from == draft.to) stringResource(R.string.editor_choose_words_first) else draft.colourHere().orEmpty()) {
                    formatting = false
                    colouring = draft.from != draft.to
                }
                if (draft.colourHere() != null) {
                    MenuRow(stringResource(R.string.editor_no_colour)) { choose { colour(null) } }
                }
            }
        }
    }
    if (linking) {
        AddressDialog(draft.linkHere()?.address.orEmpty(), { linking = false }) { address ->
            linking = false
            editor.change { link(address) }
        }
    }
    if (colouring) {
        ColourDialog(draft.colourHere() ?: FIRST_COLOUR, { colouring = false }) { colour ->
            colouring = false
            editor.change { colour(colour) }
        }
    }
}

@Composable
private fun MarkdownFormat(chapter: ChapterText) {
    var formatting by rememberSaveable { mutableStateOf(false) }
    var colouring by rememberSaveable { mutableStateOf(false) }
    var importing by rememberSaveable { mutableStateOf(false) }
    val linkText = stringResource(R.string.editor_link_text)
    val colouredWords = stringResource(R.string.editor_coloured_words)

    fun choose(change: () -> Unit) {
        formatting = false
        change()
    }

    SiteButton(stringResource(R.string.editor_format), { formatting = true }, primary = false, small = true)
    TextButton(stringResource(R.string.editor_import_html), { importing = true })

    if (formatting) {
        SiteSheet(stringResource(R.string.editor_format), { formatting = false }) {
            Column {
                for ([name, mark, fallback] in wrapped) {
                    val sample = stringResource(fallback)

                    MenuRow(stringResource(name)) { choose { chapter.shortcut { wrapInline(it, mark, sample) } } }
                }
                for ([name, marker] in headed) {
                    MenuRow(stringResource(name)) { choose { chapter.shortcut { prefixLines(it, headingMarks) { marker } } } }
                }
                for ([name, marker] in starts) {
                    MenuRow(stringResource(name)) { choose { chapter.shortcut { prefixLines(it) { marker } } } }
                }
                MenuRow(stringResource(R.string.editor_numbers)) { choose { chapter.shortcut { prefixLines(it) { index -> "${index + 1}. " } } } }
                for ([name, side] in aligned) {
                    MenuRow(stringResource(name)) { choose { chapter.shortcut { replaceParagraphs(it) { paragraphs -> alignedMarkdown(paragraphs, side) } } } }
                }
                MenuRow(stringResource(R.string.editor_divider)) { choose { chapter.shortcut { insertBlock(it, "---") } } }
                MenuRow(stringResource(R.string.editor_link)) { choose { chapter.shortcut { wrapLink(it, linkText) } } }
                MenuRow(stringResource(R.string.editor_colour)) {
                    formatting = false
                    colouring = true
                }
            }
        }
    }
    if (colouring) {
        ColourDialog(FIRST_COLOUR, { colouring = false }) { colour ->
            colouring = false
            chapter.shortcut { replaceSelection(it, colouredWords) { words -> colouredMarkdown(words, colour) } }
        }
    }
    if (importing) {
        HtmlImport({ importing = false }) { html ->
            importing = false
            chapter.shortcut { insertBlock(it, importedMarkdown(html)) }
        }
    }
}

@Composable
private fun AddressDialog(address: String, onClose: () -> Unit, onSave: (String) -> Unit) {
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
        text = {
            Column {
                SiteField(stringResource(R.string.editor_address), typed)
                Text(stringResource(R.string.editor_empty_removes_link), style = SiteText.small, color = Site.colours.muted)
            }
        },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}

@Composable
private fun ColourDialog(start: String, onClose: () -> Unit, onPick: (String) -> Unit) {
    val typed = rememberTextFieldState(colourValue(start)?.let(::hexOf) ?: FIRST_COLOUR)
    val value = colourValue(typed.text.toString())
    val hue = rememberSliderState(value = 0f, trackRange = 0f..HUES)
    val described = stringResource(R.string.editor_colour)

    AlertDialog(
        onDismissRequest = onClose,
        confirmButton = { SiteButton(stringResource(R.string.editor_use_this_colour), { value?.let { onPick(hexOf(it)) } }, enabled = value != null) },
        dismissButton = { SiteButton(stringResource(R.string.cancel), onClose, primary = false) },
        title = { Text(stringResource(R.string.editor_text_colour), style = SiteText.heading, color = Site.colours.ink) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Box(Modifier.size(48.dp).background(value?.let(::Color) ?: Site.colours.paper, boxShape).inkBorder(boxShape, Site.colours.ink))
                Slider(
                    state = hue,
                    onValueChange = { turned ->
                        hue.value = turned
                        typed.edit { replace(0, length, hexOf(Color.hsv(turned.coerceIn(0f, HUES), 1f, 1f).toArgb())) }
                    },
                    colors = SliderDefaults.colors(thumbColor = Site.colours.accent, activeTrackColor = Site.colours.accent, inactiveTrackColor = Site.colours.rule),
                    modifier = Modifier.semantics { contentDescription = described },
                )
                SiteField(stringResource(R.string.editor_colour_as_hex), typed)
            }
        },
        containerColor = Site.colours.paper,
        tonalElevation = 0.dp,
    )
}

@Composable
private fun HtmlImport(onClose: () -> Unit, onImport: (String) -> Unit) {
    val pasted = rememberTextFieldState()
    val html = pasted.text.toString()
    val check = remember(html) { checkImport(html) }

    FullPage(stringResource(R.string.editor_import_html), onClose, done = stringResource(R.string.cancel), scrolls = true) {
        SiteTextArea(stringResource(R.string.editor_html), pasted)
        Text(stringResource(R.string.editor_paste_html), style = SiteText.small, color = Site.colours.muted)
        if (check.unsupported.isNotEmpty()) {
            Text(stringResource(R.string.editor_tags_not_kept))
            Text(stringResource(R.string.editor_tags_lost, check.unsupported.joinToString(", ") { "<$it>" }), style = SiteText.small)
        }
        if (check.outsidePictures > 0) {
            Text(stringResource(R.string.editor_outside_pictures_heading))
            Text(textOf(outsideWords(check.outsidePictures)), style = SiteText.small)
        }
        SiteButton(stringResource(R.string.editor_import), { onImport(html) }, enabled = html.isNotBlank())
    }
}
