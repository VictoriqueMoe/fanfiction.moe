package controllers

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"
	usersvc "fanfiction.moe/internal/user"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func (s *Service) getAllAuthRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupRegisterRoute,
		s.setupLoginRoute,
		s.setupLogoutRoute,
		s.setupForgotPasswordRoute,
		s.setupResetPasswordRoute,
		s.setupSetEmailRoute,
		s.setupVerifyEmailRoute,
		s.setupResendVerificationRoute,
		s.setupSessionRoute,
		s.setupSiteInfoRoute,
		s.setupStaffRoute,
	}
}

func (s *Service) setupRegisterRoute(r fiber.Router) {
	r.Post("/auth/register", s.RateLimiter.Limit(cache.RateLimitRegister, config.SettingRateLimitCredentials, middleware.ByClientIP), middleware.RequireTurnstile(s.SettingsService), s.register)
}

func (s *Service) setupLoginRoute(r fiber.Router) {
	r.Post(
		"/auth/login",
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByClientIP),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByAccount("username")),
		middleware.RequireTurnstile(s.SettingsService),
		s.login,
	)
}

func (s *Service) setupLogoutRoute(r fiber.Router) {
	r.Post("/auth/logout", s.optionalAuth(), s.logout)
}

func (s *Service) setupForgotPasswordRoute(r fiber.Router) {
	r.Post(
		"/auth/forgot-password",
		s.RateLimiter.Limit(cache.RateLimitForgotPassword, config.SettingRateLimitEmails, middleware.ByClientIP),
		s.RateLimiter.Limit(cache.RateLimitForgotPassword, config.SettingRateLimitEmails, middleware.ByAccount("username")),
		middleware.RequireTurnstile(s.SettingsService),
		s.forgotPassword,
	)
}

func (s *Service) setupResetPasswordRoute(r fiber.Router) {
	r.Post("/auth/reset-password", s.RateLimiter.Limit(cache.RateLimitResetPassword, config.SettingRateLimitCredentials, middleware.ByClientIP), s.resetPassword)
}

func (s *Service) setupSetEmailRoute(r fiber.Router) {
	r.Post("/auth/set-email", s.RateLimiter.Limit(cache.RateLimitSetEmail, config.SettingRateLimitEmails, middleware.ByClientIP), s.requireAuth(), s.setEmail)
}

func (s *Service) setupVerifyEmailRoute(r fiber.Router) {
	r.Post("/auth/verify-email", s.verifyEmail)
}

func (s *Service) setupResendVerificationRoute(r fiber.Router) {
	r.Post("/auth/resend-verification", s.RateLimiter.Limit(cache.RateLimitResendVerification, config.SettingRateLimitEmails, middleware.ByClientIP), s.requireAuth(), s.resendVerification)
}

func (s *Service) setupSessionRoute(r fiber.Router) {
	r.Get("/auth/session", s.optionalAuth(), s.getSession)
}

func (s *Service) setupSiteInfoRoute(r fiber.Router) {
	r.Get("/site-info", s.siteInfo)
}

func (s *Service) setupStaffRoute(r fiber.Router) {
	r.Get("/staff", s.staff)
}

func (s *Service) getSession(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)
	if userID == uuid.Nil {
		return ctx.JSON(dto.SessionResponse{})
	}

	user, private, err := s.UserService.GetSelf(ctx.Context(), userID)
	if errors.Is(err, usersvc.ErrUserNotFound) {
		return ctx.JSON(dto.SessionResponse{})
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to load session", err)
	}

	perms := s.AuthzService.EffectivePermissions(ctx.Context(), userID)
	granted := make([]string, len(perms))
	for i, p := range perms {
		granted[i] = string(p)
	}

	return ctx.JSON(dto.SessionResponse{Authenticated: true, User: user, Private: private, Permissions: granted})
}

func (s *Service) grantSession(ctx fiber.Ctx, token string, remember bool) error {
	cookie, err := s.SessionManager.GrantCookie(ctx.Context(), token, remember)
	if err != nil {
		return err
	}

	ctx.Cookie(cookie)

	return nil
}

