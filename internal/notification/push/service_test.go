package push

import (
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T, enabled bool, credentialsFile string) (*service, *repository.MockPushInstallationRepository) {
	t.Helper()

	repo := repository.NewMockPushInstallationRepository(t)
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetBool(mock.Anything, config.SettingPushEnabled).Return(enabled)

	return NewService(repo, settingsSvc, credentialsFile).(*service), repo
}

func TestRegister_SavesAPhoneAgainstTheLogin(t *testing.T) {
	// given
	svc, repo := newTestService(t, false, "")
	installation := spec.NewPushInstallation{ID: "cRz1x_y-2AbCdEfGhIjKlM", SessionToken: "token"}
	repo.EXPECT().Register(mock.Anything, installation).Return(nil)

	// when
	err := svc.Register(t.Context(), installation)

	// then
	require.NoError(t, err)
}

func TestRegister_RefusesWhatIsNotAnInstallationID(t *testing.T) {
	for _, id := range []string{"", "short", "aRz1x_y-2AbCdEfGhIjKlM", "cRz1x_y-2AbCdEfGhIjKlMN", "cRz1x_y 2AbCdEfGhIjKlM"} {
		t.Run(id, func(t *testing.T) {
			// given
			svc, _ := newTestService(t, false, "")

			// when
			err := svc.Register(t.Context(), spec.NewPushInstallation{ID: id, SessionToken: "token"})

			// then nothing is saved, because Register is never expected
			require.ErrorIs(t, err, ErrInvalidInstallation)
		})
	}
}

func TestSend_LooksNothingUpWhilePushIsOff(t *testing.T) {
	tests := []struct {
		name            string
		enabled         bool
		credentialsFile string
	}{
		{name: "switched off", enabled: false, credentialsFile: "credentials.json"},
		{name: "no credentials file", enabled: true, credentialsFile: ""},
		{name: "a credentials file that is missing", enabled: true, credentialsFile: "missing.json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, _ := newTestService(t, tt.enabled, tt.credentialsFile)

			// when
			svc.Send(t.Context(), []model.Notification{{ID: 1, UserID: uuid.New()}})

			// then no phone is looked up
			assert.Nil(t, svc.client.Load())
		})
	}
}
