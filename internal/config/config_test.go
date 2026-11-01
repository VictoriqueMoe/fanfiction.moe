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
		{"a positive size passes", "1048576", false},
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
