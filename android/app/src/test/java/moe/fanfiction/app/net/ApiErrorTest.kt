package moe.fanfiction.app.net

import moe.fanfiction.app.R
import moe.fanfiction.app.ui.words
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ApiErrorTest {
    @Test
    fun `the reading limit says when to come back`() {
        val error = apiError(429, """{"error":"you have reached today's reading limit","code":"read_limit"}""", "42")

        assertEquals(42L, (error as ApiError.ReadLimit).retryAfterSeconds)
    }

    @Test
    fun `each refusal is told apart`() {
        assertTrue(apiError(429, """{"error":"x","code":"read_challenge"}""", null) is ApiError.HumanCheckNeeded)
        assertTrue(apiError(403, """{"error":"x","code":"email_unverified"}""", null) is ApiError.EmailUnverified)
        assertTrue(apiError(403, """{"error":"your account has been banned"}""", null) is ApiError.Banned)
        assertTrue(apiError(403, """{"error":"your account is locked"}""", null) is ApiError.Locked)
        assertTrue(apiError(404, """{"error":"story not found"}""", null) is ApiError.NotFound)
        assertTrue(apiError(503, """{"error":"site is under maintenance"}""", null) is ApiError.Maintenance)
    }

    @Test
    fun `an answer that is not JSON still gives a readable error`() {
        val error = apiError(403, "Forbidden", null) as ApiError.Other

        assertEquals(403, error.status)
        assertEquals(words(R.string.net_answered_with_error, 403), unexplained(error))
    }

    @Test
    fun `the code and words of any other error are kept`() {
        val error = apiError(400, """{"error":"that code is wrong","code":"invalid_code"}""", null) as ApiError.Other

        assertEquals("invalid_code", error.code)
        assertEquals("that code is wrong", error.message)
    }
}