func validateCredentials(creds dto.Credentials) error {
	if creds.GetUsername() == "" || creds.GetPassword() == "" {
		return fiber.NewError(fiber.StatusBadRequest, "username and password are required")
	}
	return nil
}

func (s *Service) mapPasswordError(ctx fiber.Ctx, err error) (bool, error) {
	if errors.Is(err, usersvc.ErrPasswordTooShort) {
		minLen := s.SettingsService.GetInt(ctx.Context(), config.SettingMinPasswordLength)
		return true, utils.BadRequest(ctx, fmt.Sprintf("password must be at least %d characters", minLen))
	}
	if errors.Is(err, usersvc.ErrPasswordTooLong) {
		return true, utils.BadRequest(ctx, fmt.Sprintf("password must be at most %d bytes", usersvc.MaxPasswordBytes))
	}
	return false, nil
}

func (s *Service) register(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.RegisterRequest](ctx)
	if !ok {
		return nil
	}
	if err := validateCredentials(&req); err != nil {
		return utils.BadRequest(ctx, err.Error())
	}

	user, token, err := s.AuthService.Register(ctx.Context(), req)
	if err != nil {
		if utils.MapFilterError(ctx, err) {
			return nil
		}
		if handled, response := s.mapPasswordError(ctx, err); handled {
			return response
		}
		if errors.Is(err, auth.ErrInvalidUsername) || errors.Is(err, auth.ErrReservedUsername) {
			return utils.BadRequest(ctx, err.Error())
		}
		if errors.Is(err, auth.ErrRegistrationDisabled) {
			return utils.Forbidden(ctx, err.Error())
		}
		if errors.Is(err, auth.ErrInviteRequired) || errors.Is(err, auth.ErrInvalidInvite) {
			return utils.BadRequest(ctx, err.Error())
		}
		if errors.Is(err, auth.ErrInvalidEmail) {
			return utils.BadRequest(ctx, "a valid email address is required")
		}
		if errors.Is(err, auth.ErrEmailTaken) {
			return utils.Conflict(ctx, "that email address is already in use")
		}
		if errors.Is(err, usersvc.ErrUsernameTaken) {
			return utils.Conflict(ctx, "username already taken")
		}
		return utils.InternalError(ctx, "failed to register", err)
	}

	if err := s.grantSession(ctx, token, req.Remember); err != nil {
		return utils.InternalError(ctx, "failed to start the session", err)
	}

	return ctx.Status(fiber.StatusCreated).JSON(user)
}

func (s *Service) login(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.LoginRequest](ctx)
	if !ok {
		return nil
	}
	if err := validateCredentials(&req); err != nil {
		return utils.BadRequest(ctx, err.Error())
	}

	trustedDevice, err := s.TrustedDevices.Token(ctx)
	if err != nil {
		return utils.InternalError(ctx, "failed to read the trusted device cookie", err)
	}

	result, err := s.AuthService.Login(ctx.Context(), req, trustedDevice)
	if err != nil {
		if errors.Is(err, usersvc.ErrInvalidCredentials) {
			return utils.Unauthorized(ctx, "invalid username or password")
		}
		if errors.Is(err, auth.ErrUserBanned) {
			return utils.Forbidden(ctx, "your account has been banned")
		}
		return utils.InternalError(ctx, "failed to login", err)
	}

	if result.ChallengeToken != "" {
		challenge, err := s.TwoFactorCookies.Cookie(ctx.Context(), result.ChallengeToken)
		if err != nil {
			return utils.InternalError(ctx, "failed to build the two-factor cookie", err)
		}

		ctx.Cookie(challenge)

		return ctx.JSON(dto.TwoFactorChallengeResponse{TwoFactorRequired: true})
	}

	if err := s.grantSession(ctx, result.SessionToken, req.Remember); err != nil {
		return utils.InternalError(ctx, "failed to start the session", err)
	}

	return ctx.JSON(result.User)
}

