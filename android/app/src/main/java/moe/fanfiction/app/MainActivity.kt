package moe.fanfiction.app

import android.content.Context
import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import dagger.hilt.android.AndroidEntryPoint
import kotlinx.coroutines.launch
import moe.fanfiction.app.push.OPEN_NOTIFICATION
import moe.fanfiction.app.push.OPEN_PATH
import moe.fanfiction.app.ui.SiteTheme
import moe.fanfiction.app.ui.inSiteLanguage

@AndroidEntryPoint
class MainActivity : ComponentActivity() {
    private val model: MainViewModel by viewModels()

    override fun attachBaseContext(newBase: Context) {
        super.attachBaseContext(newBase.inSiteLanguage())
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        if (savedInstanceState == null) {
            openTapped(intent)
        }

        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) { model.stayLive() }
        }

        setContent {
            val scheme by model.colourScheme.collectAsStateWithLifecycle()
            val dark = when (scheme) {
                "light" -> false
                "dark" -> true
                else -> isSystemInDarkTheme()
            }

            LaunchedEffect(dark) {
                val clear = Color.Transparent.toArgb()
                enableEdgeToEdge(
                    statusBarStyle = SystemBarStyle.auto(clear, clear) { dark },
                    navigationBarStyle = SystemBarStyle.auto(clear, clear) { dark },
                )
            }

            SiteTheme(dark) {
                AppNavigation(model)
            }
        }
    }

    override fun onRestart() {
        super.onRestart()
        model.visits.returned()
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        openTapped(intent)
    }

    private fun openTapped(intent: Intent) {
        val link = intent.data?.takeIf { intent.action == Intent.ACTION_VIEW }

        if (link != null) {
            model.linkOpened(pathOf(link.path, link.encodedQuery, link.encodedFragment))
            return
        }

        val path = intent.getStringExtra(OPEN_PATH) ?: return

        model.notificationTapped(path, intent.getLongExtra(OPEN_NOTIFICATION, 0))
    }
}
