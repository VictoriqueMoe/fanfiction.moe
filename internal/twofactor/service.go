package twofactor

import (
	"context"
	"crypto/cipher"
	"errors"
	"fmt"
	"strings"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/token"
	"fanfiction.moe/internal/user"

	"github.com/google/uuid"
)

const (
	ChallengeCookieName     = "ffm_2fa"
	ChallengeTTL            = 5 * time.Minute
	MaxChallengeAttempts    = 5
	TrustedDeviceCookieName = "ffm_trusted_device"
	TrustedDeviceTTL        = 30 * 24 * time.Hour
)

type (
	Service interface {
		Challenge(ctx context.Context, pending spec.TwoFactorPending) (string, error)
		Status(ctx context.Context, userID uuid.UUID) (*dto.TwoFactorStatusResponse, error)
		BeginEnrolment(ctx context.Context, start spec.TwoFactorEnrolmentStart) (*dto.TwoFactorEnrolmentResponse, error)
		ConfirmEnrolment(ctx context.Context, confirmation spec.TwoFactorConfirmation) (*dto.TwoFactorRecoveryCodesResponse, error)
		Disable(ctx context.Context, entry spec.TwoFactorCodeEntry) error
		ChallengeOwner(ctx context.Context, challengeToken string) (*Owner, error)
		Verify(ctx context.Context, verification spec.TwoFactorVerification) (*Passed, error)
	}

	Passed struct {
		UserID             uuid.UUID
		Remember           bool
		TrustedDeviceToken string
	}

	Owner struct {
		UserID   uuid.UUID
		Username string
	}

	service struct {
		twoFactor repository.TwoFactorRepository
		users     user.Service
		settings  settings.Service
		auditLog  repository.AuditLogRepository
		sessions  *session.Manager
		sealer    cipher.AEAD
		now       func() time.Time
	}
)

func NewService(twoFactorRepo repository.TwoFactorRepository, users user.Service, settingsSvc settings.Service, auditLog repository.AuditLogRepository, sessions *session.Manager, encryptionKey string) (Service, error) {
	sealer, err := newSealer(encryptionKey)
	if err != nil {
		return nil, err
	}

	return &service{
		twoFactor: twoFactorRepo,
		users:     users,
		settings:  settingsSvc,
		auditLog:  auditLog,
		sessions:  sessions,
		sealer:    sealer,
		now:       time.Now,
	}, nil
}

func (s *service) enabled(ctx context.Context, userID uuid.UUID) (bool, error) {
	current, err := s.twoFactor.GetTOTP(ctx, userID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check whether user %s has two-factor authentication on: %w", userID, err)
	}

	return current.Enabled(), nil
}

func (s *service) Challenge(ctx context.Context, pending spec.TwoFactorPending) (string, error) {
	enabled, err := s.enabled(ctx, pending.UserID)
	if err != nil {
		return "", err
	}

	if !enabled {
		return "", nil
	}

	trusted, err := s.deviceTrusted(ctx, pending)
	if err != nil {
		return "", err
	}

	if trusted {
		logger.Ctx(ctx).Info().Str("user_id", pending.UserID.String()).Msg("two-factor skipped on a trusted device")

		return "", nil
	}

	drawn, err := token.New()
	if err != nil {
		return "", fmt.Errorf("draw a two-factor challenge token: %w", err)
	}

	challenge := spec.NewTwoFactorChallenge{
		TokenHash: token.Hash(drawn),
		UserID:    pending.UserID,
		Remember:  pending.Remember,
		ExpiresAt: s.now().Add(ChallengeTTL),
	}

	if err := s.twoFactor.CreateChallenge(ctx, challenge); err != nil {
		return "", fmt.Errorf("store the two-factor challenge for user %s: %w", pending.UserID, err)
	}

	logger.Ctx(ctx).Info().Str("user_id", pending.UserID.String()).Msg("two-factor challenge issued")

	return drawn, nil
}

