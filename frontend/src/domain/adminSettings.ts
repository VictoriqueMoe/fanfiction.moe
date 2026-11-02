export type SettingOption = {
    value: string;
    label: string;
};

export type SettingField =
    | { key: string; label: string; hint?: string; kind: "text" | "number" | "secret" | "textarea" | "boolean" }
    | { key: string; label: string; hint?: string; kind: "select"; options: readonly SettingOption[] };

export type SettingSection = {
    id: string;
    title: string;
    description: string;
    fields: readonly SettingField[];
};

export const SECRET_MASK = "********";

export const SETTING_SECTIONS: readonly SettingSection[] = [
    {
        id: "site",
        title: "Site",
        description: "How the site names and presents itself.",
        fields: [
            { key: "site_name", label: "Site name", kind: "text" },
            { key: "site_description", label: "Site description", hint: "Shown on the home page.", kind: "textarea" },
            {
                key: "default_theme",
                label: "Default theme",
                hint: "Used until a reader picks their own.",
                kind: "select",
                options: [
                    { value: "system", label: "Match the reader's device" },
                    { value: "light", label: "Light" },
                    { value: "dark", label: "Dark" },
                    { value: "sepia", label: "Sepia" },
                    { value: "contrast", label: "High contrast" },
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
        description: "Cloudflare Turnstile on sign-up, log-in and password reset.",
        fields: [
            { key: "turnstile_enabled", label: "Ask for the Turnstile check", kind: "boolean" },
            { key: "turnstile_site_key", label: "Turnstile site key", kind: "text" },
            { key: "turnstile_secret_key", label: "Turnstile secret key", kind: "secret" },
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
            { key: "smtp_host", label: "SMTP host", kind: "text" },
            { key: "smtp_port", label: "SMTP port", kind: "number" },
            { key: "smtp_from", label: "SMTP from address", kind: "text" },
            { key: "smtp_username", label: "SMTP username", kind: "text" },
            { key: "smtp_password", label: "SMTP password", kind: "secret" },
            { key: "cloudflare_account_id", label: "Cloudflare account ID", kind: "text" },
            { key: "cloudflare_api_token", label: "Cloudflare API token", kind: "secret" },
            { key: "cloudflare_email_from", label: "Cloudflare from address", kind: "text" },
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
        id: "infrastructure",
        title: "Infrastructure",
        description: "Cache, limits and monitoring.",
        fields: [
            { key: "valkey_url", label: "Valkey address", kind: "secret" },
            { key: "cache_in_memory_max_mb", label: "In-memory cache size", hint: "In megabytes.", kind: "number" },
            { key: "max_body_size", label: "Largest request accepted", hint: "In bytes.", kind: "number" },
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