func (s *Service) logout(ctx fiber.Ctx) error {
	token, err := s.SessionManager.Token(ctx)
	if err != nil {
		return utils.InternalError(ctx, "failed to logout", err)
	}

	if err := s.SessionManager.Delete(ctx.Context(), token); err != nil {
		return utils.InternalError(ctx, "failed to logout", err)
	}

	if userID, ok := utils.OptionalUserID(ctx); ok && userID != uuid.Nil {
		s.SessionManager.Disconnect(userID)
	}

	cleared, err := s.SessionManager.ExpiredCookie(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to logout", err)
	}

	ctx.Cookie(cleared)

	return utils.OK(ctx)
}

func (s *Service) forgotPassword(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.ForgotPasswordRequest](ctx)
	if !ok {
		return nil
	}
	if req.Username == "" {
		return utils.BadRequest(ctx, "username is required")
	}

	err := s.AuthService.ForgotPassword(ctx.Context(), req.Username)
	if err != nil {
		if errors.Is(err, auth.ErrUserNotFound) || errors.Is(err, auth.ErrNoEmailAddress) {
			return utils.OK(ctx)
		}
		if errors.Is(err, auth.ErrEmailDisabled) {
			return utils.BadRequest(ctx, "password reset is not available")
		}
		return utils.InternalError(ctx, "failed to send reset email", err)
	}

	return utils.OK(ctx)
}

func (s *Service) resetPassword(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.ResetPasswordRequest](ctx)
	if !ok {
		return nil
	}
	if req.Token == "" || req.NewPassword == "" {
		return utils.BadRequest(ctx, "token and new password are required")
	}

	err := s.AuthService.ResetPassword(ctx.Context(), req.Token, req.NewPassword)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidResetToken) {
			return utils.BadRequest(ctx, "reset link is invalid or has expired")
		}
		if handled, response := s.mapPasswordError(ctx, err); handled {
			return response
		}
		return utils.InternalError(ctx, "failed to reset password", err)
	}

	return utils.OK(ctx)
}

func (s *Service) setEmail(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)

	req, ok := utils.BindJSON[dto.SetEmailRequest](ctx)
	if !ok {
		return nil
	}

	err := s.AuthService.SetEmail(ctx.Context(), userID, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidEmail) {
			return utils.BadRequest(ctx, "a valid email address is required")
		}
		if errors.Is(err, auth.ErrEmailUnchanged) || errors.Is(err, auth.ErrEmailChangeUnavailable) {
			return utils.BadRequest(ctx, err.Error())
		}
		if errors.Is(err, usersvc.ErrIncorrectPassword) {
			return utils.Forbidden(ctx, "your current password is incorrect")
		}
		if errors.Is(err, auth.ErrEmailTaken) {
			return utils.Conflict(ctx, "that email address is already in use")
		}
		return utils.InternalError(ctx, "failed to set email", err)
	}

	return utils.OK(ctx)
}

func (s *Service) verifyEmail(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.VerifyEmailRequest](ctx)
	if !ok {
		return nil
	}
	if req.Token == "" {
		return utils.BadRequest(ctx, "token is required")
	}

	err := s.AuthService.VerifyEmail(ctx.Context(), req.Token)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidVerificationToken) {
			return utils.BadRequest(ctx, "verification link is invalid or has expired")
		}
		if errors.Is(err, auth.ErrEmailTaken) {
			return utils.Conflict(ctx, "that email address is already in use")
		}
		return utils.InternalError(ctx, "failed to verify email", err)
	}

	return utils.OK(ctx)
}

func (s *Service) resendVerification(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)

	err := s.AuthService.ResendVerification(ctx.Context(), userID)
	if err != nil {
		if errors.Is(err, auth.ErrNoEmailAddress) {
			return utils.BadRequest(ctx, "set an email address first")
		}
		if errors.Is(err, auth.ErrEmailAlreadyVerified) {
			return utils.BadRequest(ctx, "your email is already verified")
		}
		return utils.InternalError(ctx, "failed to resend verification email", err)
	}

	return utils.OK(ctx)
}

func (s *Service) staff(ctx fiber.Ctx) error {
	staff, err := s.UserService.ListStaff(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to load staff", err)
	}
	return ctx.JSON(staff)
}

func (s *Service) siteInfo(ctx fiber.Ctx) error {
	info, err := s.SiteInfoService.Get(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to load site info", err)
	}

	return ctx.JSON(info)
}
