package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class SiteInfoDto(
    @SerialName("site_name") val siteName: String = "",
    @SerialName("registration_type") val registrationType: String = "",
    @SerialName("email_enabled") val emailEnabled: Boolean = false,
    @SerialName("announcement_banner") val announcementBanner: String = "",
    val version: String = "",
    @SerialName("maintenance_mode") val maintenanceMode: Boolean = false,
    @SerialName("maintenance_title") val maintenanceTitle: String = "",
    @SerialName("maintenance_message") val maintenanceMessage: String = "",
    @SerialName("turnstile_enabled") val turnstileEnabled: Boolean = false,
    @SerialName("turnstile_site_key") val turnstileSiteKey: String = "",
    @SerialName("app_latest_version") val appLatestVersion: String = "",
    @SerialName("app_minimum_version") val appMinimumVersion: String = "",
    @SerialName("app_download_url") val appDownloadUrl: String = "",
    @SerialName("max_attachments") val maxAttachments: Int = 0,
    @SerialName("max_image_size") val maxImageSize: Long = 0,
)
