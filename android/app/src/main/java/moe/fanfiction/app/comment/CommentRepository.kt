package moe.fanfiction.app.comment

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.withContext
import moe.fanfiction.app.editor.Picture
import moe.fanfiction.app.editor.PictureFiles
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.CommentApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.CommentBodyDto
import moe.fanfiction.app.net.dto.CommentDto
import moe.fanfiction.app.net.dto.LinkPreviewDto
import moe.fanfiction.app.net.dto.NewCommentDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.net.siteJson
import moe.fanfiction.app.paging.Page
import moe.fanfiction.app.story.StoryRepository
import okhttp3.MultipartBody

private const val PAYLOAD = "payload"
private const val MEDIA = "media"
private const val BAD_REQUEST = 400

data class Commented(val target: CommentTarget, val by: Int)

@Singleton
class CommentRepository @Inject constructor(
    private val api: CommentApi,
    private val calls: SiteCalls,
    private val files: PictureFiles,
    private val stories: StoryRepository,
) {
    private val _commented = MutableSharedFlow<Commented>()

    val commented: SharedFlow<Commented> = _commented

    suspend fun threads(target: CommentTarget, limit: Int, offset: Int): Result<Page<CommentDto>> =
        calls.call { api.threads(target.kind.place, target.id, limit, offset) }.map { (val comments, val total) ->
            Page(comments, total, counted = comments.count { it.parentId == null })
        }

    suspend fun post(target: CommentTarget, body: String, parentId: String?, pictures: List<Picture>): Result<String> {
        val unread = withContext(Dispatchers.IO) { pictures.firstOrNull { !files.canRead(it) } }
        if (unread != null) {
            return Result.failure(ApiError.Other(BAD_REQUEST, null, "${unread.name} could not be opened. Take it off and pick it again."))
        }

        val comment = NewCommentDto(body, parentId)
        (val kind, val id) = target

        return calls.call {
            if (pictures.isEmpty()) {
                api.post(kind.place, id, comment).id
            } else {
                val payload = MultipartBody.Part.createFormData(PAYLOAD, siteJson.encodeToString(comment))
                val media = pictures.map { MultipartBody.Part.createFormData(MEDIA, it.name, files.body(it)) }

                api.postWithPictures(kind.place, id, listOf(payload) + media).id
            }
        }.onSuccess { counted(target, 1) }
    }

    suspend fun edit(kind: CommentKind, commentId: String, body: String): Result<Unit> =
        calls.call { api.edit(kind.family, commentId, CommentBodyDto(body)) }

    suspend fun delete(target: CommentTarget, comment: CommentDto): Result<Unit> =
        calls.call { api.delete(target.kind.family, comment.id) }.onSuccess { counted(target, -sizeOf(comment)) }

    suspend fun like(kind: CommentKind, commentId: String, like: Boolean): Result<Unit> =
        calls.call { if (like) api.like(kind.family, commentId) else api.unlike(kind.family, commentId) }

    suspend fun likers(target: CommentTarget, commentId: String, limit: Int, offset: Int): Result<Page<UserDto>> =
        calls.call { api.likers(target.kind.place, target.id, commentId, limit, offset) }.map { (val likers, val total) -> Page(likers, total) }

    suspend fun linkPreview(url: String): Result<LinkPreviewDto> = calls.call { api.linkPreview(url) }

    private suspend fun counted(target: CommentTarget, by: Int) {
        (val kind, val id, val storyId) = target

        when (kind) {
            CommentKind.Story -> stories.commented(id, null, by)
            CommentKind.Chapter -> stories.commented(storyId, id, by)
            else -> Unit
        }
        _commented.emit(Commented(target, by))
    }
}
