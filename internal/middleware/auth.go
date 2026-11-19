package middleware

import (
	"errors"
	"strings"
	"time"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authctx"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/session"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	authResult struct {
		token string
		user  *model.User
		err   error
	}
)

const (
	authResultLocal = "auth_result"
	LanguagesHeader = "X-FFM-Languages"
)

var (
	ownAccountRoutes = map[string]string{
		"/api/v1/auth/account":  fiber.MethodDelete,
		"/api/v1/auth/password": fiber.MethodPut,
	}
)

func authenticate(ctx fiber.Ctx, authn auth.Service, token string) (*model.User, error) {
	if cached, ok := ctx.Locals(authResultLocal).(authResult); ok && cached.token == token {
		return cached.user, cached.err
	}

	user, err := authn.Authenticate(ctx.Context(), token)
	ctx.SetLocal(authResultLocal, authResult{token: token, user: user, err: err})

	return user, err
}

func hasSession(ctx fiber.Ctx, sessions *session.Manager, authn auth.Service) (bool, error) {
	token, err := sessions.Token(ctx)
	if err != nil {
		return false, err
	}

	if token == "" {
		return false, nil
	}

	_, err = authenticate(ctx, authn, token)

	return err == nil, nil
}

func setAccount(ctx fiber.Ctx, user *model.User) {
	ctx.SetLocal("userID", user.ID)
	ctx.SetLocal("username", user.Username)
	ctx.SetLocal("user", user)
	ctx.SetContext(authctx.WithUserID(ctx.Context(), user.ID))
}

func isWriteMethod(method string) bool {
	switch method {
	case fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete:
		return true
	default:
		return false
	}
}

func isVerifyExemptPath(method, path string) bool {
	if ownAccountRoutes[path] == method {
		return true
	}
	if method != fiber.MethodPost {
		return false
	}

	switch path {
	case "/api/v1/auth/set-email", "/api/v1/auth/verify-email", "/api/v1/auth/resend-verification":
		return true
	case "/api/v1/notifications/read":
		return true
	}
	if strings.HasPrefix(path, "/api/v1/notifications/") && strings.HasSuffix(path, "/read") {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/chat/rooms/") && strings.HasSuffix(path, "/read") {
		return true
	}

	return false
}

func isLockExemptPath(method, path string) bool {
	if ownAccountRoutes[path] == method {
		return true
	}
	if method != fiber.MethodPost {
		return false
	}
	if strings.HasPrefix(path, "/api/v1/notifications/") && strings.HasSuffix(path, "/read") {
		return true
	}
	if path == "/api/v1/notifications/read" {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/chat/rooms/") && strings.HasSuffix(path, "/read") {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/chat/rooms/") && strings.HasSuffix(path, "/messages") {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/chat/dm/") && strings.HasSuffix(path, "/messages") {
		return true
	}

	return false
}

func RequirePermission(sessions *session.Manager, authn auth.Service, authzSvc authz.Service, perm authz.Permission) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		user, ok, err := requireAccount(ctx, sessions, authn)
		if err != nil || !ok {
			return err
		}

		if !authzSvc.Can(ctx.Context(), user.ID, perm) {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "insufficient permissions",
			})
		}

		setAccount(ctx, user)
		return ctx.Next()
	}
}

func OptionalAuth(sessions *session.Manager, authn auth.Service) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		token, err := sessions.Token(ctx)
		if err != nil {
			return err
		}

		if token == "" {
			ctx.SetLocal("userID", uuid.Nil)
			return ctx.Next()
		}

		user, err := authenticate(ctx, authn, token)
		if err != nil {
			ctx.SetLocal("userID", uuid.Nil)
			return ctx.Next()
		}

		setAccount(ctx, user)
		return ctx.Next()
	}
}

func RequireAuth(sessions *session.Manager, authn auth.Service) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		user, ok, err := requireAccount(ctx, sessions, authn)
		if err != nil || !ok {
			return err
		}

		setAccount(ctx, user)
		return ctx.Next()
	}
}

func requireAccount(ctx fiber.Ctx, sessions *session.Manager, authn auth.Service) (*model.User, bool, error) {
	token, err := sessions.Token(ctx)
	if err != nil {
		return nil, false, err
	}

	if token == "" {
		return nil, false, ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "authentication required",
		})
	}

	user, err := authenticate(ctx, authn, token)
	if errors.Is(err, auth.ErrUserBanned) {
		return nil, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "your account has been banned",
		})
	}
	if err != nil {
		return nil, false, ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or expired session",
		})
	}

	if user.LockedAt != nil && isWriteMethod(ctx.Method()) && !isLockExemptPath(ctx.Method(), ctx.Path()) {
		return nil, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "your account is locked",
		})
	}

	if user.MustVerifyEmail(time.Now()) && isWriteMethod(ctx.Method()) && !isVerifyExemptPath(ctx.Method(), ctx.Path()) {
		return nil, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "please verify your email address to continue",
			"code":  "email_unverified",
		})
	}

	return user, true, nil
}
