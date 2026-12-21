package moe.fanfiction.app.settings

import android.content.Context
import androidx.core.content.edit
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.browse.StorySort

@Singleton
class ListChoices @Inject constructor(@ApplicationContext context: Context) {
    private val preferences = context.getSharedPreferences("lists", Context.MODE_PRIVATE)

    fun sortOf(list: String, usual: StorySort, allowed: List<String>): StorySort {
        val by = preferences.getString("$list.sort", null)?.takeIf { it in allowed } ?: return usual

        return StorySort(by, preferences.getBoolean("$list.ascending", false))
    }

    fun remember(list: String, sort: StorySort) {
        preferences.edit {
            putString("$list.sort", sort.by)
            putBoolean("$list.ascending", sort.ascending)
        }
    }
}
