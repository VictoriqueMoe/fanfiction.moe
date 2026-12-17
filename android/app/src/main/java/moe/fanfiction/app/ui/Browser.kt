package moe.fanfiction.app.ui

import android.content.ActivityNotFoundException
import android.content.Context
import android.widget.Toast
import androidx.browser.customtabs.CustomTabsIntent
import androidx.core.net.toUri
import moe.fanfiction.app.BuildConfig

fun openOnSite(context: Context, path: String) {
    try {
        CustomTabsIntent.Builder().build().launchUrl(context, "${BuildConfig.PAGES_URL}$path".toUri())
    } catch (_: ActivityNotFoundException) {
        Toast.makeText(context, "No browser is installed to open this page.", Toast.LENGTH_LONG).show()
    }
}
