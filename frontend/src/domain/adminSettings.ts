export type SettingOption = {
    value: string;
    label: string;
};

export type SettingCondition = {
    key: string;
    value: string;
};

export type SettingField =
    | {
          key: string;
          label: string;
          hint?: string;
          kind: "text" | "number" | "megabytes" | "secret" | "textarea" | "boolean" | "image" | "limit";
          shownWhen?: SettingCondition;
      }
    | {
          key: string;
          label: string;
          hint?: string;
          kind: "select";
          options: readonly SettingOption[];
          shownWhen?: SettingCondition;
      };

export type SettingSection = {
    id: string;
    title: string;
    description: string;
    fields: readonly SettingField[];
};

export const SECRET_MASK = "********";

export const RATE_LIMIT_OFF = "0";

const BYTES_PER_MB = 1024 * 1024;

export function bytesToMB(raw: string | undefined): string {
    const bytes = parseInt(raw ?? "0", 10);
    if (isNaN(bytes)) {
        return "0";
    }

    return String(Math.round(bytes / BYTES_PER_MB));
}

export function mbToBytes(mb: string): string {
    const mbNum = parseFloat(mb);
    if (isNaN(mbNum)) {
        return "0";
    }

    return String(Math.round(mbNum * BYTES_PER_MB));
}

const SMTP_PROVIDER: SettingCondition = { key: "email_provider", value: "smtp" };
const CLOUDFLARE_PROVIDER: SettingCondition = { key: "email_provider", value: "cloudflare" };
const TURNSTILE_ON: SettingCondition = { key: "turnstile_enabled", value: "true" };
const DRONEBL_ON: SettingCondition = { key: "dronebl_enabled", value: "true" };
const S3_BACKEND: SettingCondition = { key: "storage_backend", value: "s3" };

