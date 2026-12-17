package moe.fanfiction.app.settings

import android.content.Context
import androidx.core.content.edit
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.serialization.SerializationException
import moe.fanfiction.app.net.dto.SettingsDto
import moe.fanfiction.app.net.siteJson

private const val SETTINGS = "settings"

@Singleton
class DeviceSettings @Inject constructor(@ApplicationContext context: Context) {
    private val preferences = context.getSharedPreferences("reader", Context.MODE_PRIVATE)
    private val _saved = MutableStateFlow(read())

    val saved: StateFlow<SettingsDto> = _saved

    fun save(settings: SettingsDto) {
        preferences.edit { putString(SETTINGS, siteJson.encodeToString(settings)) }
        _saved.value = settings
    }

    private fun read(): SettingsDto = try {
        siteJson.decodeFromString(preferences.getString(SETTINGS, null) ?: "{}")
    } catch (_: SerializationException) {
        SettingsDto()
    }
}
