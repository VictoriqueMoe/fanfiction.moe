package middleware

import (
	"errors"
	"strings"
	"time"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/model"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	LanguagesHeader = "X-FFM-Languages"
)

var (
	ownAccountRoutes = map[string]string{
		"/api/v1/auth/account":  fiber.MethodDelete,
		"/api/v1/auth/password": fiber.MethodPut,
	}
)

func signedInID(ctx fiber.Ctx) uuid.UUID {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return uuid.Nil
	}

	return user.ID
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
	case "/api/v1/notifications/read", "/api/v1/push/device":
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
	if path == "/api/v1/notifications/read" || path == "/api/v1/push/device" {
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

func RequirePermission(authn auth.Service, authzSvc authz.Service, perm authz.Permission) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		user, ok, err := requireAccount(ctx, authn)
		if err != nil || !ok {
			return err
		}

		if !authzSvc.Can(ctx.Context(), user.ID, perm) {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "insufficient permissions",
			})
		}

		return ctx.Next()
	}
}

func OptionalAuth(authn auth.Service) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		_, _ = authn.Authenticate(ctx)

		return ctx.Next()
	}
}

func RequireAuth(authn auth.Service) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if _, ok, err := requireAccount(ctx, authn); err != nil || !ok {
			return err
		}

		return ctx.Next()
	}
}

func requireAccount(ctx fiber.Ctx, authn auth.Service) (*model.User, bool, error) {
	user, err := authn.Authenticate(ctx)
	if errors.Is(err, auth.ErrNotSignedIn) {
		return nil, false, ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "authentication required",
		})
	}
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
