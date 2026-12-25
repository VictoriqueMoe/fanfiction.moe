package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/auth/engine"
	"fanfiction.moe/internal/authctx"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/reserved"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/token"
	"fanfiction.moe/internal/twofactor"
	"fanfiction.moe/internal/user"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	Service interface {
		Register(c fiber.Ctx, req dto.RegisterRequest) (*dto.UserResponse, error)
		Login(c fiber.Ctx, req dto.LoginRequest, trustedDeviceToken string) (*LoginResult, error)
		CompleteTwoFactor(c fiber.Ctx, verification spec.TwoFactorVerification) (*TwoFactorSignIn, error)
		ConfirmTwoFactorEnrolment(c fiber.Ctx, confirmation spec.TwoFactorConfirmation) (*dto.TwoFactorRecoveryCodesResponse, error)
		Authenticate(c fiber.Ctx) (*model.User, error)
		Credential(c fiber.Ctx) (engine.Credential, error)
		Verify(ctx context.Context, credential engine.Credential) (*model.User, error)
		Logout(c fiber.Ctx) error
		LogoutEverywhere(ctx context.Context, userID uuid.UUID) error
		ForgotPassword(ctx context.Context, username string) error
		ResetPassword(ctx context.Context, token, newPassword string) error
		ChangePassword(c fiber.Ctx, userID uuid.UUID, req dto.ChangePasswordRequest) error
		RequestEmailChange(ctx context.Context, userID uuid.UUID, email string, password string) error
		SetEmail(ctx context.Context, userID uuid.UUID, email string) error
		MarkEmailVerified(ctx context.Context, userID uuid.UUID) error
		MarkEmailUnverified(ctx context.Context, userID uuid.UUID) error
		VerifyEmail(ctx context.Context, token string) error
		ResendVerification(ctx context.Context, userID uuid.UUID) error
	}

	service struct {
		userService    user.Service
		manager        *Manager
		settingsSvc    settings.Service
		inviteRepo     repository.InviteRepository
		userRepo       repository.UserRepository
		resetRepo      repository.PasswordResetRepository
		verifyRepo     repository.EmailVerificationRepository
		auditRepo      repository.AuditLogRepository
		emailSvc       email.Service
		identityFilter *contentfilter.Manager
		twoFactor      twofactor.Service
	}

	LoginResult struct {
		User           *dto.UserResponse
		ChallengeToken string
	}

	TwoFactorSignIn struct {
		User               *dto.UserResponse
		TrustedDeviceToken string
	}

	authentication struct {
		user *model.User
		err  error
	}

	verificationEmail struct {
		userID  uuid.UUID
		address string
		raw     string
		change  bool
	}
)

const (
	resetTokenTTL       = time.Hour
	verifyTokenTTL      = 24 * time.Hour
	authenticationLocal = "authentication"
)

var (
	validUsername = regexp.MustCompile(`^` + reserved.UsernameSource + `$`)
)

func NewService(
	userService user.Service,
	manager *Manager,
	settingsSvc settings.Service,
	inviteRepo repository.InviteRepository,
	userRepo repository.UserRepository,
	resetRepo repository.PasswordResetRepository,
	verifyRepo repository.EmailVerificationRepository,
	auditRepo repository.AuditLogRepository,
	emailSvc email.Service,
	identityFilter *contentfilter.Manager,
	twoFactor twofactor.Service,
) Service {
	return &service{
		twoFactor:      twoFactor,
		userService:    userService,
		manager:        manager,
		settingsSvc:    settingsSvc,
		inviteRepo:     inviteRepo,
		userRepo:       userRepo,
		resetRepo:      resetRepo,
		verifyRepo:     verifyRepo,
		auditRepo:      auditRepo,
		emailSvc:       emailSvc,
		identityFilter: identityFilter,
	}
}

func (s *service) Authenticate(c fiber.Ctx) (*model.User, error) {
	if known, ok := c.Locals(authenticationLocal).(authentication); ok {
		return known.user, known.err
	}

	credential, err := s.Credential(c)
	if err != nil {
		Remember(c, nil, err)

		return nil, err
	}

	user, err := s.Verify(c.Context(), credential)
	Remember(c, user, err)

	return user, err
}

