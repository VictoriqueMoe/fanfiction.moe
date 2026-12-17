package moe.fanfiction.app.net

import android.content.Context
import androidx.core.content.edit
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

private const val CHOSEN = "story_languages"

@Singleton
class ReaderLanguages @Inject constructor(@ApplicationContext context: Context) {
    private val preferences = context.getSharedPreferences("reader", Context.MODE_PRIVATE)
    private val _chosen = MutableStateFlow(
        preferences.getString(CHOSEN, "").orEmpty().split(",").filter { it.isNotEmpty() },
    )

    val chosen: StateFlow<List<String>> = _chosen

    fun choose(codes: List<String>) {
        preferences.edit { putString(CHOSEN, codes.joinToString(",")) }
        _chosen.value = codes
    }
}
