package controllers

import (
	"errors"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/twofactor"
	usersvc "fanfiction.moe/internal/user"

	"github.com/gofiber/fiber/v3"
)

type (
	errorAnswer struct {
		err    error
		status int
		code   string
	}
)

const (
	twoFactorExpiredCode = "two_factor_expired"
	accountField         = "username"
)

var (
	twoFactorErrorAnswers = []errorAnswer{
		{err: twofactor.ErrInvalidCode, status: fiber.StatusBadRequest, code: "invalid_code"},
		{err: twofactor.ErrChallengeExpired, status: fiber.StatusUnauthorized, code: twoFactorExpiredCode},
		{err: twofactor.ErrAlreadyEnabled, status: fiber.StatusConflict, code: "two_factor_enabled"},
		{err: twofactor.ErrNotEnrolling, status: fiber.StatusConflict, code: "two_factor_not_started"},
		{err: twofactor.ErrNotEnabled, status: fiber.StatusNotFound, code: "two_factor_not_enabled"},
		{err: auth.ErrUserBanned, status: fiber.StatusForbidden},
		{err: usersvc.ErrIncorrectPassword, status: fiber.StatusForbidden, code: "incorrect_password"},
		{err: usersvc.ErrUserNotFound, status: fiber.StatusNotFound},
	}
)

func (s *Service) getAllTwoFactorRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupTwoFactorStatusRoute,
		s.setupTwoFactorEnrolmentRoute,
		s.setupTwoFactorConfirmationRoute,
		s.setupTwoFactorDisableRoute,
		s.setupTwoFactorVerifyRoute,
	}
}

func (s *Service) setupTwoFactorStatusRoute(r fiber.Router) {
	r.Get("/auth/two-factor", s.requireAuth(), s.twoFactorStatus)
}

func (s *Service) setupTwoFactorEnrolmentRoute(r fiber.Router) {
	r.Post(
		"/auth/two-factor/enrolment",
		s.requireAuth(),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByClientIP),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, s.signedInAccount),
		s.beginTwoFactorEnrolment,
	)
}

func (s *Service) setupTwoFactorConfirmationRoute(r fiber.Router) {
	r.Post(
		"/auth/two-factor/confirmation",
		s.requireAuth(),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByClientIP),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, s.signedInAccount),
		s.confirmTwoFactorEnrolment,
	)
}

func (s *Service) setupTwoFactorDisableRoute(r fiber.Router) {
	r.Delete(
		"/auth/two-factor",
		s.requireAuth(),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByClientIP),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, s.signedInAccount),
		s.disableTwoFactor,
	)
}

func (s *Service) setupTwoFactorVerifyRoute(r fiber.Router) {
	r.Post(
		"/auth/two-factor/verify",
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByClientIP),
		s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, s.challengeAccount),
		s.verifyTwoFactor,
	)
}

func (s *Service) signedInAccount(ctx fiber.Ctx) (string, error) {
	account, err := s.UserService.GetByID(ctx.Context(), utils.UserID(ctx))
	if err != nil {
		return "", err
	}

	return middleware.AccountSubject(accountField, account.Username), nil
}

func (s *Service) challengeAccount(ctx fiber.Ctx) (string, error) {
	token, err := s.TwoFactorCookies.Token(ctx)
	if err != nil {
		return "", err
	}

	if token == "" {
		return "", nil
	}

	owner, err := s.TwoFactorService.ChallengeOwner(ctx.Context(), token)
	if err != nil {
		return "", nil
	}

	account, err := s.UserService.GetByID(ctx.Context(), owner)
	if err != nil {
		return "", err
	}

	return middleware.AccountSubject(accountField, account.Username), nil
}

func (s *Service) twoFactorStatus(ctx fiber.Ctx) error {
	status, err := s.TwoFactorService.Status(ctx.Context(), utils.UserID(ctx))
	if err != nil {
		return utils.InternalError(ctx, "failed to read the two-factor status", err)
	}

	return ctx.JSON(status)
}

func (s *Service) beginTwoFactorEnrolment(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)

	req, ok := utils.BindJSON[dto.TwoFactorEnrolmentRequest](ctx)
	if !ok {
		return nil
	}

	if req.CurrentPassword == "" {
		return utils.BadRequest(ctx, "current password is required")
	}

	start := spec.TwoFactorEnrolmentStart{UserID: userID, CurrentPassword: req.CurrentPassword}

	enrolment, err := s.TwoFactorService.BeginEnrolment(ctx.Context(), start)
	if err != nil {
		return answerError(ctx, twoFactorErrorAnswers, err, "failed to start setting up two-factor authentication")
	}

	return ctx.Status(fiber.StatusCreated).JSON(enrolment)
}

