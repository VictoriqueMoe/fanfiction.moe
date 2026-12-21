package moe.fanfiction.app.browse

import java.time.LocalDate
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.flow
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.ReaderLanguages

data class Audience(
    val memberId: String? = null,
    val rating: String = GENERAL_TO_TEEN,
    val languages: List<String> = emptyList(),
    val hideMature: Boolean = false,
)

fun audienceOf(reader: Account, chosenLanguages: List<String>, today: LocalDate): Audience {
    val member = (reader as? Account.Member)?.user

    return Audience(
        memberId = member?.id,
        rating = defaultRating(reader, today),
        languages = if (member == null) chosenLanguages else member.private?.storyLanguages.orEmpty(),
        hideMature = member?.private?.hideMature == true,
    )
}

@Singleton
class Audiences @Inject constructor(account: AccountRepository, languages: ReaderLanguages) {
    val current: Flow<Audience> = flow {
        account.known()
        emitAll(combine(account.reader, languages.chosen) { reader, chosen -> audienceOf(reader, chosen, LocalDate.now()) })
    }.distinctUntilChanged()
}