func Remember(c fiber.Ctx, user *model.User, err error) {
	c.SetLocal(authenticationLocal, authentication{user: user, err: err})

	if user != nil {
		c.SetContext(authctx.WithUserID(c.Context(), user.ID))
	}
}

func CurrentUser(c fiber.Ctx) (*model.User, bool) {
	known, ok := c.Locals(authenticationLocal).(authentication)
	if !ok || known.err != nil {
		return nil, false
	}

	return known.user, true
}

func (s *service) Credential(c fiber.Ctx) (engine.Credential, error) {
	credential, err := s.manager.Credential(c)
	if err != nil {
		return engine.Credential{}, fmt.Errorf("read the credential: %w", err)
	}

	if credential.Token == "" {
		return engine.Credential{}, ErrNotSignedIn
	}

	return credential, nil
}

func (s *service) Verify(ctx context.Context, credential engine.Credential) (*model.User, error) {
	user, err := s.manager.User(ctx, credential)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrLoginExpired
	}

	if user.BannedAt != nil {
		if err := s.manager.Revoke(ctx, credential); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("user_id", user.ID.String()).Msg("login of a banned member not revoked")
		}

		return nil, ErrUserBanned
	}

	return user, nil
}

func (s *service) Logout(c fiber.Ctx) error {
	credential, err := s.manager.Credential(c)
	if err != nil {
		return fmt.Errorf("read the credential: %w", err)
	}

	if credential.Token != "" {
		user, authErr := s.Authenticate(c)

		if err := s.manager.Revoke(c.Context(), credential); err != nil {
			return err
		}

		if authErr == nil {
			s.manager.Disconnect(user.ID)
		}
	}

	return s.manager.Clear(c)
}

func (s *service) LogoutEverywhere(ctx context.Context, userID uuid.UUID) error {
	if err := s.manager.RevokeAll(ctx, userID); err != nil {
		return fmt.Errorf("log user %s out everywhere: %w", userID, err)
	}

	return nil
}

func (s *service) ConfirmTwoFactorEnrolment(c fiber.Ctx, confirmation spec.TwoFactorConfirmation) (*dto.TwoFactorRecoveryCodesResponse, error) {
	credential, err := s.Credential(c)
	if err != nil {
		return nil, err
	}

	confirmation.KeepToken = credential.Token

	recovery, err := s.twoFactor.ConfirmEnrolment(c.Context(), confirmation)
	if recovery != nil {
		s.manager.Disconnect(confirmation.UserID)
	}

	return recovery, err
}

func (s *service) audit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}

