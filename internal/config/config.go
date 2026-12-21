package config

import (
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type (
	Config struct {
		Postgres           PostgresConfig
		DatabaseURL        string
		ListenAddr         string
		InternalAddr       string
		TOTPEncryptionKey  string
		GiphyAPIKey        string
		FCMCredentialsFile string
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

	StorageBackend string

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
	defaultCrawlerFeeds = "bing=https://www.bing.com/toolbox/bingbot.json\n" +
		"google=https://developers.google.com/static/search/apis/ipranges/googlebot.json\n" +
		"apple=https://search.developer.apple.com/applebot.json"
)

const (
	EmailProviderSMTP       EmailProvider = "smtp"
	EmailProviderCloudflare EmailProvider = "cloudflare"
)

const (
	StorageBackendLocal StorageBackend = "local"
	StorageBackendS3    StorageBackend = "s3"
)

const (
	containerMemoryLimitBytes = 11 << 30
	normalPeakMemoryBytes     = 222068736
	worstFetchMemoryBytes     = 1345546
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
	SettingUploadDir           = &SiteSettingDef{"upload_dir", "data/uploads", TypeString, false}
	SettingStorageBackend      = &SiteSettingDef{"storage_backend", string(StorageBackendLocal), TypeString, false}
	SettingS3Endpoint          = &SiteSettingDef{"s3_endpoint", "", TypeString, false}
	SettingS3Region            = &SiteSettingDef{"s3_region", "", TypeString, false}
	SettingS3Bucket            = &SiteSettingDef{"s3_bucket", "", TypeString, false}
	SettingS3Prefix            = &SiteSettingDef{"s3_prefix", "", TypeString, false}
	SettingS3AccessKeyID       = &SiteSettingDef{"s3_access_key_id", "", TypeString, false}
	SettingS3SecretAccessKey   = &SiteSettingDef{"s3_secret_access_key", "", TypeString, true}
	SettingS3ForcePathStyle    = &SiteSettingDef{"s3_force_path_style", "false", TypeBool, false}
	SettingMaxImageSize        = &SiteSettingDef{"max_image_size", "10485760", TypeInt, false}
	SettingMaxImagePixels      = &SiteSettingDef{"max_image_pixels", "100000000", TypeInt, false}
	SettingMaxAttachments      = &SiteSettingDef{"max_attachments", "4", TypeInt, false}
	SettingRegistrationType    = &SiteSettingDef{"registration_type", "open", TypeString, false}
	SettingMinPasswordLength   = &SiteSettingDef{"min_password_length", "8", TypeInt, false}
	SettingSessionDurationDays = &SiteSettingDef{"session_duration_days", "30", TypeInt, false}
	SettingMaintenanceMode     = &SiteSettingDef{"maintenance_mode", "false", TypeBool, false}
	SettingMaintenanceTitle    = &SiteSettingDef{"maintenance_title", "", TypeString, false}
	SettingMaintenanceMessage  = &SiteSettingDef{"maintenance_message", "", TypeString, false}
	SettingAnnouncementBanner  = &SiteSettingDef{"announcement_banner", "", TypeString, false}
	SettingSiteName            = &SiteSettingDef{"site_name", "fanfiction.moe", TypeString, false}
	SettingSiteDescription     = &SiteSettingDef{"site_description", "", TypeString, false}
	SettingOGDefaultImage      = &SiteSettingDef{"og_default_image", "", TypeString, false}
	SettingDefaultTheme        = &SiteSettingDef{"default_theme", "system", TypeString, false}
	SettingTurnstileEnabled    = &SiteSettingDef{"turnstile_enabled", "false", TypeBool, false}
	SettingTurnstileSiteKey    = &SiteSettingDef{"turnstile_site_key", "", TypeString, false}
	SettingTurnstileSecretKey  = &SiteSettingDef{"turnstile_secret_key", "", TypeString, true}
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
	SettingRetryIntervalSecs   = &SiteSettingDef{"retry_interval_seconds", "30", TypeInt, false}
	SettingComicVineAPIKey     = &SiteSettingDef{"comicvine_api_key", "", TypeString, true}
	SettingJikanURL            = &SiteSettingDef{"jikan_url", "", TypeString, false}
	SettingPushEnabled         = &SiteSettingDef{"push_enabled", "false", TypeBool, false}
	SettingAppLatestVersion    = &SiteSettingDef{"app_latest_version", "", TypeString, false}
	SettingAppMinimumVersion   = &SiteSettingDef{"app_minimum_version", "", TypeString, false}
	SettingAppDownloadURL      = &SiteSettingDef{"app_download_url", "", TypeString, false}
	SettingAppSigningKey       = &SiteSettingDef{"app_signing_key", "", TypeString, false}

	SettingDroneBLEnabled        = &SiteSettingDef{"dronebl_enabled", "false", TypeBool, false}
	SettingDroneBLAllowlist      = &SiteSettingDef{"dronebl_allowlist", "", TypeString, false}
	SettingDroneBLIgnoredClasses = &SiteSettingDef{"dronebl_ignored_classes", "", TypeString, false}
	SettingCrawlerFeeds          = &SiteSettingDef{"crawler_feeds", defaultCrawlerFeeds, TypeString, false}

	SettingRateLimitCredentials     = &SiteSettingDef{"rate_limit_credentials", "10", TypeInt, false}
	SettingRateLimitEmails          = &SiteSettingDef{"rate_limit_emails", "5", TypeInt, false}
	SettingRateLimitLetters         = &SiteSettingDef{"rate_limit_letters", "5", TypeInt, false}
	SettingRateLimitLinkPreviews    = &SiteSettingDef{"rate_limit_link_previews", "120", TypeInt, false}
	SettingRateLimitUploads         = &SiteSettingDef{"rate_limit_uploads", "0", TypeInt, false}
	SettingReadsPerMinute           = &SiteSettingDef{"reads_per_minute", "60", TypeInt, false}
	SettingReadsPerDay              = &SiteSettingDef{"reads_per_day", "2000", TypeInt, false}
	SettingReadsBeforeCheck         = &SiteSettingDef{"reads_before_check", "300", TypeInt, false}
	SettingLinkPreviewMaxFetches    = &SiteSettingDef{"link_preview_max_fetches", strconv.Itoa((containerMemoryLimitBytes - normalPeakMemoryBytes) / worstFetchMemoryBytes), TypeInt, false}
	SettingMaxQueuedUploadsPerUser  = &SiteSettingDef{"max_queued_uploads_per_user", "4", TypeInt, false}
	SettingMaxWaitingUploadsPerUser = &SiteSettingDef{"max_waiting_uploads_per_user", "256", TypeInt, false}

	nonNegativeLimitSettings = []*SiteSettingDef{
		SettingRateLimitCredentials,
		SettingRateLimitEmails,
		SettingRateLimitLetters,
		SettingRateLimitLinkPreviews,
		SettingRateLimitUploads,
		SettingMaxWaitingUploadsPerUser,
		SettingReadsPerMinute,
		SettingReadsPerDay,
		SettingReadsBeforeCheck,
	}

	positiveLimitSettings = []*SiteSettingDef{
		SettingLinkPreviewMaxFetches,
		SettingMaxQueuedUploadsPerUser,
		SettingRetryIntervalSecs,
	}

	AllSiteSettings = []*SiteSettingDef{
		SettingBaseURL,
		SettingLogLevel,
		SettingOTLPEndpoint,
		SettingPyroscopeURL,
		SettingMaxBodySize,
		SettingUploadDir,
		SettingStorageBackend,
		SettingS3Endpoint,
		SettingS3Region,
		SettingS3Bucket,
		SettingS3Prefix,
		SettingS3AccessKeyID,
		SettingS3SecretAccessKey,
		SettingS3ForcePathStyle,
		SettingMaxImageSize,
		SettingMaxImagePixels,
		SettingMaxAttachments,
		SettingRegistrationType,
		SettingMinPasswordLength,
		SettingSessionDurationDays,
		SettingDroneBLEnabled,
		SettingDroneBLAllowlist,
		SettingDroneBLIgnoredClasses,
		SettingCrawlerFeeds,
		SettingMaxWaitingUploadsPerUser,
		SettingRateLimitUploads,
		SettingRateLimitCredentials,
		SettingRateLimitEmails,
		SettingRateLimitLetters,
		SettingRateLimitLinkPreviews,
		SettingLinkPreviewMaxFetches,
		SettingMaxQueuedUploadsPerUser,
		SettingReadsPerMinute,
		SettingReadsPerDay,
		SettingReadsBeforeCheck,
		SettingMaintenanceMode,
		SettingMaintenanceTitle,
		SettingMaintenanceMessage,
		SettingAnnouncementBanner,
		SettingSiteName,
		SettingSiteDescription,
		SettingOGDefaultImage,
		SettingDefaultTheme,
		SettingTurnstileEnabled,
		SettingTurnstileSiteKey,
		SettingTurnstileSecretKey,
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
		SettingRetryIntervalSecs,
		SettingComicVineAPIKey,
		SettingJikanURL,
		SettingPushEnabled,
		SettingAppLatestVersion,
		SettingAppMinimumVersion,
		SettingAppDownloadURL,
		SettingAppSigningKey,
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
	maxImage := getInt(SettingMaxImageSize.Key)
	maxImagePixels := getInt(SettingMaxImagePixels.Key)
	minPassword := getInt(SettingMinPasswordLength.Key)
	sessionDays := getInt(SettingSessionDurationDays.Key)

	if maxBody <= 0 {
		return fmt.Errorf("max body size must be greater than 0")
	}
	if maxImage <= 0 {
		return fmt.Errorf("max image size must be greater than 0")
	}
	if maxImagePixels <= 0 {
		return fmt.Errorf("max image pixels must be greater than 0")
	}
	if getInt(SettingMaxAttachments.Key) < 0 {
		return fmt.Errorf("pictures per comment or letter cannot be negative")
	}
	if maxImage > maxBody {
		return fmt.Errorf("max image size (%d) cannot exceed max body size (%d)", maxImage, maxBody)
	}
	if minPassword < 1 {
		return fmt.Errorf("minimum password length must be at least 1")
	}
	if sessionDays < 1 {
		return fmt.Errorf("session duration must be at least 1 day")
	}

	for _, def := range nonNegativeLimitSettings {
		if getInt(def.Key) < 0 {
			return fmt.Errorf("%s must be zero or a positive number", def.Key)
		}
	}

	for _, def := range positiveLimitSettings {
		if getInt(def.Key) < 1 {
			return fmt.Errorf("%s must be at least 1", def.Key)
		}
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

	storageBackend := StorageBackend(strings.TrimSpace(all[SettingStorageBackend.Key]))
	if storageBackend != StorageBackendLocal && storageBackend != StorageBackendS3 {
		return fmt.Errorf("storage backend must be '%s' or '%s'", StorageBackendLocal, StorageBackendS3)
	}

	if storageBackend == StorageBackendS3 {
		required := []*SiteSettingDef{SettingS3Region, SettingS3Bucket, SettingS3AccessKeyID, SettingS3SecretAccessKey}
		if slices.ContainsFunc(required, func(def *SiteSettingDef) bool {
			return strings.TrimSpace(all[def.Key]) == ""
		}) {
			return fmt.Errorf("s3 storage requires region, bucket, access key ID and secret access key")
		}
	}

	if ogImage := all[SettingOGDefaultImage.Key]; ogImage != "" {
		if !strings.HasPrefix(ogImage, "/uploads/") || !strings.HasSuffix(strings.ToLower(ogImage), ".jpg") {
			return fmt.Errorf("default embed image must be an uploaded .jpg file")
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
		Postgres:           pg,
		DatabaseURL:        databaseURL,
		ListenAddr:         envOr("LISTEN_ADDR", ":4330"),
		InternalAddr:       envOr("INTERNAL_ADDR", ":9465"),
		TOTPEncryptionKey:  os.Getenv("TOTP_ENCRYPTION_KEY"),
		GiphyAPIKey:        os.Getenv("GIPHY_API_KEY"),
		FCMCredentialsFile: os.Getenv("FCM_CREDENTIALS_FILE"),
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
