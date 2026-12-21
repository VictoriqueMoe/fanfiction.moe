package moe.fanfiction.app.suggestion

import androidx.annotation.StringRes
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import moe.fanfiction.app.R
import moe.fanfiction.app.comment.CommentKind
import moe.fanfiction.app.comment.Commented
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.SuggestionApi
import moe.fanfiction.app.net.dto.SuggestionBodyDto
import moe.fanfiction.app.net.dto.SuggestionDto
import moe.fanfiction.app.net.dto.SuggestionStatusDto
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

const val MARK_SUGGESTIONS = "manage_settings"

enum class SuggestionFilter(val status: String, @StringRes val label: Int, @StringRes val empty: Int) {
    Open("open", R.string.suggestion_filter_open, R.string.suggestion_none_open),
    Done("done", R.string.suggestion_filter_done, R.string.suggestion_none_here),
    Archived("archived", R.string.suggestion_filter_archived, R.string.suggestion_none_here),
    All("all", R.string.suggestion_filter_all, R.string.suggestion_none_here),
}

enum class SuggestionMark(val status: String, @StringRes val button: Int, @StringRes val question: Int, @StringRes val yes: Int) {
    Done("done", R.string.suggestion_mark_done, R.string.suggestion_mark_done_question, R.string.suggestion_mark_done),
    Archived("archived", R.string.suggestion_archive, R.string.suggestion_archive_question, R.string.suggestion_archive),
}

fun sentLine(suggestion: SuggestionDto): Words {
    (val author, val editedAt, val createdAt) = suggestion

    return if (editedAt.isEmpty()) {
        words(R.string.suggestion_sent_by, writerName(author), shortDay(createdAt))
    } else {
        words(R.string.suggestion_sent_by_edited, writerName(author), shortDay(createdAt), shortDay(editedAt))
    }
}

fun commentsWord(count: Int): Words = if (count == 0) words(R.string.suggestion_open_to_comment) else pluralWords(R.plurals.comments, count)

fun marksFor(status: String): List<SuggestionMark> = SuggestionMark.entries.filter { it.status != status }

fun afterChange(rows: List<SuggestionDto>, changed: SuggestionDto, filter: SuggestionFilter): List<SuggestionDto> =
    if (filter != SuggestionFilter.All && changed.status != filter.status) {
        rows.filterNot { it.id == changed.id }
    } else {
        rows.map { if (it.id == changed.id) changed else it }
    }

fun withComments(suggestion: SuggestionDto, change: Commented): SuggestionDto {
    (val target, val by) = change

    return if (target.kind == CommentKind.Suggestion && target.id == suggestion.id) {
        suggestion.copy(commentCount = maxOf(0, suggestion.commentCount + by))
    } else {
        suggestion
    }
}

@Singleton
class SuggestionRepository @Inject constructor(private val api: SuggestionApi, private val calls: SiteCalls) {
    private val _changed = MutableSharedFlow<SuggestionDto>()
    private val _sent = MutableSharedFlow<Unit>()

    val changed: SharedFlow<SuggestionDto> = _changed
    val sent: SharedFlow<Unit> = _sent

    suspend fun list(filter: SuggestionFilter, limit: Int, offset: Int): Result<Page<SuggestionDto>> =
        calls.call { api.list(filter.status, limit, offset) }.map { (val suggestions, val total) -> Page(suggestions, total) }

    suspend fun one(id: String): Result<SuggestionDto> = calls.call { api.one(id) }

    suspend fun send(html: String): Result<Unit> = calls.call { api.send(SuggestionBodyDto(html)) }.map { _sent.emit(Unit) }

    suspend fun edit(id: String, html: String): Result<SuggestionDto> =
        calls.call { api.edit(id, SuggestionBodyDto(html)) }.mapCatching { one(id).getOrThrow() }.onSuccess { _changed.emit(it) }

    suspend fun mark(id: String, mark: SuggestionMark): Result<SuggestionDto> =
        calls.call { api.mark(id, SuggestionStatusDto(mark.status)) }.mapCatching { one(id).getOrThrow() }.onSuccess { _changed.emit(it) }
}
