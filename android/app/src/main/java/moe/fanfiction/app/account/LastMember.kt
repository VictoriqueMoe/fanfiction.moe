package moe.fanfiction.app.account

import android.content.Context
import androidx.core.content.edit
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.siteJson

private const val MEMBER = "last_member"
private const val SETTINGS = "last_member_settings"

@Singleton
class LastMember @Inject constructor(@ApplicationContext context: Context, private val current: CurrentAccount) {
    private val preferences = context.getSharedPreferences("reader", Context.MODE_PRIVATE)

    fun id(): String? = when (val now = current.reader.value) {
        is Account.Member -> now.user.id
        Account.Guest -> null
        Account.Unknown -> preferences.getString(MEMBER, null)
    }

    fun settings(): SettingsDto? = try {
        preferences.getString(SETTINGS, null)?.let { siteJson.decodeFromString<SettingsDto>(it) }
    } catch (_: SerializationException) {
        null
    }

    fun choose(settings: SettingsDto) {
        preferences.edit { putString(SETTINGS, siteJson.encodeToString(settings)) }
    }

    fun keep(account: Account) {
        when (account) {
            is Account.Member -> preferences.edit {
                putString(MEMBER, account.user.id)
                putString(SETTINGS, siteJson.encodeToString(account.user.private?.settings ?: SettingsDto()))
            }
            Account.Guest -> preferences.edit {
                remove(MEMBER)
                remove(SETTINGS)
            }
            Account.Unknown -> Unit
        }
    }
}
