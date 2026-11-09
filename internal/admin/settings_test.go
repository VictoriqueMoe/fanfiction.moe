package admin

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetSettings_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.settingsSvc.EXPECT().GetAll(mock.Anything).Return(map[config.SiteSettingKey]string{
		config.SettingSiteName.Key: "fanfiction.moe",
	})

	// when
	got, err := svc.GetSettings(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, "fanfiction.moe", got.Settings[string(config.SettingSiteName.Key)])
}

func TestGetSettings_MasksSecrets(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.settingsSvc.EXPECT().GetAll(mock.Anything).Return(map[config.SiteSettingKey]string{
		config.SettingSMTPPassword.Key:       "hunter2",
		config.SettingTurnstileSecretKey.Key: "",
		config.SettingSMTPHost.Key:           "mail.example.com",
	})

	// when
	got, err := svc.GetSettings(context.Background())

	// then a set secret is masked, an unset one stays visibly empty
	require.NoError(t, err)
	assert.Equal(t, config.SecretMask, got.Settings[string(config.SettingSMTPPassword.Key)])
	assert.Empty(t, got.Settings[string(config.SettingTurnstileSecretKey.Key)])
	assert.Equal(t, "mail.example.com", got.Settings[string(config.SettingSMTPHost.Key)])
	assert.NotContains(t, got.Settings, "hunter2")
}

func TestUpdateSettings_SecretsAndAudit(t *testing.T) {
	// given an admin who changes the site name, leaves the masked password alone and sends an unknown key
	svc, m := newTestService(t)
	actor := uuid.New()
	m.settingsSvc.EXPECT().GetAll(mock.Anything).Return(map[config.SiteSettingKey]string{
		config.SettingSiteName.Key:     "old name",
		config.SettingSMTPPassword.Key: "hunter2",
	})
	m.settingsSvc.EXPECT().SetMultiple(mock.Anything, map[config.SiteSettingKey]string{
		config.SettingSiteName.Key: "new name",
	}, actor).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    actor,
		Action:     audit.ActionUpdateSettings,
		TargetType: audit.TargetSettings,
		TargetID:   string(config.SettingSiteName.Key),
		Details:    "changed 1 of 3 submitted settings",
	}).Return(nil)

	// when
	err := svc.UpdateSettings(context.Background(), actor, map[string]string{
		string(config.SettingSiteName.Key):     "new name",
		string(config.SettingSMTPPassword.Key): config.SecretMask,
		"not_a_setting":                        "x",
	})

	// then the stored password is untouched and the audit names keys, never values
	require.NoError(t, err)
}

func TestUpdateSettings_ANewSMTPHostNeedsThePasswordAgain(t *testing.T) {
	stored := map[config.SiteSettingKey]string{"smtp_host": "mail.example.com", "smtp_password": "hunter2"}

	tests := []struct {
		name      string
		stored    map[config.SiteSettingKey]string
		submitted map[string]string
		wantSaved bool
	}{
		{name: "a new host with the mask is refused", stored: stored, submitted: map[string]string{"smtp_host": "evil.example.com", "smtp_password": config.SecretMask}},
		{name: "a new host without any password field is refused", stored: stored, submitted: map[string]string{"smtp_host": "evil.example.com"}},
		{name: "a new host with the password typed again is saved", stored: stored, submitted: map[string]string{"smtp_host": "new.example.com", "smtp_password": "hunter2"}, wantSaved: true},
		{name: "the same host with the mask is saved", stored: stored, submitted: map[string]string{"smtp_host": "mail.example.com", "smtp_password": config.SecretMask}, wantSaved: true},
		{name: "a new host with no stored password is saved", stored: map[config.SiteSettingKey]string{"smtp_host": "mail.example.com"}, submitted: map[string]string{"smtp_host": "new.example.com"}, wantSaved: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			actor := uuid.New()
			m.settingsSvc.EXPECT().GetAll(mock.Anything).Return(tc.stored)
			if tc.wantSaved {
				m.settingsSvc.EXPECT().SetMultiple(mock.Anything, mock.Anything, actor).Return(nil)
				m.auditRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
			}

			// when
			err := svc.UpdateSettings(context.Background(), actor, tc.submitted)

			// then
			if tc.wantSaved {
				require.NoError(t, err)
				return
			}

			rejected, ok := errors.AsType[*settings.RejectedError](err)
			require.True(t, ok)
			assert.ErrorIs(t, rejected, ErrSMTPPasswordRequired)
		})
	}
}

func TestUpdateSettings_Error(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.settingsSvc.EXPECT().GetAll(mock.Anything).Return(map[config.SiteSettingKey]string{})
	m.settingsSvc.EXPECT().SetMultiple(mock.Anything, mock.Anything, mock.Anything).Return(errors.New("boom"))

	// when
	err := svc.UpdateSettings(context.Background(), uuid.New(), map[string]string{string(config.SettingSiteName.Key): "x"})

	// then the strict audit mock sees nothing written
	require.Error(t, err)
}

func TestSendTestEmail_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	m.userRepo.EXPECT().GetByID(mock.Anything, actor).Return(&model.User{ID: actor, Email: "admin@example.com"}, nil)
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
	m.emailSvc.EXPECT().SendTest(mock.Anything, "admin@example.com", "Test email from fanfiction.moe", mock.Anything).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionSendTestEmail, TargetType: audit.TargetSettings}).Return(nil)

	// when
	err := svc.SendTestEmail(context.Background(), actor)

	// then
	require.NoError(t, err)
}

func TestSendTestEmail_NoEmailAddress(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	m.userRepo.EXPECT().GetByID(mock.Anything, actor).Return(&model.User{ID: actor}, nil)

	// when
	err := svc.SendTestEmail(context.Background(), actor)

	// then
	assert.ErrorIs(t, err, ErrNoEmailAddress)
}

func TestSendTestEmail_SendError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	m.userRepo.EXPECT().GetByID(mock.Anything, actor).Return(&model.User{ID: actor, Email: "admin@example.com"}, nil)
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
	m.emailSvc.EXPECT().SendTest(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("smtp down"))

	// when
	err := svc.SendTestEmail(context.Background(), actor)

	// then
	require.Error(t, err)
}

func TestGetAuditLog_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	page := bounds.NewPage(50, 0)
	m.auditRepo.EXPECT().List(mock.Anything, spec.AuditLogListing{Action: audit.ActionBanUser, Page: page}).Return([]audit.Entry{
		{ID: 7, ActorName: "Mod", Action: audit.ActionBanUser, Details: "spam"},
	}, 1, nil)

	// when
	got, err := svc.GetAuditLog(context.Background(), audit.ActionBanUser, page)

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, got.Total)
	require.Len(t, got.Entries, 1)
	assert.Equal(t, "Mod", got.Entries[0].ActorName)
	assert.Equal(t, "spam", got.Entries[0].Details)
}

func TestGetAuditLog_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.auditRepo.EXPECT().List(mock.Anything, mock.Anything).Return(nil, 0, errors.New("boom"))

	// when
	_, err := svc.GetAuditLog(context.Background(), "", bounds.NewPage(50, 0))

	// then
	require.Error(t, err)
}
