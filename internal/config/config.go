package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type (
	Config struct {
		Postgres     PostgresConfig
		DatabaseURL  string
		ListenAddr   string
		InternalAddr string
	}

	PostgresConfig struct {
		Host     string
		Port     string
		User     string
		Password string
		DB       string
		SSLMode  string
	}

	SettingType int

	SiteSettingKey string

	EmailProvider string

	SiteSettingDef struct {
		Key     SiteSettingKey
		Default string
		Type    SettingType
		Secret  bool
	}
)

const (
	TypeString SettingType = iota
	TypeBool
	TypeInt
)

const (
	EmailProviderSMTP       EmailProvider = "smtp"
	EmailProviderCloudflare EmailProvider = "cloudflare"
)

const (
	SecretMask = "********"
)

var (
	Cfg Config

	Version = "dev"

	SettingBaseURL             = &SiteSettingDef{"base_url", "http://localhost:4330", TypeString, false}
	SettingLogLevel            = &SiteSettingDef{"log_level", "info", TypeString, false}
	SettingOTLPEndpoint        = &SiteSettingDef{"otlp_endpoint", "", TypeString, false}
	SettingPyroscopeURL        = &SiteSettingDef{"pyroscope_url", "", TypeString, false}
	SettingMaxBodySize         = &SiteSettingDef{"max_body_size", "52428800", TypeInt, false}
	SettingRegistrationType    = &SiteSettingDef{"registration_type", "open", TypeString, false}
	SettingNewAccountHours     = &SiteSettingDef{"new_account_hours", "24", TypeInt, false}
	SettingMinPasswordLength   = &SiteSettingDef{"min_password_length", "8", TypeInt, false}
	SettingSessionDurationDays = &SiteSettingDef{"session_duration_days", "30", TypeInt, false}
	SettingPrivateMode         = &SiteSettingDef{"private_mode", "false", TypeBool, false}
	SettingMaintenanceMode     = &SiteSettingDef{"maintenance_mode", "false", TypeBool, false}
	SettingMaintenanceTitle    = &SiteSettingDef{"maintenance_title", "", TypeString, false}
	SettingMaintenanceMessage  = &SiteSettingDef{"maintenance_message", "", TypeString, false}
	SettingSiteName            = &SiteSettingDef{"site_name", "fanfiction.moe", TypeString, false}
	SettingSiteDescription     = &SiteSettingDef{"site_description", "", TypeString, false}
	SettingDefaultTheme        = &SiteSettingDef{"default_theme", "system", TypeString, false}
	SettingSMTPHost            = &SiteSettingDef{"smtp_host", "", TypeString, false}
	SettingSMTPPort            = &SiteSettingDef{"smtp_port", "25", TypeInt, false}
	SettingSMTPFrom            = &SiteSettingDef{"smtp_from", "", TypeString, false}
	SettingSMTPUsername        = &SiteSettingDef{"smtp_username", "", TypeString, false}
	SettingSMTPPassword        = &SiteSettingDef{"smtp_password", "", TypeString, true}
	SettingEmailProvider       = &SiteSettingDef{"email_provider", string(EmailProviderSMTP), TypeString, false}
	SettingCloudflareAccountID = &SiteSettingDef{"cloudflare_account_id", "", TypeString, false}
	SettingCloudflareAPIToken  = &SiteSettingDef{"cloudflare_api_token", "", TypeString, true}
	SettingCloudflareEmailFrom = &SiteSettingDef{"cloudflare_email_from", "", TypeString, false}
	SettingValkeyURL           = &SiteSettingDef{"valkey_url", "", TypeString, true}
	SettingCacheInMemoryMaxMB  = &SiteSettingDef{"cache_in_memory_max_mb", "128", TypeInt, false}

	AllSiteSettings = []*SiteSettingDef{
		SettingBaseURL,
		SettingLogLevel,
		SettingOTLPEndpoint,
		SettingPyroscopeURL,
		SettingMaxBodySize,
		SettingRegistrationType,
		SettingNewAccountHours,
		SettingMinPasswordLength,
		SettingSessionDurationDays,
		SettingPrivateMode,
		SettingMaintenanceMode,
		SettingMaintenanceTitle,
		SettingMaintenanceMessage,
		SettingSiteName,
		SettingSiteDescription,
		SettingDefaultTheme,
		SettingSMTPHost,
		SettingSMTPPort,
		SettingSMTPFrom,
		SettingSMTPUsername,
		SettingSMTPPassword,
		SettingEmailProvider,
		SettingCloudflareAccountID,
		SettingCloudflareAPIToken,
		SettingCloudflareEmailFrom,
		SettingValkeyURL,
		SettingCacheInMemoryMaxMB,
	}

	settingsByKey = indexSettings()
)

