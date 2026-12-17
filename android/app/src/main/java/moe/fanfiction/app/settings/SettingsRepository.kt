package moe.fanfiction.app.settings

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import moe.fanfiction.app.account.CurrentReader
import moe.fanfiction.app.account.Reader
import moe.fanfiction.app.net.AccountApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.PrivateDto
import moe.fanfiction.app.net.dto.SettingsDto

const val FULL_CARDS = "cards"
const val SHORT_CARDS = "list"

fun SettingsDto.orElse(other: SettingsDto) = SettingsDto(
    colourScheme = colourScheme.ifEmpty { other.colourScheme },
    readerTypeface = readerTypeface.ifEmpty { other.readerTypeface },
    readerSize = readerSize.ifEmpty { other.readerSize },
    readerMeasure = readerMeasure.ifEmpty { other.readerMeasure },
    readerLeading = readerLeading.ifEmpty { other.readerLeading },
    readerLayout = readerLayout.ifEmpty { other.readerLayout },
    listView = listView.ifEmpty { other.listView },
)

@Singleton
class SettingsRepository @Inject constructor(
    private val device: DeviceSettings,
    private val api: AccountApi,
    private val calls: SiteCalls,
    private val current: CurrentReader,
) {
    val settings: Flow<SettingsDto> = combine(current.reader, device.saved) { reader, saved ->
        ((reader as? Reader.Member)?.user?.private?.settings ?: SettingsDto()).orElse(saved)
    }.distinctUntilChanged()

    suspend fun change(changed: SettingsDto): Result<Unit> {
        device.save(changed.orElse(device.saved.value))

        val before = current.reader.value as? Reader.Member ?: return Result.success(Unit)
        val private = before.user.private ?: PrivateDto()
        current.reader.value = Reader.Member(before.user.copy(private = private.copy(settings = changed.orElse(private.settings))))

        return calls.call { api.saveSettings(changed) }
    }
}