func (s *Service) confirmTwoFactorEnrolment(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)

	req, ok := utils.BindJSON[dto.TwoFactorCodeRequest](ctx)
	if !ok {
		return nil
	}

	token, err := s.SessionManager.Token(ctx)
	if err != nil {
		return utils.InternalError(ctx, "failed to read the session cookie", err)
	}

	confirmation := spec.TwoFactorConfirmation{UserID: userID, Code: req.Code, KeepToken: token}

	recovery, err := s.TwoFactorService.ConfirmEnrolment(ctx.Context(), confirmation)
	if errors.Is(err, twofactor.ErrNotAudited) && recovery != nil {
		logger.Ctx(ctx.Context()).Error().Err(err).Str("user_id", userID.String()).Msg("two-factor authentication turned on without an audit entry")

		return ctx.JSON(recovery)
	}

	if err != nil {
		return answerError(ctx, twoFactorErrorAnswers, err, "failed to turn on two-factor authentication")
	}

	return ctx.JSON(recovery)
}

func (s *Service) disableTwoFactor(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)

	req, ok := utils.BindJSON[dto.TwoFactorCodeRequest](ctx)
	if !ok {
		return nil
	}

	entry := spec.TwoFactorCodeEntry{UserID: userID, Code: req.Code}

	err := s.TwoFactorService.Disable(ctx.Context(), entry)
	if err != nil && !errors.Is(err, twofactor.ErrNotAudited) {
		return answerError(ctx, twoFactorErrorAnswers, err, "failed to turn off two-factor authentication")
	}

	if err != nil {
		logger.Ctx(ctx.Context()).Error().Err(err).Str("user_id", userID.String()).Msg("two-factor authentication turned off without an audit entry")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) verifyTwoFactor(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.TwoFactorVerifyRequest](ctx)
	if !ok {
		return nil
	}

	challengeToken, err := s.TwoFactorCookies.Token(ctx)
	if err != nil {
		return utils.InternalError(ctx, "failed to read the two-factor cookie", err)
	}

	if challengeToken == "" {
		return s.refuseTwoFactorVerification(ctx, twofactor.ErrChallengeExpired)
	}

	if _, err := s.TwoFactorService.ChallengeOwner(ctx.Context(), challengeToken); err != nil {
		return s.refuseTwoFactorVerification(ctx, err)
	}

	verification := spec.TwoFactorVerification{ChallengeToken: challengeToken, Code: req.Code, TrustDevice: req.TrustDevice}

	verified, err := s.AuthService.CompleteTwoFactor(ctx.Context(), verification)
	if err != nil {
		return s.refuseTwoFactorVerification(ctx, err)
	}

	if err := s.clearTwoFactorCookie(ctx); err != nil {
		return utils.InternalError(ctx, "failed to build the two-factor cookie", err)
	}

	if err := s.grantSession(ctx, verified.SessionToken, verified.Remember); err != nil {
		return utils.InternalError(ctx, "failed to start the session", err)
	}

	if verified.TrustedDeviceToken != "" {
		trusted, err := s.TrustedDevices.Cookie(ctx.Context(), verified.TrustedDeviceToken)
		if err != nil {
			return utils.InternalError(ctx, "failed to build the trusted device cookie", err)
		}

		ctx.Cookie(trusted)
	}

	return ctx.JSON(verified.User)
}

func (s *Service) refuseTwoFactorVerification(ctx fiber.Ctx, err error) error {
	if errors.Is(err, twofactor.ErrChallengeExpired) {
		if clearErr := s.clearTwoFactorCookie(ctx); clearErr != nil {
			return utils.InternalError(ctx, "failed to build the two-factor cookie", clearErr)
		}
	}

	return answerError(ctx, twoFactorErrorAnswers, err, "failed to check the two-factor code")
}

func (s *Service) clearTwoFactorCookie(ctx fiber.Ctx) error {
	cleared, err := s.TwoFactorCookies.ExpiredCookie(ctx.Context())
	if err != nil {
		return err
	}

	ctx.Cookie(cleared)

	return nil
}

func answerError(ctx fiber.Ctx, answers []errorAnswer, err error, msg string) error {
	for _, answer := range answers {
		if !errors.Is(err, answer.err) {
			continue
		}

		body := fiber.Map{"error": answer.err.Error()}
		if answer.code != "" {
			body["code"] = answer.code
		}

		return ctx.Status(answer.status).JSON(body)
	}

	return utils.InternalError(ctx, msg, err)
}
