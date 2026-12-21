package moe.fanfiction.app.follow

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.res.stringResource
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import javax.inject.Inject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import moe.fanfiction.app.ProblemDialog
import moe.fanfiction.app.R
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.ui.SiteToggle

data class FollowState(val following: Boolean? = null, val busy: Boolean = false, val problem: Throwable? = null)

class Following(private val scope: CoroutineScope, private val what: Followed, private val tools: FollowTools, asks: Boolean) {
    private val busy = MutableStateFlow(false)
    private val problem = MutableStateFlow<Throwable?>(null)

    val state: StateFlow<FollowState> = combine(tools.follows.following(what), busy, problem, ::FollowState)
        .stateIn(scope, SharingStarted.Eagerly, FollowState())

    init {
        if (asks) {
            scope.launch {
                tools.account.memberId.collect { member ->
                    if (member != null) {
                        tools.follows.refresh(what)
                    }
                }
            }
        }
    }

    fun learned(following: Boolean) {
        tools.follows.learned(what, following)
    }

    fun toggle() {
        val following = state.value.following ?: return

        if (busy.value) {
            return
        }

        busy.value = true
        scope.launch {
            tools.follows.change(what, !following).onFailure { problem.value = it }
            busy.value = false
        }
    }

    fun problemSeen() {
        problem.value = null
    }
}

class FollowTools @Inject constructor(val follows: FollowRepository, val account: AccountRepository) {
    fun of(scope: CoroutineScope, kind: FollowKind, id: String, asks: Boolean = true) = Following(scope, Followed(kind, id), this, asks)
}

@Composable
fun FollowButton(follow: Following, text: String = stringResource(R.string.follow_follow)) {
    val state by follow.state.collectAsStateWithLifecycle()
    (val following, val busy, val problem) = state

    if (following != null) {
        SiteToggle(if (following) stringResource(R.string.follow_following) else text, following, follow::toggle, enabled = !busy)
    }
    if (problem != null) {
        ProblemDialog(stringResource(R.string.follow_not_changed), problem, follow::problemSeen)
    }
}
