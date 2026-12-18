package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class LoginDto(
    val username: String,
    val password: String,
    val remember: Boolean = true,
    @SerialName("turnstile_token") val turnstileToken: String? = null,
)

@Serializable
data class LoginAnswerDto(
    @SerialName("two_factor_required") val twoFactorRequired: Boolean = false,
)

@Serializable
data class TwoFactorCodeDto(
    val code: String,
    @SerialName("trust_device") val trustDevice: Boolean,
)

@Serializable
data class UserDto(
    val id: String = "",
    val username: String = "",
    @SerialName("display_name") val displayName: String = "",
    @SerialName("avatar_url") val avatarUrl: String? = null,
    val locked: Boolean = false,
    @SerialName("lock_reason") val lockReason: String = "",
    val private: PrivateDto? = null,
)

@Serializable
data class PrivateDto(
    @SerialName("email_verified") val emailVerified: Boolean = false,
    val dob: String = "",
    @SerialName("hide_mature") val hideMature: Boolean = false,
    @SerialName("default_language") val defaultLanguage: String = "",
    @SerialName("story_languages") val storyLanguages: List<String> = emptyList(),
    @SerialName("default_profile_tab") val defaultProfileTab: String = "",
    val settings: SettingsDto = SettingsDto(),
)

@Serializable
data class SettingsDto(
    @SerialName("colour_scheme") val colourScheme: String = "",
    @SerialName("reader_typeface") val readerTypeface: String = "",
    @SerialName("reader_size") val readerSize: String = "",
    @SerialName("reader_measure") val readerMeasure: String = "",
    @SerialName("reader_leading") val readerLeading: String = "",
    @SerialName("reader_layout") val readerLayout: String = "",
    @SerialName("list_view") val listView: String = "",
)
