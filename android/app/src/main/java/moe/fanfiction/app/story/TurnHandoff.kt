package moe.fanfiction.app.story

import androidx.compose.ui.graphics.ImageBitmap
import javax.inject.Inject
import javax.inject.Singleton

data class Entrance(val storyId: String, val number: Int, val page: ImageBitmap, val forward: Boolean)

@Singleton
class TurnHandoff @Inject constructor() {
    private var waiting: Entrance? = null

    fun leave(entrance: Entrance) {
        waiting = entrance
    }

    fun take(storyId: String, number: Int): Entrance? {
        val entrance = waiting
        waiting = null

        return entrance?.takeIf { (val story = storyId, val chapter = number) -> story == storyId && chapter == number }
    }
}
