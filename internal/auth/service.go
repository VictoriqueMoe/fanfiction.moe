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
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/token"
	"fanfiction.moe/internal/twofactor"
	"fanfiction.moe/internal/user"

	"github.com/google/uuid"
)

type (
	Service interface {
		Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, string, error)
		Login(ctx context.Context, req dto.LoginRequest, trustedDeviceToken string) (*LoginResult, error)
		CompleteTwoFactor(ctx context.Context, verification spec.TwoFactorVerification) (*TwoFactorSignIn, error)
		Authenticate(ctx context.Context, token string) (model.SessionAuthState, error)
		ForgotPassword(ctx context.Context, username string) error
		ResetPassword(ctx context.Context, token, newPassword string) error
		SetEmail(ctx context.Context, userID uuid.UUID, email string, password string) error
		SetEmailForUser(ctx context.Context, userID uuid.UUID, email string) error
		MarkEmailVerified(ctx context.Context, userID uuid.UUID) error
		MarkEmailUnverified(ctx context.Context, userID uuid.UUID) error
		VerifyEmail(ctx context.Context, token string) error
		ResendVerification(ctx context.Context, userID uuid.UUID) error
	}

	service struct {
		userService    user.Service
		session        *session.Manager
		sessionRepo    repository.SessionRepository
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
		SessionToken   string
		ChallengeToken string
	}

	TwoFactorSignIn struct {
		User               *dto.UserResponse
		SessionToken       string
		Remember           bool
		TrustedDeviceToken string
	}

	verificationLetter struct {
		userID  uuid.UUID
		address string
		raw     string
		change  bool
	}
)

const (
	resetTokenTTL  = time.Hour
	verifyTokenTTL = 24 * time.Hour
)

var (
	validUsername    = regexp.MustCompile(`^` + reserved.UsernameSource + `$`)
	reservedPatterns = []string{"fanfictionmoe", "fanfiction-moe", "fanfiction_moe", "administrator", "moderator", "wrangler"}
)

func isReservedUsername(username string) bool {
	lower := strings.ToLower(username)
	for _, pattern := range reservedPatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

func NewService(
	userService user.Service,
	sessionMgr *session.Manager,
	sessionRepo repository.SessionRepository,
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
		session:        sessionMgr,
		sessionRepo:    sessionRepo,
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

func (s *service) audit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}

func changeDetails(previous, next string) string {
	if previous == "" {
		return next
	}

	return fmt.Sprintf("%s -> %s", previous, next)
}

func (s *service) Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, string, error) {
	regType := s.settingsSvc.Get(ctx, config.SettingRegistrationType)

	switch regType {
	case "closed":
		return nil, "", ErrRegistrationDisabled
	case "invite":
		if req.InviteCode == "" {
			return nil, "", ErrInviteRequired
		}
		invite, err := s.inviteRepo.GetByCode(ctx, req.InviteCode)
		if err != nil {
			return nil, "", fmt.Errorf("check invite: %w", err)
		}
		if invite == nil || invite.UsedBy != nil {
			return nil, "", ErrInvalidInvite
		}
	}

	if !isValidUsername(req.Username) {
		return nil, "", ErrInvalidUsername
	}

	if reserved.IsPathSegment(req.Username) {
		return nil, "", ErrReservedUsername
	}

	if isReservedUsername(req.Username) {
		return nil, "", user.ErrUsernameTaken
	}

	address := normalizeEmail(req.Email)
	if !isValidEmail(address) {
		return nil, "", ErrInvalidEmail
	}

	inUse, err := s.userRepo.EmailInUse(ctx, spec.UserEmailFilter{Email: address, ExcludeUserID: uuid.Nil})
	if err != nil {
		return nil, "", fmt.Errorf("check email: %w", err)
	}
	if inUse {
		return nil, "", ErrEmailTaken
	}

	logger.Ctx(ctx).Debug().Str("username", req.Username).Msg("registering user")
	if req.DisplayName == "" {
		req.DisplayName = req.Username
	}

	if err := s.identityFilter.Check(ctx, req.Username, req.DisplayName); err != nil {
		return nil, "", err
	}

	if err := s.userService.CheckUsernameAvailable(ctx, req.Username); err != nil {
		return nil, "", err
	}

	account, err := s.userService.NewAccountSpec(ctx, req.Username, address, req.Password, req.DisplayName)
	if err != nil {
		return nil, "", fmt.Errorf("create user: %w", err)
	}

	sessionToken, sessionExpiresAt, err := s.session.Issue(ctx, req.Remember)
	if err != nil {
		return nil, "", fmt.Errorf("create session: %w", err)
	}

	registration := spec.NewRegistration{
		Account:          account,
		SessionToken:     sessionToken,
		SessionExpiresAt: sessionExpiresAt,
	}

	raw := ""
	if !account.User.EmailVerified {
		raw, err = token.New()
		if err != nil {
			return nil, "", fmt.Errorf("generate verification token: %w", err)
		}

		registration.VerificationHash = token.Hash(raw)
		registration.VerificationExpiresAt = time.Now().Add(verifyTokenTTL)
	}

	if regType == "invite" {
		registration.InviteCode = req.InviteCode
	}

	created, err := s.userRepo.RegisterAccount(ctx, registration)
	if errors.Is(err, daoerr.ErrInviteUnavailable) {
		return nil, "", ErrInvalidInvite
	}
	if err != nil {
		return nil, "", err
	}

	if account.User.EmailVerified {
		return created.ToResponse(), sessionToken, nil
	}

	letter := verificationLetter{userID: created.ID, address: address, raw: raw}
	if err := s.sendVerificationEmail(ctx, letter); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", created.ID.String()).Msg("account created but the verification email was not sent; the member can resend it")
	}

	return created.ToResponse(), sessionToken, nil
}

