package dto

type (
	SiteInfoResponse struct {
		SiteName           string `json:"site_name"`
		SiteDescription    string `json:"site_description"`
		RegistrationType   string `json:"registration_type"`
		DefaultTheme       string `json:"default_theme"`
		MaintenanceMode    bool   `json:"maintenance_mode"`
		MaintenanceTitle   string `json:"maintenance_title"`
		MaintenanceMessage string `json:"maintenance_message"`
		AnnouncementBanner string `json:"announcement_banner"`
		TurnstileEnabled   bool   `json:"turnstile_enabled"`
		TurnstileSiteKey   string `json:"turnstile_site_key"`
		EmailEnabled       bool   `json:"email_enabled"`
		MaxAttachments     int    `json:"max_attachments"`
		MaxImageSize       int    `json:"max_image_size"`
		AppLatestVersion   string `json:"app_latest_version"`
		AppMinimumVersion  string `json:"app_minimum_version"`
		AppDownloadURL     string `json:"app_download_url"`
		Version            string `json:"version"`
	}
)
