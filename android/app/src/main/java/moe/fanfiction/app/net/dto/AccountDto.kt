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
    val role: String = "",
    val locked: Boolean = false,
    @SerialName("lock_reason") val lockReason: String = "",
    val private: PrivateDto? = null,
)

@Serializable
data class PrivateDto(
    @SerialName("display_name_locked") val displayNameLocked: Boolean = false,
    @SerialName("email_verified") val emailVerified: Boolean = false,
    @SerialName("verify_grace_until") val verifyGraceUntil: String = "",
    @SerialName("email_notifications") val emailNotifications: Boolean = false,
    val dob: String = "",
    @SerialName("dms_from") val dmsFrom: String = "",
    @SerialName("hide_mature") val hideMature: Boolean = false,
    @SerialName("allow_kudos") val allowKudos: Boolean = true,
    @SerialName("notification_popups") val notificationPopups: Boolean = false,
    @SerialName("default_language") val defaultLanguage: String = "",
    @SerialName("story_languages") val storyLanguages: List<String> = emptyList(),
    @SerialName("default_profile_tab") val defaultProfileTab: String = "",
    val permissions: List<String> = emptyList(),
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
    @SerialName("editor_mode") val editorMode: String = "",
    @SerialName("list_view") val listView: String = "",
)

@Serializable
data class RegisterDto(
    val username: String,
    val password: String,
    val email: String,
    @SerialName("display_name") val displayName: String = "",
    val remember: Boolean = true,
    @SerialName("invite_code") val inviteCode: String? = null,
    @SerialName("turnstile_token") val turnstileToken: String? = null,
)

@Serializable
data class ForgotPasswordDto(val username: String, @SerialName("turnstile_token") val turnstileToken: String? = null)

@Serializable
data class ResetPasswordDto(val token: String, @SerialName("new_password") val newPassword: String)

@Serializable
data class TokenDto(val token: String)

@Serializable
data class SetEmailDto(val email: String, val password: String)

@Serializable
data class ChangePasswordDto(@SerialName("old_password") val oldPassword: String, @SerialName("new_password") val newPassword: String)

@Serializable
data class PasswordDto(val password: String)

@Serializable
data class ProfileSaveDto(
    @SerialName("display_name") val displayName: String,
    val bio: String,
    @SerialName("banner_position") val bannerPosition: Float,
    val gender: String,
    @SerialName("pronoun_subject") val pronounSubject: String,
    @SerialName("pronoun_possessive") val pronounPossessive: String,
    @SerialName("social_twitter") val socialTwitter: String,
    @SerialName("social_discord") val socialDiscord: String,
    @SerialName("social_tumblr") val socialTumblr: String,
    @SerialName("social_github") val socialGithub: String,
    @SerialName("social_bluesky") val socialBluesky: String,
    @SerialName("social_fediverse") val socialFediverse: String,
    val website: String,
    @SerialName("email_public") val emailPublic: Boolean,
    @SerialName("email_notifications") val emailNotifications: Boolean,
    @SerialName("default_profile_tab") val defaultProfileTab: String,
    @SerialName("dms_from") val dmsFrom: String,
    @SerialName("hide_mature") val hideMature: Boolean,
    val dob: String,
    @SerialName("dob_public") val dobPublic: Boolean,
    @SerialName("allow_kudos") val allowKudos: Boolean,
    @SerialName("notification_popups") val notificationPopups: Boolean,
    @SerialName("default_language") val defaultLanguage: String,
    @SerialName("story_languages") val storyLanguages: List<String>,
)

@Serializable
data class AvatarDto(@SerialName("avatar_url") val avatarUrl: String = "")

@Serializable
data class BannerDto(@SerialName("banner_url") val bannerUrl: String = "")

@Serializable
data class TwoFactorStateDto(val enabled: Boolean = false)

@Serializable
data class CurrentPasswordDto(@SerialName("current_password") val currentPassword: String)

@Serializable
data class EnrolmentDto(val secret: String = "", @SerialName("otpauth_uri") val otpauthUri: String = "")

@Serializable
data class CodeDto(val code: String)

@Serializable
data class RecoveryCodesDto(@SerialName("recovery_codes") val recoveryCodes: List<String> = emptyList())
