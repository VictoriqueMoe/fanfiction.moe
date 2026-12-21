package moe.fanfiction.app.staff

import androidx.annotation.StringRes
import kotlin.math.roundToLong
import moe.fanfiction.app.R
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

const val SECRET_MASK = "********"
const val LIMIT_OFF = "0"

private const val BYTES_PER_MB = 1024 * 1024

enum class SettingKind { Text, Number, Megabytes, Secret, Area, Tick, Pick, Image, Limit }

data class SettingField(
    val key: String,
    @StringRes val label: Int,
    val kind: SettingKind,
    @StringRes val hint: Int? = null,
    val options: List<Pair<String, Int>> = emptyList(),
    val shownWhen: Pair<String, String>? = null,
)

data class SettingSection(@StringRes val title: Int, @StringRes val about: Int, val fields: List<SettingField>)

private val smtp = "email_provider" to "smtp"
private val cloudflare = "email_provider" to "cloudflare"
private val turnstile = "turnstile_enabled" to "true"
private val dronebl = "dronebl_enabled" to "true"
private val s3 = "storage_backend" to "s3"

val settingSections = listOf(
    SettingSection(
        R.string.staff_site_section_site,
        R.string.staff_site_section_site_about,
        listOf(
            SettingField("site_name", R.string.staff_site_site_name, SettingKind.Text),
            SettingField("site_description", R.string.staff_site_site_description, SettingKind.Area, R.string.staff_site_site_description_hint),
            SettingField(
                "announcement_banner",
                R.string.staff_site_announcement_banner,
                SettingKind.Text,
                R.string.staff_site_announcement_banner_hint,
            ),
            SettingField(
                "default_theme",
                R.string.staff_site_default_theme,
                SettingKind.Pick,
                R.string.staff_site_default_theme_hint,
                listOf(
                    "system" to R.string.staff_site_default_theme_system,
                    "light" to R.string.staff_site_default_theme_light,
                    "dark" to R.string.staff_site_default_theme_dark,
                ),
            ),
            SettingField("base_url", R.string.staff_site_base_url, SettingKind.Text, R.string.staff_site_base_url_hint),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_link_previews,
        R.string.staff_site_section_link_previews_about,
        listOf(SettingField("og_default_image", R.string.staff_site_og_default_image, SettingKind.Image, R.string.staff_site_og_default_image_hint)),
    ),
    SettingSection(
        R.string.staff_site_section_accounts,
        R.string.staff_site_section_accounts_about,
        listOf(
            SettingField(
                "registration_type",
                R.string.staff_site_registration_type,
                SettingKind.Pick,
                options = listOf(
                    "open" to R.string.staff_site_registration_type_open,
                    "invite" to R.string.staff_site_registration_type_invite,
                    "closed" to R.string.staff_site_registration_type_closed,
                ),
            ),
            SettingField("min_password_length", R.string.staff_site_min_password_length, SettingKind.Number, R.string.staff_site_min_password_length_hint),
            SettingField("session_duration_days", R.string.staff_site_session_duration_days, SettingKind.Number, R.string.staff_site_session_duration_days_hint),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_maintenance,
        R.string.staff_site_section_maintenance_about,
        listOf(
            SettingField("maintenance_mode", R.string.staff_site_maintenance_mode, SettingKind.Tick),
            SettingField("maintenance_title", R.string.staff_site_maintenance_title, SettingKind.Text),
            SettingField("maintenance_message", R.string.staff_site_maintenance_message, SettingKind.Area),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_bot_check,
        R.string.staff_site_section_bot_check_about,
        listOf(
            SettingField("turnstile_enabled", R.string.staff_site_turnstile_enabled, SettingKind.Tick),
            SettingField("turnstile_site_key", R.string.staff_site_turnstile_site_key, SettingKind.Text, shownWhen = turnstile),
            SettingField("turnstile_secret_key", R.string.staff_site_turnstile_secret_key, SettingKind.Secret, shownWhen = turnstile),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_rate_limits,
        R.string.staff_site_section_rate_limits_about,
        listOf(
            SettingField("rate_limit_credentials", R.string.staff_site_rate_limit_credentials, SettingKind.Limit, R.string.staff_site_rate_limit_credentials_hint),
            SettingField("rate_limit_emails", R.string.staff_site_rate_limit_emails, SettingKind.Limit, R.string.staff_site_rate_limit_emails_hint),
            SettingField("rate_limit_letters", R.string.staff_site_rate_limit_letters, SettingKind.Limit),
            SettingField("rate_limit_link_previews", R.string.staff_site_rate_limit_link_previews, SettingKind.Limit),
            SettingField(
                "rate_limit_uploads",
                R.string.staff_site_rate_limit_uploads,
                SettingKind.Limit,
                R.string.staff_site_rate_limit_uploads_hint,
            ),
            SettingField(
                "link_preview_max_fetches",
                R.string.staff_site_link_preview_max_fetches,
                SettingKind.Number,
                R.string.staff_site_link_preview_max_fetches_hint,
            ),
            SettingField(
                "max_queued_uploads_per_user",
                R.string.staff_site_max_queued_uploads_per_user,
                SettingKind.Number,
                R.string.staff_site_max_queued_uploads_per_user_hint,
            ),
            SettingField(
                "max_waiting_uploads_per_user",
                R.string.staff_site_max_waiting_uploads_per_user,
                SettingKind.Number,
                R.string.staff_site_max_waiting_uploads_per_user_hint,
            ),
            SettingField("reads_per_minute", R.string.staff_site_reads_per_minute, SettingKind.Limit, R.string.staff_site_reads_per_minute_hint),
            SettingField("reads_per_day", R.string.staff_site_reads_per_day, SettingKind.Limit),
            SettingField(
                "reads_before_check",
                R.string.staff_site_reads_before_check,
                SettingKind.Limit,
                R.string.staff_site_reads_before_check_hint,
            ),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_email,
        R.string.staff_site_section_email_about,
        listOf(
            SettingField(
                "email_provider",
                R.string.staff_site_email_provider,
                SettingKind.Pick,
                options = listOf("smtp" to R.string.staff_site_email_provider_smtp, "cloudflare" to R.string.staff_site_email_provider_cloudflare),
            ),
            SettingField("smtp_host", R.string.staff_site_smtp_host, SettingKind.Text, shownWhen = smtp),
            SettingField("smtp_port", R.string.staff_site_smtp_port, SettingKind.Number, shownWhen = smtp),
            SettingField("smtp_from", R.string.staff_site_smtp_from, SettingKind.Text, shownWhen = smtp),
            SettingField("smtp_username", R.string.staff_site_smtp_username, SettingKind.Text, shownWhen = smtp),
            SettingField("smtp_password", R.string.staff_site_smtp_password, SettingKind.Secret, shownWhen = smtp),
            SettingField("cloudflare_account_id", R.string.staff_site_cloudflare_account_id, SettingKind.Text, shownWhen = cloudflare),
            SettingField("cloudflare_api_token", R.string.staff_site_cloudflare_api_token, SettingKind.Secret, shownWhen = cloudflare),
            SettingField("cloudflare_email_from", R.string.staff_site_cloudflare_email_from, SettingKind.Text, shownWhen = cloudflare),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_blocklists,
        R.string.staff_site_section_blocklists_about,
        listOf(
            SettingField("dronebl_enabled", R.string.staff_site_dronebl_enabled, SettingKind.Tick),
            SettingField("dronebl_allowlist", R.string.staff_site_dronebl_allowlist, SettingKind.Area, R.string.staff_site_dronebl_allowlist_hint),
            SettingField(
                "dronebl_ignored_classes",
                R.string.staff_site_dronebl_ignored_classes,
                SettingKind.Text,
                R.string.staff_site_dronebl_ignored_classes_hint,
                shownWhen = dronebl,
            ),
            SettingField("crawler_feeds", R.string.staff_site_crawler_feeds, SettingKind.Area, R.string.staff_site_crawler_feeds_hint),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_file_storage,
        R.string.staff_site_section_file_storage_about,
        listOf(
            SettingField("max_attachments", R.string.staff_site_max_attachments, SettingKind.Number, R.string.staff_site_max_attachments_hint),
            SettingField(
                "storage_backend",
                R.string.staff_site_storage_backend,
                SettingKind.Pick,
                options = listOf("local" to R.string.staff_site_storage_backend_local, "s3" to R.string.staff_site_storage_backend_s3),
            ),
            SettingField(
                "s3_endpoint",
                R.string.staff_site_s3_endpoint,
                SettingKind.Text,
                R.string.staff_site_s3_endpoint_hint,
                shownWhen = s3,
            ),
            SettingField("s3_region", R.string.staff_site_s3_region, SettingKind.Text, R.string.staff_site_s3_region_hint, shownWhen = s3),
            SettingField("s3_bucket", R.string.staff_site_s3_bucket, SettingKind.Text, shownWhen = s3),
            SettingField("s3_prefix", R.string.staff_site_s3_prefix, SettingKind.Text, R.string.staff_site_s3_prefix_hint, shownWhen = s3),
            SettingField("s3_access_key_id", R.string.staff_site_s3_access_key_id, SettingKind.Text, shownWhen = s3),
            SettingField("s3_secret_access_key", R.string.staff_site_s3_secret_access_key, SettingKind.Secret, shownWhen = s3),
            SettingField("s3_force_path_style", R.string.staff_site_s3_force_path_style, SettingKind.Tick, R.string.staff_site_s3_force_path_style_hint, shownWhen = s3),
            SettingField(
                "upload_dir",
                R.string.staff_site_upload_dir,
                SettingKind.Text,
                R.string.staff_site_upload_dir_hint,
            ),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_fandom_sources,
        R.string.staff_site_section_fandom_sources_about,
        listOf(
            SettingField(
                "comicvine_api_key",
                R.string.staff_site_comicvine_api_key,
                SettingKind.Secret,
                R.string.staff_site_comicvine_api_key_hint,
            ),
            SettingField(
                "jikan_url",
                R.string.staff_site_jikan_url,
                SettingKind.Text,
                R.string.staff_site_jikan_url_hint,
            ),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_android_app,
        R.string.staff_site_section_android_app_about,
        listOf(
            SettingField("app_download_url", R.string.staff_site_app_download_url, SettingKind.Text, R.string.staff_site_app_download_url_hint),
            SettingField(
                "app_signing_key",
                R.string.staff_site_app_signing_key,
                SettingKind.Text,
                R.string.staff_site_app_signing_key_hint,
            ),
            SettingField("app_latest_version", R.string.staff_site_app_latest_version, SettingKind.Text, R.string.staff_site_app_latest_version_hint),
            SettingField(
                "app_minimum_version",
                R.string.staff_site_app_minimum_version,
                SettingKind.Text,
                R.string.staff_site_app_minimum_version_hint,
            ),
            SettingField("push_enabled", R.string.staff_site_push_enabled, SettingKind.Tick, R.string.staff_site_push_enabled_hint),
        ),
    ),
    SettingSection(
        R.string.staff_site_section_infrastructure,
        R.string.staff_site_section_infrastructure_about,
        listOf(
            SettingField("valkey_url", R.string.staff_site_valkey_url, SettingKind.Secret),
            SettingField("cache_in_memory_max_mb", R.string.staff_site_cache_in_memory_max_mb, SettingKind.Number, R.string.staff_site_cache_in_memory_max_mb_hint),
            SettingField(
                "retry_interval_seconds",
                R.string.staff_site_retry_interval_seconds,
                SettingKind.Number,
                R.string.staff_site_retry_interval_seconds_hint,
            ),
            SettingField("max_body_size", R.string.staff_site_max_body_size, SettingKind.Megabytes, R.string.staff_site_max_body_size_hint),
            SettingField(
                "log_level",
                R.string.staff_site_log_level,
                SettingKind.Pick,
                options = listOf(
                    "debug" to R.string.staff_site_log_level_debug,
                    "info" to R.string.staff_site_log_level_info,
                    "warn" to R.string.staff_site_log_level_warn,
                    "error" to R.string.staff_site_log_level_error,
                ),
            ),
            SettingField("otlp_endpoint", R.string.staff_site_otlp_endpoint, SettingKind.Text),
            SettingField("pyroscope_url", R.string.staff_site_pyroscope_url, SettingKind.Text),
        ),
    ),
)

fun bytesToMegabytes(raw: String?): String = "${((raw?.toLongOrNull() ?: 0) / BYTES_PER_MB.toDouble()).roundToLong()}"

fun megabytesToBytes(megabytes: String): String = "${((megabytes.toDoubleOrNull() ?: 0.0) * BYTES_PER_MB).roundToLong()}"

fun isShown(field: SettingField, values: Map<String, String>): Boolean = field.shownWhen?.let { [key, value] -> values[key] == value } ?: true

fun changedSettings(saved: Map<String, String>, draft: Map<String, String>): Map<String, String> = draft.filter { [key, value] -> saved[key] != value }

fun missingNumbers(draft: Map<String, String>): List<Words> = settingSections
    .flatMap { it.fields }
    .filter { it.kind == SettingKind.Limit && isShown(it, draft) && draft[it.key]?.isBlank() == true }
    .map { words(R.string.staff_site_limit_missing, words(it.label)) }

fun saveWords(changes: Int): Words = when (changes) {
    0 -> words(R.string.staff_site_no_changes)
    else -> pluralWords(R.plurals.staff_site_save_changes, changes)
}

fun unsavedWords(changes: Int): Words = when (changes) {
    0 -> words(R.string.staff_site_everything_saved)
    else -> pluralWords(R.plurals.staff_site_changes_unsaved, changes)
}
