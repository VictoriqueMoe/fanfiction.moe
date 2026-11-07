package upload

import (
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCheckAttachmentCount(t *testing.T) {
	cases := []struct {
		name    string
		limit   int
		count   int
		refused bool
	}{
		{"a count under the setting passes", 4, 3, false},
		{"a count equal to the setting passes", 4, 4, false},
		{"a count over the setting is refused", 4, 5, true},
		{"any picture is refused when the setting is zero", 0, 1, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			settingsSvc := settings.NewMockService(t)
			settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMaxAttachments).Return(tc.limit)

			// when
			err := CheckAttachmentCount(t.Context(), settingsSvc, tc.count)

			// then
			if tc.refused {
				assert.ErrorIs(t, err, ErrTooManyFiles)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestValidateMedia_ReadsNoSettingWithoutPictures(t *testing.T) {
	// given a settings mock with no expectations
	settingsSvc := settings.NewMockService(t)

	// when
	_, err := ValidateMedia(t.Context(), settingsSvc, nil)

	// then
	assert.NoError(t, err)
}
