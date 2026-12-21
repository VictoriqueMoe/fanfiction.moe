export type RegistrationType = "open" | "invite" | "closed";

export type SiteInfo = {
    site_name: string;
    site_description: string;
    registration_type: RegistrationType;
    default_theme: string;
    maintenance_mode: boolean;
    maintenance_title: string;
    maintenance_message: string;
    announcement_banner: string;
    turnstile_enabled: boolean;
    turnstile_site_key: string;
    email_enabled: boolean;
    max_attachments: number;
    max_image_size: number;
    app_latest_version: string;
    app_minimum_version: string;
    app_download_url: string;
    version: string;
};
