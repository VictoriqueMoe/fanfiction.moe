package moe.fanfiction.app.push

import android.Manifest
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import androidx.core.app.NotificationChannelCompat
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.Destination
import moe.fanfiction.app.MainActivity
import moe.fanfiction.app.R
import moe.fanfiction.app.inbox.notificationDestination
import moe.fanfiction.app.inbox.notificationDetail
import moe.fanfiction.app.inbox.notificationSentence
import moe.fanfiction.app.net.dto.NotificationDto
import moe.fanfiction.app.ui.textOf

const val OPEN_PATH = "moe.fanfiction.app.OPEN_PATH"
const val OPEN_NOTIFICATION = "moe.fanfiction.app.OPEN_NOTIFICATION"

private const val NOTIFICATION_ID = 1

fun tagOf(notification: NotificationDto): String =
    if (notification.type == "chat_message") "room:${notification.referenceId}" else "notification:${notification.id}"

@Singleton
class PushNotifications @Inject constructor(@ApplicationContext private val context: Context) {
    private val manager = NotificationManagerCompat.from(context)

    fun allowed(): Boolean =
        Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
            ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

    fun createChannels() {
        manager.createNotificationChannelsCompat(
            PushChannel.entries.map { channel ->
                NotificationChannelCompat.Builder(channel.id, NotificationManagerCompat.IMPORTANCE_HIGH).setName(context.getString(channel.title)).build()
            },
        )
    }

    fun showShort(push: Push) {
        show("notification:${push.id}", channelOf(push.type), context.resources.textOf(shortSentence(push)), "", Destination.Inbox.path, push.id, alert = true)
    }

    fun showFull(push: Push, notification: NotificationDto) {
        val tag = tagOf(notification)

        if (tag != "notification:${push.id}" || notification.read) {
            manager.cancel("notification:${push.id}", NOTIFICATION_ID)
        }

        if (notification.read) {
            return
        }

        show(
            tag = tag,
            channel = channelOf(push.type),
            title = context.resources.textOf(notificationSentence(notification)),
            text = context.resources.textOf(notificationDetail(notification)),
            path = notificationDestination(notification).path,
            id = notification.id,
            alert = false,
        )
    }

    fun clear() {
        manager.cancelAll()
    }

    @Suppress("MissingPermission")
    private fun show(tag: String, channel: PushChannel, title: String, text: String, path: String, id: Long, alert: Boolean) {
        if (!allowed()) {
            return
        }

        val open = Intent(context, MainActivity::class.java)
            .setFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP)
            .putExtra(OPEN_PATH, path)
            .putExtra(OPEN_NOTIFICATION, id)
        val tap = PendingIntent.getActivity(
            context,
            tag.hashCode(),
            open,
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        val notification = NotificationCompat.Builder(context, channel.id)
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(ContextCompat.getColor(context, R.color.accent))
            .setContentTitle(title)
            .setContentText(text)
            .setStyle(NotificationCompat.BigTextStyle().bigText(text).setBigContentTitle(title))
            .setVisibility(NotificationCompat.VISIBILITY_PRIVATE)
            .setContentIntent(tap)
            .setAutoCancel(true)
            .setSilent(!alert)
            .build()

        manager.notify(tag, NOTIFICATION_ID, notification)
    }
}