func indexSettings() map[SiteSettingKey]*SiteSettingDef {
	byKey := make(map[SiteSettingKey]*SiteSettingDef, len(AllSiteSettings))
	for _, def := range AllSiteSettings {
		byKey[def.Key] = def
	}

	return byKey
}

func SettingByKey(key SiteSettingKey) (*SiteSettingDef, bool) {
	def, ok := settingsByKey[key]

	return def, ok
}

func ValidateSettingValue(def *SiteSettingDef, value string) error {
	switch def.Type {
	case TypeInt:
		if _, err := strconv.Atoi(value); err != nil {
			return fmt.Errorf("%s must be a whole number", def.Key)
		}
	case TypeBool:
		if value != "true" && value != "false" {
			return fmt.Errorf("%s must be true or false", def.Key)
		}
	}

	return nil
}

func ValidateSettings(all map[SiteSettingKey]string) error {
	getInt := func(key SiteSettingKey) int {
		v, _ := strconv.Atoi(all[key])
		return v
	}

	maxBody := getInt(SettingMaxBodySize.Key)
	minPassword := getInt(SettingMinPasswordLength.Key)
	sessionDays := getInt(SettingSessionDurationDays.Key)

	if maxBody <= 0 {
		return fmt.Errorf("max body size must be greater than 0")
	}
	if minPassword < 1 {
		return fmt.Errorf("minimum password length must be at least 1")
	}
	if sessionDays < 1 {
		return fmt.Errorf("session duration must be at least 1 day")
	}

	regType := all[SettingRegistrationType.Key]
	if regType != "open" && regType != "invite" && regType != "closed" {
		return fmt.Errorf("registration type must be 'open', 'invite', or 'closed'")
	}

	emailProvider := EmailProvider(all[SettingEmailProvider.Key])
	if emailProvider != EmailProviderSMTP && emailProvider != EmailProviderCloudflare {
		return fmt.Errorf("email provider must be '%s' or '%s'", EmailProviderSMTP, EmailProviderCloudflare)
	}

	if emailProvider == EmailProviderCloudflare {
		if all[SettingCloudflareAccountID.Key] == "" || all[SettingCloudflareAPIToken.Key] == "" || all[SettingCloudflareEmailFrom.Key] == "" {
			return fmt.Errorf("cloudflare email requires account ID, API token and from address")
		}
	}

	return nil
}

func init() {
	_ = godotenv.Load(".env", "postgres.env")

	pg := PostgresConfig{
		Host:     envOr("POSTGRES_HOST", "localhost"),
		Port:     envOr("POSTGRES_PORT", "5432"),
		User:     os.Getenv("POSTGRES_USER"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		DB:       os.Getenv("POSTGRES_DB"),
		SSLMode:  envOr("POSTGRES_SSL_MODE", "disable"),
	}
	databaseURL := os.Getenv("DATABASE_URL")

	Cfg = Config{
		Postgres:     pg,
		DatabaseURL:  databaseURL,
		ListenAddr:   envOr("LISTEN_ADDR", ":4330"),
		InternalAddr: envOr("INTERNAL_ADDR", ":9465"),
	}

	for _, def := range AllSiteSettings {
		envKey := strings.ToUpper(string(def.Key))
		if v, ok := os.LookupEnv(envKey); ok {
			def.Default = v
		}
	}
}

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func (c Config) PostgresDSN() string {
	if c.DatabaseURL != "" {
		return c.DatabaseURL
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.Postgres.User, c.Postgres.Password),
		Host:     c.Postgres.Host + ":" + c.Postgres.Port,
		Path:     "/" + c.Postgres.DB,
		RawQuery: "sslmode=" + url.QueryEscape(c.Postgres.SSLMode),
	}
	return u.String()
}
