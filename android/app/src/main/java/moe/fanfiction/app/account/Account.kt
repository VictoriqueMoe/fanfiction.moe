package moe.fanfiction.app.account

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import moe.fanfiction.app.net.dto.UserDto

sealed interface Account {
    data object Unknown : Account

    data object Guest : Account

    data class Member(val user: UserDto) : Account
}

@Singleton
class CurrentAccount @Inject constructor() {
    val reader = MutableStateFlow<Account>(Account.Unknown)
}
