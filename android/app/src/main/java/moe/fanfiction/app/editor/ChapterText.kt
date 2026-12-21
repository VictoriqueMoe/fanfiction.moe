package moe.fanfiction.app.editor

import android.net.Uri
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.text.TextRange
import moe.fanfiction.app.R
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.words

const val RICH = "rich"
const val MARKDOWN = "markdown"

data class Waiting(val style: LineStyle, val nth: Int)

@Stable
class ChapterText(
    start: String,
    mode: String,
    private val largest: () -> Long,
    private val describe: (Uri) -> Picture,
    private val upload: suspend (Picture) -> Result<String>,
) {
    private var seededHtml = start
    private var seededMarkdown = if (mode == MARKDOWN) chapterMarkdown(start) else ""

    var mode by mutableStateOf(if (mode == MARKDOWN) MARKDOWN else RICH)
        private set
    var rich by mutableStateOf(EditorState(start, rich = true))
        private set
    var uploading by mutableStateOf(false)
        private set
    var problem by mutableStateOf<Words?>(null)
        private set
    var replacing by mutableStateOf<Waiting?>(null)

    val markdown = TextFieldState(seededMarkdown)
    val losesShape = changesShape(start, rich = true)

    val html: String
        get() = when {
            mode != MARKDOWN -> rich.html
            markdown.text.contentEquals(seededMarkdown) -> seededHtml
            else -> chapterHtml(markdown.text.toString())
        }

    val draft: Draft
        get() = if (mode == MARKDOWN) draftOf(html, rich = true) else rich.draft

    val stamp: Any
        get() = if (mode == MARKDOWN) markdown.text else rich.draft

    val waiting: List<Waiting>
        get() {
            val styles = if (mode == MARKDOWN) waitingIn(markdown.text) else rich.draft.pictures().map { it.second }.filter { it.block == Block.Waiting }

            return styles.mapIndexed { index, style -> Waiting(style, styles.take(index).count { it == style }) }
        }

    private fun Draft.lineOf(waiting: Waiting): Int? =
        pictures().filter { it.second == waiting.style }.getOrNull(waiting.nth)?.first

    fun leaveOut(waiting: Waiting) {
        write { lineOf(waiting)?.let(::withoutLine) ?: this }
    }

    fun switchTo(next: String) {
        if (next == mode) {
            return
        }

        if (next == MARKDOWN) {
            seededHtml = rich.html
            seededMarkdown = chapterMarkdown(seededHtml)
            markdown.setTextAndPlaceCursorAtEnd(seededMarkdown)
        } else {
            rich = EditorState(html, rich = true)
        }

        mode = next
    }

    fun write(edit: Draft.() -> Draft) {
        if (mode == MARKDOWN) {
            markdown.setTextAndPlaceCursorAtEnd(draftOf(html, rich = true).edit().toMarkdown())
        } else {
            rich.change(edit)
        }
    }

    fun shortcut(change: (TextEdit) -> TextEdit) {
        markdown.edit {
            (val text, val start, val end) = change(TextEdit(asCharSequence().toString(), selection.min, selection.max))

            replace(0, length, text)
            selection = TextRange(start, end)
        }
    }

    suspend fun addPicture(address: Uri) {
        val target = replacing

        replacing = null
        if (uploading) {
            problem = words(R.string.editor_still_uploading)
            return
        }

        (val pictures, val refusals) = fitting(emptyList(), listOf(describe(address)), most = 1, largest = largest().takeIf { it > 0 } ?: Long.MAX_VALUE)
        val picture = pictures.firstOrNull()

        if (picture == null) {
            problem = refusals.firstOrNull()
            return
        }

        uploading = true
        problem = null

        try {
            upload(picture)
                .onSuccess { url -> placed(url, target) }
                .onFailure { failed -> problem = formProblem(failed, words(R.string.editor_picture_not_uploaded)) }
        } finally {
            uploading = false
        }
    }

    private fun placed(url: String, target: Waiting?) {
        val line = target?.let { draft.lineOf(it) }

        when {
            line != null && target != null -> write { withPicture(line, target.style.copy(block = Block.Picture, address = url)) }
            mode == MARKDOWN -> shortcut { insertBlock(it, "![]($url)") }
            else -> rich.change { insert(LineStyle(Block.Picture, address = url)) }
        }
    }
}
