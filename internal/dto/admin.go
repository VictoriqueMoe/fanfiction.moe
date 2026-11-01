package dto

type (
	SiteInfoResponse struct {
		SiteName           string `json:"site_name"`
		SiteDescription    string `json:"site_description"`
		DefaultTheme       string `json:"default_theme"`
		MaintenanceMode    bool   `json:"maintenance_mode"`
		MaintenanceTitle   string `json:"maintenance_title"`
		MaintenanceMessage string `json:"maintenance_message"`
		PrivateMode        bool   `json:"private_mode"`
		Version            string `json:"version"`
	}
)
