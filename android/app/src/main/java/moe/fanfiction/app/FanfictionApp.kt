package moe.fanfiction.app

import android.app.Application
import android.content.Context
import coil3.ImageLoader
import coil3.PlatformContext
import coil3.SingletonImageLoader
import coil3.network.okhttp.OkHttpNetworkFetcherFactory
import dagger.hilt.android.HiltAndroidApp
import javax.inject.Inject
import moe.fanfiction.app.push.PushNotifications
import moe.fanfiction.app.ui.inSiteLanguage
import okhttp3.OkHttpClient

@HiltAndroidApp
class FanfictionApp : Application(), SingletonImageLoader.Factory {
    @Inject
    lateinit var client: OkHttpClient

    @Inject
    lateinit var notifications: PushNotifications

    override fun attachBaseContext(base: Context) {
        super.attachBaseContext(base.inSiteLanguage())
    }

    override fun onCreate() {
        super.onCreate()
        notifications.createChannels()
    }

    override fun newImageLoader(context: PlatformContext): ImageLoader =
        ImageLoader.Builder(context)
            .components { add(OkHttpNetworkFetcherFactory(callFactory = { client })) }
            .build()
}