func (s *service) Status(ctx context.Context, userID uuid.UUID) (*dto.TwoFactorStatusResponse, error) {
	enabled, err := s.enabled(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &dto.TwoFactorStatusResponse{Enabled: enabled}, nil
}

func (s *service) BeginEnrolment(ctx context.Context, start spec.TwoFactorEnrolmentStart) (*dto.TwoFactorEnrolmentResponse, error) {
	account, err := s.users.CheckPassword(ctx, start.UserID, start.CurrentPassword)
	if err != nil {
		return nil, err
	}

	secret, err := GenerateSecret()
	if err != nil {
		return nil, err
	}

	enrolment := spec.TwoFactorEnrolment{
		UserID:       start.UserID,
		SealedSecret: s.sealer.Seal(nil, nil, []byte(secret), start.UserID[:]),
	}

	_, err = s.twoFactor.BeginTOTP(ctx, enrolment)
	if errors.Is(err, daoerr.ErrConflict) {
		return nil, fmt.Errorf("%w: %w", ErrAlreadyEnabled, err)
	}
	if err != nil {
		return nil, fmt.Errorf("begin two-factor enrolment of user %s: %w", start.UserID, err)
	}

	issuer := s.settings.Get(ctx, config.SettingSiteName)

	logger.Ctx(ctx).Info().Str("user_id", start.UserID.String()).Msg("two-factor enrolment started")

	return &dto.TwoFactorEnrolmentResponse{Secret: secret, URI: URI(issuer, account.Username, secret)}, nil
}

func (s *service) ConfirmEnrolment(ctx context.Context, confirmation spec.TwoFactorConfirmation) (*dto.TwoFactorRecoveryCodesResponse, error) {
	userID := confirmation.UserID

	current, err := s.twoFactor.GetTOTP(ctx, userID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrNotEnrolling, err)
	}
	if err != nil {
		return nil, fmt.Errorf("read the two-factor enrolment of user %s: %w", userID, err)
	}

	if current.Enabled() {
		return nil, ErrNotEnrolling
	}

	secret, err := s.open(current)
	if err != nil {
		return nil, err
	}

	step, matched := Match(secret, confirmation.Code, s.now())
	if !matched {
		return nil, ErrInvalidCode
	}

	codes := GenerateRecoveryCodes()

	hashes := make([]string, 0, len(codes))
	for _, code := range codes {
		hashes = append(hashes, RecoveryCodeHash(code))
	}

	_, err = s.twoFactor.Activate(ctx, spec.TwoFactorActivation{UserID: userID, Step: step, CodeHashes: hashes, KeepToken: confirmation.KeepToken})
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCode, err)
	}
	if err != nil {
		return nil, fmt.Errorf("confirm the two-factor enrolment of user %s: %w", userID, err)
	}

	s.sessions.Disconnect(userID)

	logger.Ctx(ctx).Info().Str("user_id", userID.String()).Msg("two-factor authentication turned on, other sessions revoked")

	response := dto.TwoFactorRecoveryCodesResponse{RecoveryCodes: codes}

	return &response, s.record(ctx, userID, audit.ActionTwoFactorEnabled)
}

func (s *service) Disable(ctx context.Context, entry spec.TwoFactorCodeEntry) error {
	current, err := s.twoFactor.GetTOTP(ctx, entry.UserID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return fmt.Errorf("%w: %w", ErrNotEnabled, err)
	}
	if err != nil {
		return fmt.Errorf("read the two-factor secret of user %s: %w", entry.UserID, err)
	}

	if !current.Enabled() {
		return ErrNotEnabled
	}

	accepted, err := s.codeAccepted(ctx, current, entry.Code)
	if err != nil {
		return err
	}

	if !accepted {
		return ErrInvalidCode
	}

	err = s.twoFactor.DeleteTOTP(ctx, entry.UserID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return fmt.Errorf("%w: %w", ErrNotEnabled, err)
	}
	if err != nil {
		return fmt.Errorf("turn off two-factor authentication for user %s: %w", entry.UserID, err)
	}

	logger.Ctx(ctx).Info().Str("user_id", entry.UserID.String()).Msg("two-factor authentication turned off")

	return s.record(ctx, entry.UserID, audit.ActionTwoFactorDisabled)
}

func (s *service) ChallengeOwner(ctx context.Context, challengeToken string) (*Owner, error) {
	challenge, err := s.twoFactor.GetLiveChallenge(ctx, token.Hash(challengeToken))
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrChallengeExpired, err)
	}
	if err != nil {
		return nil, fmt.Errorf("read the two-factor challenge: %w", err)
	}

	return &Owner{UserID: challenge.UserID, Username: challenge.Username}, nil
}

func (s *service) Verify(ctx context.Context, verification spec.TwoFactorVerification) (*Passed, error) {
	tokenHash := token.Hash(verification.ChallengeToken)

	challenge, err := s.twoFactor.AttemptChallenge(ctx, spec.TwoFactorChallengeAttempt{TokenHash: tokenHash, MaxAttempts: MaxChallengeAttempts})
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrChallengeExpired, err)
	}
	if err != nil {
		return nil, fmt.Errorf("claim a two-factor attempt: %w", err)
	}

	current, err := s.enabledSecret(ctx, challenge.UserID)
	if err != nil {
		return nil, s.abandon(ctx, tokenHash, err)
	}

	accepted, err := s.codeAccepted(ctx, current, verification.Code)
	if err != nil {
		return nil, err
	}

	if !accepted {
		return nil, s.refuseCode(ctx, *challenge)
	}

	_, err = s.twoFactor.ConsumeChallenge(ctx, tokenHash)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrChallengeExpired, err)
	}
	if err != nil {
		return nil, fmt.Errorf("spend the two-factor challenge of user %s: %w", challenge.UserID, err)
	}

	logger.Ctx(ctx).Info().Str("user_id", challenge.UserID.String()).Msg("two-factor code accepted")

	passed := Passed{UserID: challenge.UserID, Remember: challenge.Remember}

	if !verification.TrustDevice {
		return &passed, nil
	}

	passed.TrustedDeviceToken, err = s.trustDevice(ctx, challenge.UserID)
	if err != nil {
		return nil, err
	}

	return &passed, nil
}