func (s *service) Login(ctx context.Context, req dto.LoginRequest, trustedDeviceToken string) (*LoginResult, error) {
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

	sessionToken, err := s.session.Create(ctx, spec.SessionGrant{UserID: userResp.ID, Remember: req.Remember})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return &LoginResult{User: userResp, SessionToken: sessionToken}, nil
}

func (s *service) CompleteTwoFactor(ctx context.Context, verification spec.TwoFactorVerification) (*TwoFactorSignIn, error) {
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

	sessionToken, err := s.session.Create(ctx, spec.SessionGrant{UserID: userResp.ID, Remember: passed.Remember})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return &TwoFactorSignIn{User: userResp, SessionToken: sessionToken, Remember: passed.Remember, TrustedDeviceToken: passed.TrustedDeviceToken}, nil
}

func (s *service) refuseBanned(ctx context.Context, userResp *dto.UserResponse) error {
	banned, err := s.userRepo.IsBanned(ctx, userResp.ID)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userResp.ID.String()).Msg("failed to check ban status during login, refusing the login")

		return ErrUserBanned
	}

	if !banned {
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

func (s *service) Authenticate(ctx context.Context, presented string) (model.SessionAuthState, error) {
	state, err := s.sessionRepo.GetAuthState(ctx, presented)
	if err != nil {
		return model.SessionAuthState{}, fmt.Errorf("%w: %w", ErrInvalidSession, err)
	}

	if time.Now().After(state.ExpiresAt) {
		s.revokeSession(ctx, presented, state.UserID)
		return model.SessionAuthState{}, ErrInvalidSession
	}

	if state.Banned {
		s.revokeSession(ctx, presented, state.UserID)
		return model.SessionAuthState{}, ErrUserBanned
	}

	return state, nil
}

func (s *service) revokeSession(ctx context.Context, presented string, userID uuid.UUID) {
	if err := s.session.Delete(ctx, presented); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("user_id", userID.String()).Msg("session not revoked")
	}
}

func (s *service) ForgotPassword(ctx context.Context, username string) error {
	if !s.emailSvc.Enabled(ctx) {
		return ErrEmailDisabled
	}

	usr, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if usr == nil {
		return ErrUserNotFound
	}
	if usr.Email == "" {
		return ErrNoEmailAddress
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

	s.session.Disconnect(rec.UserID)

	return nil
}

func (s *service) SetEmail(ctx context.Context, userID uuid.UUID, address string, password string) error {
	address = normalizeEmail(address)
	if !isValidEmail(address) {
		return ErrInvalidEmail
	}

	if !s.emailSvc.Enabled(ctx) {
		return ErrEmailChangeUnavailable
	}

	if err := s.userService.CheckPassword(ctx, userID, password); err != nil {
		return err
	}

	current, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if current == nil {
		return ErrUserNotFound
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

	return s.sendVerificationEmail(ctx, verificationLetter{userID: userID, address: address, raw: raw, change: true})
}

func (s *service) SetEmailForUser(ctx context.Context, userID uuid.UUID, address string) error {
	address = normalizeEmail(address)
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

	return s.confirmEmailChange(ctx, confirmation)
}

func (s *service) confirmEmailChange(ctx context.Context, confirmation spec.UserEmailConfirmation) error {
	inUse, err := s.userRepo.EmailInUse(ctx, spec.UserEmailFilter{Email: confirmation.PendingEmail, ExcludeUserID: confirmation.UserID})
	if err != nil {
		return fmt.Errorf("check email: %w", err)
	}
	if inUse {
		return ErrEmailTaken
	}

	previous, err := s.userRepo.GetByID(ctx, confirmation.UserID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if previous == nil {
		return ErrUserNotFound
	}

	if err := s.userRepo.ConfirmEmailVerification(ctx, confirmation); err != nil {
		return err
	}

	s.audit(ctx, audit.NewEntry{
		ActorID:    confirmation.UserID,
		Action:     audit.ActionChangeEmail,
		TargetType: audit.TargetUser,
		TargetID:   confirmation.UserID.String(),
		Details:    changeDetails(previous.Email, confirmation.PendingEmail),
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

	return s.sendVerificationEmail(ctx, verificationLetter{userID: userID, address: address, raw: raw})
}

func (s *service) sendVerificationEmail(ctx context.Context, letter verificationLetter) error {
	subject, body, err := email.VerificationEmail(email.VerificationEmailData{
		SiteName: s.settingsSvc.Get(ctx, config.SettingSiteName),
		LinkURL:  s.pageLink(ctx, "/verify-email#token="+letter.raw),
		Change:   letter.change,
	})
	if err != nil {
		return err
	}

	if err := s.emailSvc.Send(ctx, letter.address, subject, body); err != nil {
		return fmt.Errorf("send verification email to user %s: %w", letter.userID, err)
	}

	return nil
}

func (s *service) pageLink(ctx context.Context, path string) string {
	return strings.TrimRight(s.settingsSvc.Get(ctx, config.SettingBaseURL), "/") + path
}

func normalizeEmail(address string) string {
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
