package moe.fanfiction.app.account

import android.annotation.SuppressLint
import android.os.Handler
import android.os.Looper
import android.webkit.JavascriptInterface
import android.webkit.WebView
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView

private class HumanCheckBridge(
    private val onToken: (String) -> Unit,
    private val onFailed: () -> Unit,
) {
    private val main = Handler(Looper.getMainLooper())

    @JavascriptInterface
    fun token(value: String) {
        main.post { onToken(value) }
    }

    @JavascriptInterface
    fun failed() {
        main.post(onFailed)
    }
}

@SuppressLint("SetJavaScriptEnabled")
@Composable
fun HumanCheck(
    siteKey: String,
    baseUrl: String,
    onToken: (String) -> Unit,
    onFailed: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val currentOnToken by rememberUpdatedState(onToken)
    val currentOnFailed by rememberUpdatedState(onFailed)
    val theme = if (isSystemInDarkTheme()) "dark" else "light"

    AndroidView(
        modifier = modifier.fillMaxWidth().height(72.dp),
        factory = { context ->
            WebView(context).apply {
                settings.javaScriptEnabled = true
                settings.domStorageEnabled = true
                setBackgroundColor(Color.Transparent.toArgb())
                addJavascriptInterface(
                    HumanCheckBridge(
                        onToken = { currentOnToken(it) },
                        onFailed = { currentOnFailed() },
                    ),
                    "HumanCheck",
                )
                loadDataWithBaseURL(baseUrl, humanCheckPage(siteKey, theme), "text/html", "utf-8", null)
            }
        },
        onRelease = WebView::destroy,
    )
}