func (s *service) Register(c fiber.Ctx, req dto.RegisterRequest) (*dto.UserResponse, error) {
	ctx := c.Context()
	regType := s.settingsSvc.Get(ctx, config.SettingRegistrationType)

	switch regType {
	case "closed":
		return nil, ErrRegistrationDisabled
	case "invite":
		if req.InviteCode == "" {
			return nil, ErrInviteRequired
		}
		invite, err := s.inviteRepo.GetByCode(ctx, req.InviteCode)
		if err != nil {
			return nil, fmt.Errorf("check invite: %w", err)
		}
		if invite == nil || invite.UsedBy != nil {
			return nil, ErrInvalidInvite
		}
	}

	if !isValidUsername(req.Username) {
		return nil, ErrInvalidUsername
	}

	existing, err := s.userRepo.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("count users: %w", err)
	}

	if existing > 0 {
		if reserved.IsPathSegment(req.Username) {
			return nil, ErrReservedUsername
		}

		if reserved.IsUsername(req.Username) {
			return nil, user.ErrUsernameTaken
		}
	}

	address := normaliseEmail(req.Email)
	if !isValidEmail(address) {
		return nil, ErrInvalidEmail
	}

	inUse, err := s.userRepo.EmailInUse(ctx, spec.UserEmailFilter{Email: address, ExcludeUserID: uuid.Nil})
	if err != nil {
		return nil, fmt.Errorf("check email: %w", err)
	}
	if inUse {
		return nil, ErrEmailTaken
	}

	logger.Ctx(ctx).Debug().Str("username", req.Username).Msg("registering user")
	if req.DisplayName == "" {
		req.DisplayName = req.Username
	}

	if err := s.identityFilter.Check(ctx, req.Username, req.DisplayName); err != nil {
		return nil, err
	}

	if err := s.userService.CheckUsernameAvailable(ctx, req.Username); err != nil {
		return nil, err
	}

	account, err := s.userService.NewAccountSpec(ctx, req.Username, address, req.Password, req.DisplayName)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	registration := spec.NewRegistration{Account: account}

	raw := ""
	if !account.User.EmailVerified {
		raw, err = token.New()
		if err != nil {
			return nil, fmt.Errorf("generate verification token: %w", err)
		}

		registration.VerificationHash = token.Hash(raw)
		registration.VerificationExpiresAt = time.Now().Add(verifyTokenTTL)
	}

	if regType == "invite" {
		registration.InviteCode = req.InviteCode
	}

	created, err := s.userRepo.RegisterAccount(ctx, registration)
	if errors.Is(err, daoerr.ErrInviteUnavailable) {
		return nil, ErrInvalidInvite
	}
	if err != nil {
		return nil, err
	}

	if !account.User.EmailVerified {
		verification := verificationEmail{userID: created.ID, address: address, raw: raw}
		if err := s.sendVerificationEmail(ctx, verification); err != nil {
			logger.Ctx(ctx).Error().Err(err).Str("user_id", created.ID.String()).Msg("account created but the verification email was not sent; the member can resend it")
		}
	}

	if err := s.manager.Grant(c, spec.LoginGrant{UserID: created.ID, Remember: req.Remember}); err != nil {
		return nil, fmt.Errorf("sign in user %s after registering: %w", created.ID, err)
	}

	return created.ToResponse(), nil
}

func (s *service) Login(c fiber.Ctx, req dto.LoginRequest, trustedDeviceToken string) (*LoginResult, error) {
	ctx := c.Context()
	logger.Ctx(ctx).Debug().Str("username", req.Username).Msg("login attempt")
	userResp, err := s.userService.ValidateCredentials(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}

	if err := s.refuseBanned(ctx, userResp); err != nil {
		return nil, err
	}

	pending := spec.TwoFactorPending{UserID: userResp.ID, Remember: req.Remember, TrustedDeviceToken: trustedDeviceToken}

	challengeToken, err := s.twoFactor.Challenge(ctx, pending)
	if err != nil {
		return nil, fmt.Errorf("check the second factor of user %s: %w", userResp.ID, err)
	}

	if challengeToken != "" {
		return &LoginResult{User: userResp, ChallengeToken: challengeToken}, nil
	}

	if err := s.manager.Grant(c, spec.LoginGrant{UserID: userResp.ID, Remember: req.Remember}); err != nil {
		return nil, fmt.Errorf("sign in user %s: %w", userResp.ID, err)
	}

	return &LoginResult{User: userResp}, nil
}

func (s *service) CompleteTwoFactor(c fiber.Ctx, verification spec.TwoFactorVerification) (*TwoFactorSignIn, error) {
	ctx := c.Context()

	passed, err := s.twoFactor.Verify(ctx, verification)
	if err != nil {
		return nil, err
	}

	userResp, err := s.userService.GetByID(ctx, passed.UserID)
	if errors.Is(err, user.ErrUserNotFound) {
		return nil, fmt.Errorf("%w: %w", twofactor.ErrChallengeExpired, err)
	}
	if err != nil {
		return nil, fmt.Errorf("look up user %s after the second factor: %w", passed.UserID, err)
	}

	if err := s.refuseBanned(ctx, userResp); err != nil {
		return nil, err
	}

	if err := s.manager.Grant(c, spec.LoginGrant{UserID: userResp.ID, Remember: passed.Remember}); err != nil {
		return nil, fmt.Errorf("sign in user %s after the second factor: %w", userResp.ID, err)
	}

	return &TwoFactorSignIn{User: userResp, TrustedDeviceToken: passed.TrustedDeviceToken}, nil
}

