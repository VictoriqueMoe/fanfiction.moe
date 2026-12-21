package moe.fanfiction.app.ui

import android.content.ActivityNotFoundException
import android.content.Context
import android.widget.Toast
import androidx.browser.customtabs.CustomTabsIntent
import androidx.core.net.toUri
import moe.fanfiction.app.BuildConfig
import moe.fanfiction.app.R

fun openOnSite(context: Context, path: String) {
    try {
        CustomTabsIntent.Builder().build().launchUrl(context, "${BuildConfig.PAGES_URL}$path".toUri())
    } catch (_: ActivityNotFoundException) {
        Toast.makeText(context, context.getString(R.string.ui_no_browser), Toast.LENGTH_LONG).show()
    }
}
