package config

import (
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
		{"a video limit above the body limit is refused", SettingMaxVideoSize.Key, "999999999", "max video size"},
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
			for key, value := range tc.values {
				all[key] = value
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