func (s *service) refuseBanned(ctx context.Context, userResp *dto.UserResponse) error {
	if !userResp.Banned {
		return nil
	}

	s.audit(ctx, audit.NewEntry{
		ActorID:    userResp.ID,
		Action:     audit.ActionLoginBanned,
		TargetType: audit.TargetUser,
		TargetID:   userResp.ID.String(),
		Details:    "username=" + userResp.Username,
		SubjectID:  userResp.ID,
	})

	return ErrUserBanned
}

func (s *service) ForgotPassword(ctx context.Context, username string) error {
	if !s.emailSvc.Enabled(ctx) {
		return ErrEmailDisabled
	}

	usr, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if usr == nil || usr.Email == "" {
		return nil
	}

	raw, err := token.New()
	if err != nil {
		return fmt.Errorf("generate reset token: %w", err)
	}

	reset := spec.NewPasswordReset{
		TokenHash: token.Hash(raw),
		UserID:    usr.ID,
		ExpiresAt: time.Now().Add(resetTokenTTL),
	}

	if err := s.resetRepo.Issue(ctx, reset); err != nil {
		return fmt.Errorf("store reset token: %w", err)
	}

	subject, body, err := email.PasswordResetEmail(s.settingsSvc.Get(ctx, config.SettingSiteName), s.pageLink(ctx, "/reset-password#token="+raw))
	if err != nil {
		return err
	}

	if err := s.emailSvc.Send(ctx, usr.Email, subject, body); err != nil {
		return fmt.Errorf("send reset email: %w", err)
	}

	logger.Ctx(ctx).Info().Str("user_id", usr.ID.String()).Msg("password reset email sent")
	return nil
}

func (s *service) ResetPassword(ctx context.Context, presented, newPassword string) error {
	if presented == "" {
		return ErrInvalidResetToken
	}

	hash := token.Hash(presented)
	rec, err := s.resetRepo.GetByTokenHash(ctx, hash)
	if err != nil {
		return fmt.Errorf("get reset token: %w", err)
	}
	if rec == nil || rec.UsedAt != nil || time.Now().After(rec.ExpiresAt) {
		return ErrInvalidResetToken
	}

	passwordHash, err := s.userService.HashPassword(ctx, newPassword)
	if err != nil {
		return err
	}

	update := spec.PasswordUpdate{
		UserID:       rec.UserID,
		PasswordHash: passwordHash,
		TokenHash:    hash,
	}

	if err := s.userRepo.ResetPassword(ctx, update); err != nil {
		return err
	}

	s.manager.Disconnect(rec.UserID)

	return nil
}

func (s *service) ChangePassword(c fiber.Ctx, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	ctx := c.Context()

	current, err := s.manager.Credential(c)
	if err != nil {
		return fmt.Errorf("read the credential: %w", err)
	}

	if _, err := s.userService.CheckPassword(ctx, userID, req.OldPassword); err != nil {
		return err
	}

	passwordHash, err := s.userService.HashPassword(ctx, req.NewPassword)
	if err != nil {
		return err
	}

	if err := s.userRepo.SetPasswordHash(ctx, spec.UserPasswordHashUpdate{UserID: userID, PasswordHash: passwordHash}); err != nil {
		return fmt.Errorf("set password: %w", err)
	}

	othersRevoked := true
	if err := s.manager.RevokeOthers(ctx, userID, current); err != nil {
		othersRevoked = false
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to invalidate other sessions after password change")
	}

	s.audit(ctx, audit.NewEntry{
		ActorID:    userID,
		Action:     audit.ActionChangePassword,
		TargetType: audit.TargetUser,
		TargetID:   userID.String(),
		Details:    fmt.Sprintf("other_sessions_revoked=%t", othersRevoked),
		SubjectID:  userID,
	})

	return nil
}

