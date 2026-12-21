package moe.fanfiction.app.write

import android.net.Uri
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import moe.fanfiction.app.R
import moe.fanfiction.app.account.formProblem
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.FandomKindDto
import moe.fanfiction.app.net.dto.ImportResultDto
import moe.fanfiction.app.net.dto.NewFandomDto
import moe.fanfiction.app.net.dto.NewUniverseNameDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words
import okhttp3.MediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody
import okio.Buffer
import okio.BufferedSink
import okio.ForwardingSink
import okio.buffer

val importKinds = listOf(
    kindChoices[0],
    Hinted(ORIGINAL, R.string.write_kind_original, R.string.write_import_original_hint),
    Hinted(NO_FANDOM, R.string.write_kind_none, R.string.write_import_none_hint),
)

val importTypes = arrayOf(
    "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    "application/vnd.oasis.opendocument.text",
    "application/epub+zip",
    "application/zip",
    "application/octet-stream",
    "text/plain",
    "text/markdown",
    "text/html",
)

val reads = listOf(
    R.string.write_reads_word to R.string.write_reads_word_what,
    R.string.write_reads_text to R.string.write_reads_text_what,
    R.string.write_reads_ao3 to R.string.write_reads_ao3_what,
    R.string.write_reads_epub to R.string.write_reads_epub_what,
    R.string.write_reads_backup to R.string.write_reads_backup_what,
)

data class ImportState(
    val file: Picture? = null,
    val form: StoryForm = StoryForm(),
    val kinds: List<FandomKindDto> = emptyList(),
    val universes: List<FandomDto> = emptyList(),
    val busy: Boolean = false,
    val sent: Long = 0,
    val problem: Words? = null,
    val result: ImportResultDto? = null,
)

class CountedBody(private val inner: RequestBody, private val onSent: (Long) -> Unit) : RequestBody() {
    override fun contentType(): MediaType? = inner.contentType()

    override fun contentLength(): Long = inner.contentLength()

    override fun writeTo(sink: BufferedSink) {
        var sent = 0L
        val counting = object : ForwardingSink(sink) {
            override fun write(source: Buffer, byteCount: Long) {
                super.write(source, byteCount)
                sent += byteCount
                onSent(sent)
            }
        }.buffer()

        inner.writeTo(counting)
        counting.flush()
    }
}

fun importParts(form: StoryForm, file: MultipartBody.Part): List<MultipartBody.Part> {
    val fresh = if (form.kind == FAN) form.categories.filter(::isNewFandom) else emptyList()
    val newFandoms = fresh.map { (val name, val mediaType, val differentWork) -> NewFandomDto(name, mediaType.orEmpty(), differentWork) }
    val startsUniverse = form.kind == ORIGINAL && form.universe?.id == NEW_UNIVERSE

    return listOfNotNull(
        file,
        MultipartBody.Part.createFormData("category_ids", existingCategoryIds(form).joinToString(",")),
        MultipartBody.Part.createFormData("new_fandoms", siteJson.encodeToString(newFandoms)).takeIf { newFandoms.isNotEmpty() },
        MultipartBody.Part.createFormData("new_universe", siteJson.encodeToString(NewUniverseNameDto(form.universe?.name.orEmpty().trim()))).takeIf { startsUniverse },
        MultipartBody.Part.createFormData("no_fandom", "true").takeIf { form.kind == NO_FANDOM },
    )
}

fun canImport(state: ImportState): Boolean = state.file != null && !state.busy && (state.form.kind != ORIGINAL || state.form.universe != null)

fun importHeading(result: ImportResultDto): Words =
    if (result.stories.isEmpty()) words(R.string.write_nothing_imported) else pluralWords(R.plurals.write_drafts_ready, result.stories.size)

fun progress(sent: Long, size: Long): Float = if (size <= 0) 0f else (sent.toFloat() / size).coerceIn(0f, 1f)

@HiltViewModel
class ImportViewModel @Inject constructor(private val write: WriteRepository, private val pictures: PictureFiles) : ViewModel() {
    private val _state = MutableStateFlow(ImportState())

    val state: StateFlow<ImportState> = _state

    init {
        viewModelScope.launch {
            val kinds = write.kinds().getOrDefault(emptyList())
            val universes = write.universes().getOrDefault(emptyList())

            _state.update { it.copy(kinds = kinds, universes = universes) }
        }
    }

    fun pick(address: Uri) {
        val file = pictures.describe(address)

        _state.update { it.copy(file = file, problem = null, result = null) }
    }

    fun change(edit: StoryForm.() -> StoryForm) {
        _state.update { it.copy(form = it.form.edit()) }
    }

    fun send() {
        val now = _state.value
        val file = now.file ?: return

        if (!canImport(now)) {
            return
        }

        _state.update { it.copy(busy = true, sent = 0, problem = null, result = null) }

        viewModelScope.launch {
            val body = CountedBody(pictures.body(file)) { sent -> _state.update { it.copy(sent = sent) } }
            val answer = write.importStories(importParts(now.form, MultipartBody.Part.createFormData("file", file.name, body)))

            _state.update {
                it.copy(
                    busy = false,
                    result = answer.getOrNull(),
                    problem = answer.exceptionOrNull()?.let { failed -> formProblem(failed, words(R.string.write_file_not_imported)) },
                    file = if (answer.isSuccess) null else it.file,
                )
            }
        }
    }
}
