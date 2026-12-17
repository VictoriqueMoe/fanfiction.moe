package moe.fanfiction.app.account

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.net.dto.UserDto

sealed interface Reader {
    data object Unknown : Reader

    data object Guest : Reader

    data class Member(val user: UserDto) : Reader
}

@Singleton
class CurrentReader @Inject constructor() {
    val reader = MutableStateFlow<Reader>(Reader.Unknown)
}