func (s *service) RequestEmailChange(ctx context.Context, userID uuid.UUID, address string, password string) error {
	address = normaliseEmail(address)
	if !isValidEmail(address) {
		return ErrInvalidEmail
	}

	if !s.emailSvc.Enabled(ctx) {
		return ErrEmailChangeUnavailable
	}

	current, err := s.userService.CheckPassword(ctx, userID, password)
	if err != nil {
		return err
	}

	if strings.EqualFold(current.Email, address) {
		return ErrEmailUnchanged
	}

	inUse, err := s.userRepo.EmailInUse(ctx, spec.UserEmailFilter{Email: address, ExcludeUserID: userID})
	if err != nil {
		return fmt.Errorf("check email: %w", err)
	}
	if inUse {
		return ErrEmailTaken
	}

	raw, err := token.New()
	if err != nil {
		return fmt.Errorf("generate verification token: %w", err)
	}

	verification := spec.NewEmailVerification{
		TokenHash:    token.Hash(raw),
		UserID:       userID,
		PendingEmail: address,
		ExpiresAt:    time.Now().Add(verifyTokenTTL),
	}

	if err := s.verifyRepo.Issue(ctx, verification); err != nil {
		return fmt.Errorf("store verification token: %w", err)
	}

	if current.Email != "" {
		if err := s.notifyEmailChanged(ctx, current.Email, address); err != nil {
			return err
		}
	}

	return s.sendVerificationEmail(ctx, verificationEmail{userID: userID, address: address, raw: raw, change: true})
}

func (s *service) SetEmail(ctx context.Context, userID uuid.UUID, address string) error {
	address = normaliseEmail(address)
	if !isValidEmail(address) {
		return ErrInvalidEmail
	}

	inUse, err := s.userRepo.EmailInUse(ctx, spec.UserEmailFilter{Email: address, ExcludeUserID: userID})
	if err != nil {
		return fmt.Errorf("check email: %w", err)
	}
	if inUse {
		return ErrEmailTaken
	}

	previous, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if previous == nil {
		return ErrUserNotFound
	}

	if err := s.userRepo.SetEmail(ctx, spec.UserEmailUpdate{UserID: userID, Email: address}); err != nil {
		return fmt.Errorf("set email: %w", err)
	}

	if previous.Email != "" && previous.Email != address && s.emailSvc.Enabled(ctx) {
		if err := s.notifyEmailChanged(ctx, previous.Email, address); err != nil {
			return err
		}
	}

	return s.sendVerification(ctx, userID, address)
}

func (s *service) MarkEmailVerified(ctx context.Context, userID uuid.UUID) error {
	usr, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if usr == nil {
		return ErrUserNotFound
	}
	if usr.Email == "" {
		return ErrNoEmailAddress
	}
	if usr.EmailVerified {
		return ErrEmailAlreadyVerified
	}

	return s.userRepo.SetEmailVerified(ctx, spec.UserEmailVerification{UserID: userID, Verified: true})
}

func (s *service) MarkEmailUnverified(ctx context.Context, userID uuid.UUID) error {
	usr, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if usr == nil {
		return ErrUserNotFound
	}
	if usr.Email == "" {
		return ErrNoEmailAddress
	}
	if !usr.EmailVerified {
		return ErrEmailNotVerified
	}

	return s.userRepo.SetEmailVerified(ctx, spec.UserEmailVerification{UserID: userID, Verified: false})
}

func (s *service) notifyEmailChanged(ctx context.Context, previousEmail, newEmail string) error {
	subject, body, err := email.EmailChangedEmail(s.settingsSvc.Get(ctx, config.SettingSiteName), newEmail, s.pageLink(ctx, "/forgot-password"))
	if err != nil {
		return err
	}

	if err := s.emailSvc.Send(ctx, previousEmail, subject, body); err != nil {
		return fmt.Errorf("alert the previous email address: %w", err)
	}

	return nil
}

