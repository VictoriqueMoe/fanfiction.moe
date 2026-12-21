package moe.fanfiction.app.follow

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.update
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.CurrentAccount
import moe.fanfiction.app.net.FollowApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.shelf.ShelfChanges
import moe.fanfiction.app.shelf.ShelfPart

enum class FollowKind(val path: String) {
    Story("fanfic"),
    Fandom("fandom"),
    Universe("universe"),
    Character("character"),
    Pairing("pairing"),
    Series("series"),
    Member("user"),
}

data class Followed(val kind: FollowKind, val id: String)

private data class Choice(val memberId: String, val what: Followed)

@Singleton
class FollowRepository @Inject constructor(
    private val api: FollowApi,
    private val calls: SiteCalls,
    private val current: CurrentAccount,
    private val shelf: ShelfChanges,
) {
    private val known = MutableStateFlow<Map<Choice, Boolean>>(emptyMap())

    fun following(what: Followed): Flow<Boolean?> = combine(known, current.reader) { choices, reader ->
        (reader as? Account.Member)?.let { choices[Choice(it.user.id, what)] }
    }.distinctUntilChanged()

    fun learned(what: Followed, following: Boolean) {
        val member = current.reader.value as? Account.Member ?: return

        known.update { it + (Choice(member.user.id, what) to following) }
    }

    suspend fun refresh(what: Followed): Result<Boolean> =
        calls.call { api.following(what.kind.path, what.id).subscribed }.onSuccess { learned(what, it) }

    suspend fun change(what: Followed, follow: Boolean): Result<Unit> =
        calls.call { if (follow) api.follow(what.kind.path, what.id) else api.unfollow(what.kind.path, what.id) }
            .onSuccess {
                learned(what, follow)
                shelf.changed(ShelfPart.Following)
            }
}
