package config

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validSettings() map[SiteSettingKey]string {
	all := make(map[SiteSettingKey]string, len(AllSiteSettings))
	for _, def := range AllSiteSettings {
		all[def.Key] = def.Default
	}

	return all
}

func TestValidateSettings_DefaultsAreValid(t *testing.T) {
	// given
	all := validSettings()

	// when
	err := ValidateSettings(all)

	// then
	require.NoError(t, err)
}

func TestValidateSettings_TrafficLimits(t *testing.T) {
	cases := []struct {
		name    string
		setting *SiteSettingDef
		value   string
		wantErr bool
	}{
		{"zero turns the upload limit off", SettingRateLimitUploads, "0", false},
		{"the upload limit can be set", SettingRateLimitUploads, "30", false},
		{"a negative upload limit is refused", SettingRateLimitUploads, "-1", true},
		{"zero turns the sign-in limit off", SettingRateLimitCredentials, "0", false},
		{"zero turns the reading limit off", SettingReadsPerDay, "0", false},
		{"a negative reading limit is refused", SettingReadsPerMinute, "-1", true},
		{"no waiting uploads at all is allowed", SettingMaxWaitingUploadsPerUser, "0", false},
		{"a negative waiting limit is refused", SettingMaxWaitingUploadsPerUser, "-1", true},
		{"a queue can hold one job", SettingMaxQueuedUploadsPerUser, "1", false},
		{"a queue of zero would hang every upload", SettingMaxQueuedUploadsPerUser, "0", true},
		{"previews can be fetched one at a time", SettingLinkPreviewMaxFetches, "1", false},
		{"no preview fetches at all is refused", SettingLinkPreviewMaxFetches, "0", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			all := validSettings()
			all[tc.setting.Key] = tc.value

			// when
			err := ValidateSettings(all)

			// then
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), string(tc.setting.Key))
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestValidateSettings_OGDefaultImage(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "no image uses the built-in one", value: ""},
		{name: "an uploaded jpg", value: "/uploads/branding/og_default_1.jpg"},
		{name: "an uploaded jpg in capitals", value: "/uploads/branding/OG.JPG"},
		{name: "an uploaded png", value: "/uploads/branding/og.png", wantErr: true},
		{name: "someone else's site", value: "https://example.com/og.jpg", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			all := validSettings()
			all[SettingOGDefaultImage.Key] = tc.value

			// when
			err := ValidateSettings(all)

			// then
			assert.Equal(t, tc.wantErr, err != nil)
		})
	}
}

func TestValidateSettings_MaxBodySize(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"a size above the media limits passes", "104857600", false},
		{"a size below the image limit is refused", "1048576", true},
		{"zero is refused", "0", true},
		{"a negative size is refused", "-1", true},
		{"something that is not a number is refused", "lots", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			all := validSettings()
			all[SettingMaxBodySize.Key] = tc.value

			// when
			err := ValidateSettings(all)

			// then
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			assert.Contains(t, err.Error(), "max body size")
		})
	}
}

func TestValidateSettings_UploadLimits(t *testing.T) {
	cases := []struct {
		name    string
		key     SiteSettingKey
		value   string
		wantErr string
	}{
		{"an image limit of zero is refused", SettingMaxImageSize.Key, "0", "max image size must be greater than 0"},
		{"a pixel limit of zero is refused", SettingMaxImagePixels.Key, "0", "max image pixels must be greater than 0"},
		{"a negative picture count is refused", SettingMaxAttachments.Key, "-1", "pictures per comment or letter cannot be negative"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			all := validSettings()
			all[tc.key] = tc.value

			// when
			err := ValidateSettings(all)

			// then
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestValidateSettings_EmailProvider(t *testing.T) {
	cases := []struct {
		name    string
		values  map[SiteSettingKey]string
		wantErr string
	}{
		{name: "smtp passes without cloudflare credentials", values: map[SiteSettingKey]string{SettingEmailProvider.Key: string(EmailProviderSMTP)}},
		{name: "cloudflare with every credential passes", values: map[SiteSettingKey]string{
			SettingEmailProvider.Key:       string(EmailProviderCloudflare),
			SettingCloudflareAccountID.Key: "acct",
			SettingCloudflareAPIToken.Key:  "token",
			SettingCloudflareEmailFrom.Key: "noreply@fanfiction.test",
		}},
		{name: "cloudflare without a token is refused", values: map[SiteSettingKey]string{
			SettingEmailProvider.Key:       string(EmailProviderCloudflare),
			SettingCloudflareAccountID.Key: "acct",
			SettingCloudflareEmailFrom.Key: "noreply@fanfiction.test",
		}, wantErr: "cloudflare email requires"},
		{name: "an unknown provider is refused", values: map[SiteSettingKey]string{SettingEmailProvider.Key: "pigeon"}, wantErr: "email provider must be"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			all := validSettings()
			maps.Copy(all, tc.values)

			// when
			err := ValidateSettings(all)

			// then
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestValidateSettings_StorageBackend(t *testing.T) {
	completeS3 := map[*SiteSettingDef]string{
		SettingS3Region:          "auto",
		SettingS3Bucket:          "uploads",
		SettingS3AccessKeyID:     "key",
		SettingS3SecretAccessKey: "secret",
	}

	cases := []struct {
		name    string
		backend string
		s3      map[*SiteSettingDef]string
		wantErr string
	}{
		{name: "local needs nothing else", backend: "local"},
		{name: "s3 with every required field", backend: "s3", s3: completeS3},
		{name: "s3 without credentials is refused", backend: "s3", s3: map[*SiteSettingDef]string{SettingS3Region: "auto", SettingS3Bucket: "uploads"}, wantErr: "s3 storage requires"},
		{name: "unknown backend is refused", backend: "ftp", wantErr: "storage backend must be"},
		{name: "blank backend is refused", backend: "", wantErr: "storage backend must be"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			all := validSettings()
			all[SettingStorageBackend.Key] = tc.backend
			for def, value := range tc.s3 {
				all[def.Key] = value
			}

			// when
			err := ValidateSettings(all)

			// then
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestStorageSettingDefinitions(t *testing.T) {
	// then
	assert.Equal(t, string(StorageBackendLocal), SettingStorageBackend.Default)
	assert.True(t, SettingS3SecretAccessKey.Secret)
	assert.False(t, SettingS3AccessKeyID.Secret)
	assert.Equal(t, TypeBool, SettingS3ForcePathStyle.Type)
}

func TestEveryDefaultMatchesItsType(t *testing.T) {
	for _, def := range AllSiteSettings {
		t.Run(string(def.Key), func(t *testing.T) {
			// when
			err := ValidateSettingValue(def, def.Default)

			// then
			assert.NoError(t, err)
		})
	}
}
