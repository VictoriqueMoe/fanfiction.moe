package middleware

import (
	"errors"
	"strings"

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
		state model.SessionAuthState
		err   error
	}
)

const (
	authResultLocal = "auth_result"
)

var (
	ownAccountRoutes = map[string]string{
		"/api/v1/auth/account":  fiber.MethodDelete,
		"/api/v1/auth/password": fiber.MethodPut,
	}
)

func authenticate(ctx fiber.Ctx, authSvc auth.Service, token string) (model.SessionAuthState, error) {
	if cached, ok := ctx.Locals(authResultLocal).(authResult); ok && cached.token == token {
		return cached.state, cached.err
	}

	state, err := authSvc.Authenticate(ctx.Context(), token)
	ctx.SetLocal(authResultLocal, authResult{token: token, state: state, err: err})

	return state, err
}

func hasSession(ctx fiber.Ctx, authSvc auth.Service, sessions *session.Manager) (bool, error) {
	token, err := sessions.Token(ctx)
	if err != nil {
		return false, err
	}

	if token == "" {
		return false, nil
	}

	_, err = authenticate(ctx, authSvc, token)

	return err == nil, nil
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

func RequirePermission(authSvc auth.Service, sessions *session.Manager, authzSvc authz.Service, perm authz.Permission) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		userID, ok, err := requireAccount(ctx, authSvc, sessions)
		if err != nil || !ok {
			return err
		}

		if !authzSvc.Can(ctx.Context(), userID, perm) {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "insufficient permissions",
			})
		}

		ctx.SetLocal("userID", userID)
		ctx.SetContext(authctx.WithUserID(ctx.Context(), userID))
		return ctx.Next()
	}
}

func OptionalAuth(authSvc auth.Service, sessions *session.Manager) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		token, err := sessions.Token(ctx)
		if err != nil {
			return err
		}

		if token == "" {
			ctx.SetLocal("userID", uuid.Nil)
			return ctx.Next()
		}

		state, err := authenticate(ctx, authSvc, token)
		if err != nil {
			ctx.SetLocal("userID", uuid.Nil)
			return ctx.Next()
		}

		ctx.SetLocal("userID", state.UserID)
		ctx.SetContext(authctx.WithUserID(ctx.Context(), state.UserID))
		return ctx.Next()
	}
}

func RequireAuth(authSvc auth.Service, sessions *session.Manager) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		userID, ok, err := requireAccount(ctx, authSvc, sessions)
		if err != nil || !ok {
			return err
		}

		ctx.SetLocal("userID", userID)
		ctx.SetContext(authctx.WithUserID(ctx.Context(), userID))
		return ctx.Next()
	}
}

func requireAccount(ctx fiber.Ctx, authSvc auth.Service, sessions *session.Manager) (uuid.UUID, bool, error) {
	token, err := sessions.Token(ctx)
	if err != nil {
		return uuid.Nil, false, err
	}

	if token == "" {
		return uuid.Nil, false, ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "authentication required",
		})
	}

	state, err := authenticate(ctx, authSvc, token)
	if errors.Is(err, auth.ErrUserBanned) {
		return uuid.Nil, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "your account has been banned",
		})
	}
	if err != nil {
		return uuid.Nil, false, ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or expired session",
		})
	}

	if state.Locked && isWriteMethod(ctx.Method()) && !isLockExemptPath(ctx.Method(), ctx.Path()) {
		return uuid.Nil, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "your account is locked",
		})
	}

	if state.RequiresEmailVerification && isWriteMethod(ctx.Method()) && !isVerifyExemptPath(ctx.Method(), ctx.Path()) {
		return uuid.Nil, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "please verify your email address to continue",
			"code":  "email_unverified",
		})
	}

	return state.UserID, true, nil
}