export const SETTING_SECTIONS: readonly SettingSection[] = [
    {
        id: "site",
        title: "Site",
        description: "How the site names and presents itself.",
        fields: [
            { key: "site_name", label: "Site name", kind: "text" },
            { key: "site_description", label: "Site description", hint: "Shown on the home page.", kind: "textarea" },
            {
                key: "announcement_banner",
                label: "Notice on every page",
                hint: "A line shown at the top of every page until you clear it. Leave it empty to show nothing. Longer news goes in an announcement.",
                kind: "text",
            },
            {
                key: "default_theme",
                label: "Default theme",
                hint: "Used until a reader picks their own.",
                kind: "select",
                options: [
                    { value: "system", label: "Match the reader's device" },
                    { value: "light", label: "Light" },
                    { value: "dark", label: "Dark" },
                ],
            },
            {
                key: "base_url",
                label: "Address of the site",
                hint: "Used in emailed links, for example https://fanfiction.moe.",
                kind: "text",
            },
        ],
    },
    {
        id: "link-previews",
        title: "Link previews",
        description: "What shows when a link to the site is shared on Discord, X and other sites.",
        fields: [
            {
                key: "og_default_image",
                label: "Default preview image",
                hint: "Used when the page has no image of its own. JPG only.",
                kind: "image",
            },
        ],
    },
    {
        id: "accounts",
        title: "Accounts",
        description: "Who can join, and how long logins last.",
        fields: [
            {
                key: "registration_type",
                label: "New accounts",
                kind: "select",
                options: [
                    { value: "open", label: "Anyone can sign up" },
                    { value: "invite", label: "Invite code required" },
                    { value: "closed", label: "Closed" },
                ],
            },
            { key: "min_password_length", label: "Shortest password allowed", hint: "In characters.", kind: "number" },
            { key: "session_duration_days", label: "Remember me lasts", hint: "In days.", kind: "number" },
        ],
    },
    {
        id: "maintenance",
        title: "Maintenance",
        description: "Close the site to everyone except staff who manage settings.",
        fields: [
            { key: "maintenance_mode", label: "Maintenance mode is on", kind: "boolean" },
            { key: "maintenance_title", label: "Heading readers see", kind: "text" },
            { key: "maintenance_message", label: "Message readers see", kind: "textarea" },
        ],
    },
    {
        id: "verification",
        title: "Bot check",
        description:
            "Cloudflare Turnstile on sign-up, log-in and password reset, and for readers who read a lot in a day.",
        fields: [
            { key: "turnstile_enabled", label: "Ask for the Turnstile check", kind: "boolean" },
            { key: "turnstile_site_key", label: "Turnstile site key", kind: "text", shownWhen: TURNSTILE_ON },
            { key: "turnstile_secret_key", label: "Turnstile secret key", kind: "secret", shownWhen: TURNSTILE_ON },
        ],
    },
    {
        id: "rate-limits",
        title: "Rate limits",
        description:
            "How many times one address or account can do something before the site asks them to wait. Turn a limit off and nobody is held back by it. Changes apply once saved.",
        fields: [
            {
                key: "rate_limit_credentials",
                label: "Sign-in attempts per minute",
                hint: "Logging in, signing up, password resets and two-factor codes.",
                kind: "limit",
            },
            {
                key: "rate_limit_emails",
                label: "Emails per hour",
                hint: "Forgotten password, changing email address and resending the verification email.",
                kind: "limit",
            },
            { key: "rate_limit_letters", label: "Letters every 5 seconds", kind: "limit" },
            { key: "rate_limit_link_previews", label: "Link previews per minute", kind: "limit" },
            {
                key: "rate_limit_uploads",
                label: "Uploads per minute",
                hint: "Per member. A comment or letter with pictures counts as one, and a plain one is not counted.",
                kind: "limit",
            },
            {
                key: "link_preview_max_fetches",
                label: "Link previews fetched at once",
                hint: "Across the whole site. When every fetch is busy, a link shows no preview card until it is requested again.",
                kind: "number",
            },
            {
                key: "max_queued_uploads_per_user",
                label: "Pictures processed at once per member",
                hint: "A member's other pictures wait their turn, so one member cannot hold up everyone else's.",
                kind: "number",
            },
            {
                key: "max_waiting_uploads_per_user",
                label: "Pictures waiting per member",
                hint: "How many more of one member's pictures can wait behind those being processed. Anything past this is refused straight away. Set to 0 for no waiting.",
                kind: "number",
            },
            {
                key: "reads_per_minute",
                label: "Story reads per minute",
                hint: "Story pages, chapters, story lists (members' stories, bookmarks and series included), searches, downloads and story share pictures, counted per address and per account. Opening a story page from outside the site and loading comments each have their own allowance of the same size, per minute and per day. Verified search engine crawlers and staff who can open the admin panel are not counted.",
                kind: "limit",
            },
            { key: "reads_per_day", label: "Story reads per day", kind: "limit" },
            {
                key: "reads_before_check",
                label: "Story reads in a day before the Turnstile check",
                hint: "Only asked while the Turnstile check is on. Passing it covers this many more reads in the browser that passed it, then the check is asked again.",
                kind: "limit",
            },
        ],
    },
    {
        id: "email",
        title: "Email",
        description: "How the site sends verification, reset and notification emails.",
        fields: [
            {
                key: "email_provider",
                label: "Send email through",
                kind: "select",
                options: [
                    { value: "smtp", label: "An SMTP server" },
                    { value: "cloudflare", label: "Cloudflare Email" },
                ],
            },
            { key: "smtp_host", label: "SMTP host", kind: "text", shownWhen: SMTP_PROVIDER },
            { key: "smtp_port", label: "SMTP port", kind: "number", shownWhen: SMTP_PROVIDER },
            { key: "smtp_from", label: "SMTP from address", kind: "text", shownWhen: SMTP_PROVIDER },
            { key: "smtp_username", label: "SMTP username", kind: "text", shownWhen: SMTP_PROVIDER },
            { key: "smtp_password", label: "SMTP password", kind: "secret", shownWhen: SMTP_PROVIDER },
            {
                key: "cloudflare_account_id",
                label: "Cloudflare account ID",
                kind: "text",
                shownWhen: CLOUDFLARE_PROVIDER,
            },
            {
                key: "cloudflare_api_token",
                label: "Cloudflare API token",
                kind: "secret",
                shownWhen: CLOUDFLARE_PROVIDER,
            },
            {
                key: "cloudflare_email_from",
                label: "Cloudflare from address",
                kind: "text",
                shownWhen: CLOUDFLARE_PROVIDER,
            },
        ],
    },
    {
        id: "dronebl",
        title: "Blocklists",
        description: "Turn away addresses listed by DroneBL, while letting search engine crawlers through.",
        fields: [
            { key: "dronebl_enabled", label: "Check visitors against DroneBL", kind: "boolean" },
            {
                key: "dronebl_allowlist",
                label: "Always allow these addresses",
                hint: "One address or range per line.",
                kind: "textarea",
            },
            {
                key: "dronebl_ignored_classes",
                label: "Ignore these DroneBL classes",
                hint: "Comma separated class numbers.",
                kind: "text",
                shownWhen: DRONEBL_ON,
            },
            {
                key: "crawler_feeds",
                label: "Search crawler address feeds",
                hint: "One name=address per line.",
                kind: "textarea",
            },
        ],
    },
    {
        id: "storage",
        title: "File storage",
        description:
            "Where uploads such as covers and comment pictures are kept. Switching moves nothing: files already stored stay where they are and keep loading, and only new uploads go to the new place. The database only records where each file lives, so back the bucket up separately.",
        fields: [
            {
                key: "max_attachments",
                label: "Pictures per comment or letter",
                hint: "0 turns attaching pictures off.",
                kind: "number",
            },
            {
                key: "storage_backend",
                label: "Store new uploads in",
                kind: "select",
                options: [
                    { value: "local", label: "This server's disk" },
                    { value: "s3", label: "An S3 bucket" },
                ],
            },
            {
                key: "s3_endpoint",
                label: "S3 endpoint",
                hint: "Leave empty for Amazon S3. For other providers, the full address, for example https://<account>.r2.cloudflarestorage.com.",
                kind: "text",
                shownWhen: S3_BACKEND,
            },
            {
                key: "s3_region",
                label: "Region",
                hint: "For example eu-west-2, or auto for Cloudflare R2.",
                kind: "text",
                shownWhen: S3_BACKEND,
            },
            { key: "s3_bucket", label: "Bucket", kind: "text", shownWhen: S3_BACKEND },
            {
                key: "s3_prefix",
                label: "Folder in the bucket",
                hint: "Optional, for example fanfiction/.",
                kind: "text",
                shownWhen: S3_BACKEND,
            },
            { key: "s3_access_key_id", label: "Access key ID", kind: "text", shownWhen: S3_BACKEND },
            { key: "s3_secret_access_key", label: "Secret access key", kind: "secret", shownWhen: S3_BACKEND },
            {
                key: "s3_force_path_style",
                label: "Use path-style addresses",
                hint: "Needed by MinIO and some self-hosted providers.",
                kind: "boolean",
                shownWhen: S3_BACKEND,
            },
            {
                key: "upload_dir",
                label: "Upload folder on this server",
                hint: "Still used with S3, for files being processed and for uploads kept here while the bucket is unreachable.",
                kind: "text",
            },
        ],
    },
    {
        id: "fandom-sources",
        title: "Fandom sources",
        description: "Outside services the site gets its fandom and character lists from.",
        fields: [
            {
                key: "comicvine_api_key",
                label: "Comic Vine API key",
                hint: "Free from comicvine.gamespot.com/api. Comics are listed as fandoms once this is saved.",
                kind: "secret",
            },
            {
                key: "jikan_url",
                label: "Jikan address",
                hint: "A Jikan server, such as http://jikan:8080/v4. When AniList has no characters for an anime or manga, they are taken from MyAnimeList through it. Leave empty to use AniList only.",
                kind: "text",
            },
        ],
    },
    {
        id: "android-app",
        title: "Android app",
        description: "Where people download the app, which versions still work, and notifications on their phones.",
        fields: [
            {
                key: "app_download_url",
                label: "Download address",
                hint: "Where the app's update buttons lead. The site offers the app once this is saved.",
                kind: "text",
            },
            {
                key: "app_signing_key",
                label: "Signing key fingerprint",
                hint: "The SHA-256 fingerprint of the key the app is signed with, such as 14:6D:E9:83... With it saved, the links in the site's emails open in the app on phones that have it.",
                kind: "text",
            },
            {
                key: "app_latest_version",
                label: "Latest version",
                hint: "For example 1.2.0. Older apps show a note that a new version is out.",
                kind: "text",
            },
            {
                key: "app_minimum_version",
                label: "Oldest version that still works",
                hint: "Apps older than this have to update before they open. Leave empty to let every version in.",
                kind: "text",
            },
            {
                key: "push_enabled",
                label: "Send notifications to phones",
                hint: "Needs FCM_CREDENTIALS_FILE on the server.",
                kind: "boolean",
            },
        ],
    },
    {
        id: "infrastructure",
        title: "Infrastructure",
        description: "Cache, limits and monitoring.",
        fields: [
            { key: "valkey_url", label: "Valkey address", kind: "secret" },
            { key: "cache_in_memory_max_mb", label: "In-memory cache size", hint: "In megabytes.", kind: "number" },
            {
                key: "retry_interval_seconds",
                label: "Wait before trying again",
                hint: "In seconds. How long background work waits after a failure before it tries again.",
                kind: "number",
            },
            { key: "max_body_size", label: "Largest request accepted", hint: "In megabytes.", kind: "megabytes" },
            {
                key: "log_level",
                label: "Log level",
                kind: "select",
                options: [
                    { value: "debug", label: "Debug" },
                    { value: "info", label: "Info" },
                    { value: "warn", label: "Warn" },
                    { value: "error", label: "Error" },
                ],
            },
            { key: "otlp_endpoint", label: "OpenTelemetry endpoint", kind: "text" },
            { key: "pyroscope_url", label: "Pyroscope address", kind: "text" },
        ],
    },
];

export function isSettingShown(field: SettingField, values: Readonly<Record<string, string>>): boolean {
    if (field.shownWhen === undefined) {
        return true;
    }

    return values[field.shownWhen.key] === field.shownWhen.value;
}

export function changedSettings(
    saved: Readonly<Record<string, string>>,
    draft: Readonly<Record<string, string>>,
): Record<string, string> {
    const changed: Record<string, string> = {};

    for (const [key, value] of Object.entries(draft)) {
        if (saved[key] !== value) {
            changed[key] = value;
        }
    }

    return changed;
}
