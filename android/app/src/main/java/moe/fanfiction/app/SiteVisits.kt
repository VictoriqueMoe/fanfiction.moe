package moe.fanfiction.app

import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class SiteVisits @Inject constructor() {
    private var away = false

    var returns = 0
        private set

    fun opened() {
        away = true
    }

    fun returned() {
        if (away) {
            away = false
            returns++
        }
    }
}
