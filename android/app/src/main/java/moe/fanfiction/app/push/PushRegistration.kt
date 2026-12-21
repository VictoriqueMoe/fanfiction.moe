package moe.fanfiction.app.push

import android.content.Context
import android.util.Log
import com.google.firebase.FirebaseApp
import com.google.firebase.installations.FirebaseInstallations
import com.google.firebase.messaging.FirebaseMessaging
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.tasks.await
import moe.fanfiction.app.account.Account
import moe.fanfiction.app.account.AccountRepository
import moe.fanfiction.app.net.NotificationApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.PhoneDto

private const val LOG_TAG = "Push"

@Singleton
class PushRegistration @Inject constructor(
    @ApplicationContext private val context: Context,
    private val account: AccountRepository,
    private val api: NotificationApi,
    private val calls: SiteCalls,
    private val notifications: PushNotifications,
) {
    private fun configured(): Boolean = FirebaseApp.getApps(context).isNotEmpty()

    suspend fun register() {
        if (!configured() || !notifications.allowed() || account.reader.value !is Account.Member) {
            return
        }

        try {
            FirebaseMessaging.getInstance().register().await()
            send(FirebaseInstallations.getInstance().id.await())
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            Log.w(LOG_TAG, "this phone could not be registered for notifications", e)
        }
    }

    suspend fun send(installationId: String) {
        if (account.reader.value !is Account.Member) {
            return
        }

        calls.call { api.registerPhone(PhoneDto(installationId)) }
            .onFailure { Log.w(LOG_TAG, "the site did not save this phone for notifications", it) }
    }

    suspend fun forget() {
        notifications.clear()

        if (!configured()) {
            return
        }

        try {
            FirebaseMessaging.getInstance().unregister().await()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            Log.w(LOG_TAG, "this phone could not be unregistered, the site stops notifying it when the login ends", e)
        }
    }
}
