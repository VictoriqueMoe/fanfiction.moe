package moe.fanfiction.app.story

import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import moe.fanfiction.app.account.Reader

@Singleton
class AdultAnswer @Inject constructor() {
    private val _given = MutableStateFlow(false)

    val given: StateFlow<Boolean> = _given

    fun give() {
        _given.value = true
    }
}

fun asksForAdult(rating: String, reader: Reader, answered: Boolean): Boolean =
    reader !is Reader.Member && !answered && (rating == "mature" || rating == "explicit")
