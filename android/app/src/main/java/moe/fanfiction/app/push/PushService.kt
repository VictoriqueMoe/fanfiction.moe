package moe.fanfiction.app.push

import android.annotation.SuppressLint
import android.content.Context
import android.os.Build
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ProcessLifecycleOwner
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.OutOfQuotaPolicy
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import androidx.work.workDataOf
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import dagger.hilt.EntryPoint
import dagger.hilt.InstallIn
import dagger.hilt.android.AndroidEntryPoint
import dagger.hilt.android.EntryPointAccessors
import dagger.hilt.components.SingletonComponent
import javax.inject.Inject
import kotlinx.coroutines.runBlocking
import moe.fanfiction.app.net.ApiError
import moe.fanfiction.app.net.NotificationApi
import moe.fanfiction.app.net.SiteCalls

private const val TYPE = "type"
private const val ID = "id"
private const val COUNT = "count"

@SuppressLint("MissingFirebaseInstanceTokenRefresh")
@AndroidEntryPoint
class PushService : FirebaseMessagingService() {
    @Inject
    lateinit var notifications: PushNotifications

    @Inject
    lateinit var registration: PushRegistration

    override fun onMessageReceived(message: RemoteMessage) {
        val push = pushOf(message.data) ?: return

        if (ProcessLifecycleOwner.get().lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) {
            return
        }

        notifications.showShort(push)

        val fetch = OneTimeWorkRequestBuilder<FetchNotificationWorker>()
            .setInputData(workDataOf(TYPE to push.type, ID to push.id, COUNT to push.count))
            .setConstraints(Constraints(requiredNetworkType = NetworkType.CONNECTED))

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            fetch.setExpedited(OutOfQuotaPolicy.RUN_AS_NON_EXPEDITED_WORK_REQUEST)
        }

        WorkManager.getInstance(this).enqueueUniqueWork("notification:${push.id}", ExistingWorkPolicy.REPLACE, fetch.build())
    }

    override fun onRegistered(installationId: String) {
        runBlocking { registration.send(installationId) }
    }
}

class FetchNotificationWorker(context: Context, parameters: WorkerParameters) : CoroutineWorker(context, parameters) {
    @EntryPoint
    @InstallIn(SingletonComponent::class)
    interface Tools {
        fun api(): NotificationApi

        fun calls(): SiteCalls

        fun notifications(): PushNotifications
    }

    override suspend fun doWork(): Result {
        val tools = EntryPointAccessors.fromApplication<Tools>(applicationContext)
        val push = Push(inputData.getString(TYPE).orEmpty(), inputData.getLong(ID, 0), inputData.getInt(COUNT, 1))

        return tools.calls().call { tools.api().notification(push.id) }.fold(
            onSuccess = {
                tools.notifications().showFull(push, it)
                Result.success()
            },
            onFailure = { if (it is ApiError.Offline) Result.retry() else Result.failure() },
        )
    }
}
