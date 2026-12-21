package moe.fanfiction.app.push

import android.Manifest
import android.content.Context
import android.os.Build
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.platform.LocalContext
import androidx.core.content.edit
import com.google.firebase.FirebaseApp

private const val ASKED = "asked"

@Composable
fun AskForNotifications(onAnswered: () -> Unit) {
    val context = LocalContext.current
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { onAnswered() }

    LaunchedEffect(Unit) {
        if (FirebaseApp.getApps(context).isEmpty()) {
            return@LaunchedEffect
        }

        val preferences = context.getSharedPreferences("notifications", Context.MODE_PRIVATE)

        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU || preferences.getBoolean(ASKED, false)) {
            onAnswered()
            return@LaunchedEffect
        }

        preferences.edit { putBoolean(ASKED, true) }
        ask.launch(Manifest.permission.POST_NOTIFICATIONS)
    }
}
