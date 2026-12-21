package moe.fanfiction.app.shelf

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.update

enum class ShelfPart {
    Bookmarks,
    Reading,
    Following,
    Series,
}

@Singleton
class ShelfChanges @Inject constructor() {
    private val versions = MutableStateFlow<Map<ShelfPart, Int>>(emptyMap())

    fun version(part: ShelfPart): Int = versions.value[part] ?: 0

    fun changed(part: ShelfPart) {
        versions.update { it + (part to (it[part] ?: 0) + 1) }
    }
}