func (s *service) VerifyEmail(ctx context.Context, presented string) error {
	if presented == "" {
		return ErrInvalidVerificationToken
	}

	hash := token.Hash(presented)
	rec, err := s.verifyRepo.GetByTokenHash(ctx, hash)
	if err != nil {
		return fmt.Errorf("get verification token: %w", err)
	}
	if rec == nil || rec.UsedAt != nil || time.Now().After(rec.ExpiresAt) {
		return ErrInvalidVerificationToken
	}

	confirmation := spec.UserEmailConfirmation{UserID: rec.UserID, TokenHash: hash, PendingEmail: rec.PendingEmail}

	if rec.PendingEmail == "" {
		return s.userRepo.ConfirmEmailVerification(ctx, confirmation)
	}

	return s.confirmEmailChange(ctx, confirmation, rec.CurrentEmail)
}

func (s *service) confirmEmailChange(ctx context.Context, confirmation spec.UserEmailConfirmation, previousEmail string) error {
	inUse, err := s.userRepo.EmailInUse(ctx, spec.UserEmailFilter{Email: confirmation.PendingEmail, ExcludeUserID: confirmation.UserID})
	if err != nil {
		return fmt.Errorf("check email: %w", err)
	}
	if inUse {
		return ErrEmailTaken
	}

	if err := s.userRepo.ConfirmEmailVerification(ctx, confirmation); err != nil {
		return err
	}

	s.audit(ctx, audit.NewEntry{
		ActorID:    confirmation.UserID,
		Action:     audit.ActionChangeEmail,
		TargetType: audit.TargetUser,
		TargetID:   confirmation.UserID.String(),
		Details:    audit.ChangeDetails(previousEmail, confirmation.PendingEmail),
		SubjectID:  confirmation.UserID,
	})

	return nil
}

func (s *service) ResendVerification(ctx context.Context, userID uuid.UUID) error {
	usr, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if usr == nil {
		return ErrUserNotFound
	}
	if usr.Email == "" {
		return ErrNoEmailAddress
	}
	if usr.EmailVerified {
		return ErrEmailAlreadyVerified
	}

	return s.sendVerification(ctx, userID, usr.Email)
}

func (s *service) sendVerification(ctx context.Context, userID uuid.UUID, address string) error {
	raw, err := token.New()
	if err != nil {
		return fmt.Errorf("generate verification token: %w", err)
	}

	verification := spec.NewEmailVerification{
		TokenHash: token.Hash(raw),
		UserID:    userID,
		ExpiresAt: time.Now().Add(verifyTokenTTL),
	}

	if err := s.verifyRepo.Issue(ctx, verification); err != nil {
		return fmt.Errorf("store verification token: %w", err)
	}

	return s.sendVerificationEmail(ctx, verificationEmail{userID: userID, address: address, raw: raw})
}

func (s *service) sendVerificationEmail(ctx context.Context, verification verificationEmail) error {
	subject, body, err := email.VerificationEmail(email.VerificationEmailData{
		SiteName: s.settingsSvc.Get(ctx, config.SettingSiteName),
		LinkURL:  s.pageLink(ctx, "/verify-email#token="+verification.raw),
		Change:   verification.change,
	})
	if err != nil {
		return err
	}

	if err := s.emailSvc.Send(ctx, verification.address, subject, body); err != nil {
		return fmt.Errorf("send verification email to user %s: %w", verification.userID, err)
	}

	return nil
}

func (s *service) pageLink(ctx context.Context, path string) string {
	return strings.TrimRight(s.settingsSvc.Get(ctx, config.SettingBaseURL), "/") + path
}

func normaliseEmail(address string) string {
	return strings.ToLower(strings.TrimSpace(address))
}

func isValidEmail(address string) bool {
	if address == "" || len(address) > 254 {
		return false
	}

	addr, err := mail.ParseAddress(address)
	if err != nil {
		return false
	}

	return addr.Address == address
}

func isValidUsername(username string) bool {
	if len(username) < 3 || len(username) > 30 {
		return false
	}
	return validUsername.MatchString(username)
}