func (s *service) open(current *model.UserTOTP) (string, error) {
	opened, err := s.sealer.Open(nil, nil, current.SealedSecret, current.UserID[:])
	if err != nil {
		return "", fmt.Errorf("%w: user %s: %w", ErrSealedSecret, current.UserID, err)
	}

	return string(opened), nil
}

func (s *service) deviceTrusted(ctx context.Context, pending spec.TwoFactorPending) (bool, error) {
	if pending.TrustedDeviceToken == "" {
		return false, nil
	}

	check := spec.TwoFactorTrustedDeviceCheck{TokenHash: token.Hash(pending.TrustedDeviceToken), UserID: pending.UserID}

	trusted, err := s.twoFactor.TrustedDeviceLive(ctx, check)
	if err != nil {
		return false, fmt.Errorf("check whether user %s trusts this device: %w", pending.UserID, err)
	}

	return trusted, nil
}

func (s *service) trustDevice(ctx context.Context, userID uuid.UUID) (string, error) {
	drawn, err := token.New()
	if err != nil {
		return "", fmt.Errorf("draw a trusted device token: %w", err)
	}

	device := spec.NewTwoFactorTrustedDevice{TokenHash: token.Hash(drawn), UserID: userID, ExpiresAt: s.now().Add(TrustedDeviceTTL)}

	err = s.twoFactor.CreateTrustedDevice(ctx, device)
	if errors.Is(err, daoerr.ErrNotFound) {
		return "", fmt.Errorf("%w: %w", ErrChallengeExpired, err)
	}
	if err != nil {
		return "", fmt.Errorf("trust a device for user %s: %w", userID, err)
	}

	logger.Ctx(ctx).Info().Str("user_id", userID.String()).Msg("device trusted for two-factor")

	return drawn, nil
}

func (s *service) enabledSecret(ctx context.Context, userID uuid.UUID) (*model.UserTOTP, error) {
	current, err := s.twoFactor.GetTOTP(ctx, userID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrChallengeExpired, err)
	}
	if err != nil {
		return nil, fmt.Errorf("read the two-factor secret of user %s: %w", userID, err)
	}

	if !current.Enabled() {
		return nil, ErrChallengeExpired
	}

	return current, nil
}

func (s *service) abandon(ctx context.Context, tokenHash string, cause error) error {
	if !errors.Is(cause, ErrChallengeExpired) {
		return cause
	}

	if _, err := s.twoFactor.ConsumeChallenge(ctx, tokenHash); err != nil && !errors.Is(err, daoerr.ErrNotFound) {
		return fmt.Errorf("spend the abandoned two-factor challenge: %w", err)
	}

	return cause
}

func (s *service) codeAccepted(ctx context.Context, current *model.UserTOTP, presented string) (bool, error) {
	if !wellFormedCode(strings.ReplaceAll(presented, " ", "")) {
		return s.recoveryCodeAccepted(ctx, current.UserID, presented)
	}

	secret, err := s.open(current)
	if err != nil {
		return false, err
	}

	step, matched := Match(secret, presented, s.now())
	if !matched {
		return false, nil
	}

	err = s.twoFactor.UseTOTPStep(ctx, spec.TwoFactorStepUse{UserID: current.UserID, Step: step})
	if errors.Is(err, daoerr.ErrConflict) {
		logger.Ctx(ctx).Info().Str("user_id", current.UserID.String()).Msg("two-factor code replayed")

		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("use the two-factor code of user %s: %w", current.UserID, err)
	}

	return true, nil
}

func (s *service) recoveryCodeAccepted(ctx context.Context, userID uuid.UUID, presented string) (bool, error) {
	err := s.twoFactor.UseRecoveryCode(ctx, spec.TwoFactorRecoveryCodeUse{UserID: userID, CodeHash: RecoveryCodeHash(presented)})
	if errors.Is(err, daoerr.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("use a two-factor recovery code of user %s: %w", userID, err)
	}

	logger.Ctx(ctx).Info().Str("user_id", userID.String()).Msg("two-factor recovery code used")

	return true, nil
}

func (s *service) refuseCode(ctx context.Context, challenge model.TwoFactorChallenge) error {
	logger.Ctx(ctx).Info().Str("user_id", challenge.UserID.String()).Int("attempts", challenge.Attempts).Msg("two-factor code refused")

	if challenge.Attempts < MaxChallengeAttempts {
		return ErrInvalidCode
	}

	if _, err := s.twoFactor.ConsumeChallenge(ctx, challenge.TokenHash); err != nil && !errors.Is(err, daoerr.ErrNotFound) {
		return fmt.Errorf("spend the used-up two-factor challenge of user %s: %w", challenge.UserID, err)
	}

	return ErrInvalidCode
}

func (s *service) record(ctx context.Context, userID uuid.UUID, action audit.Action) error {
	logged := audit.NewEntry{
		ActorID:    userID,
		Action:     action,
		TargetType: audit.TargetUser,
		TargetID:   userID.String(),
		SubjectID:  userID,
	}

	if err := s.auditLog.Create(ctx, logged); err != nil {
		return fmt.Errorf("%w: %w", ErrNotAudited, err)
	}

	return nil
}
