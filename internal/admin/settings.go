package admin

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
)

func (s *service) GetSettings(ctx context.Context) (*dto.SettingsResponse, error) {
	all := s.settingsSvc.GetAll(ctx)

	result := make(map[string]string, len(all))
	for k, v := range all {
		if def, ok := config.SettingByKey(k); ok && def.Secret && v != "" {
			result[string(k)] = config.SecretMask
			continue
		}
		result[string(k)] = v
	}

	return &dto.SettingsResponse{Settings: result}, nil
}

func (s *service) UpdateSettings(ctx context.Context, actorID uuid.UUID, settings map[string]string) error {
	current := s.settingsSvc.GetAll(ctx)

	typed := make(map[config.SiteSettingKey]string, len(settings))
	for k, v := range settings {
		key := config.SiteSettingKey(k)

		def, ok := config.SettingByKey(key)
		if !ok {
			continue
		}

		if def.Secret && v == config.SecretMask {
			continue
		}

		typed[key] = v
	}

	if err := requirePasswordForNewSMTPHost(current, typed); err != nil {
		return err
	}

	changedKeys := make([]string, 0, len(typed))
	for k, v := range typed {
		if current[k] != v {
			changedKeys = append(changedKeys, string(k))
		}
	}
	slices.Sort(changedKeys)

	if err := s.settingsSvc.SetMultiple(ctx, typed, actorID); err != nil {
		return fmt.Errorf("update settings: %w", err)
	}

	details := fmt.Sprintf("changed %d of %d submitted settings", len(changedKeys), len(settings))
	s.auditDetails(ctx, actorID, audit.ActionUpdateSettings, audit.TargetSettings, strings.Join(changedKeys, ","), details)

	return nil
}

func requirePasswordForNewSMTPHost(current, submitted map[config.SiteSettingKey]string) error {
	host, hostSubmitted := submitted[config.SettingSMTPHost.Key]
	if !hostSubmitted || host == current[config.SettingSMTPHost.Key] {
		return nil
	}

	if _, passwordSubmitted := submitted[config.SettingSMTPPassword.Key]; passwordSubmitted {
		return nil
	}

	if current[config.SettingSMTPPassword.Key] == "" {
		return nil
	}

	return &settings.RejectedError{Err: ErrSMTPPasswordRequired}
}

func (s *service) SendTestEmail(ctx context.Context, actorID uuid.UUID) error {
	actor, err := s.userRepo.GetByID(ctx, actorID)
	if err != nil {
		return fmt.Errorf("get actor: %w", err)
	}
	if actor == nil {
		return ErrUserNotFound
	}
	if actor.Email == "" {
		return ErrNoEmailAddress
	}

	subject, body, err := email.TestEmail(s.settingsSvc.Get(ctx, config.SettingSiteName))
	if err != nil {
		return err
	}

	if err := s.emailSvc.SendTest(ctx, actor.Email, subject, body); err != nil {
		return fmt.Errorf("send test email: %w", err)
	}

	s.audit(ctx, actorID, audit.ActionSendTestEmail, audit.TargetSettings, "")
	return nil
}
