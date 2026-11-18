package middleware

import (
	"errors"
	"slices"
	"strings"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authctx"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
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
	languagesHeader = "X-FFM-Languages"
)

var (
	ownAccountRoutes = map[string]string{
		"/api/v1/auth/account":  fiber.MethodDelete,
		"/api/v1/auth/password": fiber.MethodPut,
	}
)

func authenticate(ctx fiber.Ctx, sessions *session.Manager, token string) (model.SessionAuthState, error) {
	if cached, ok := ctx.Locals(authResultLocal).(authResult); ok && cached.token == token {
		return cached.state, cached.err
	}

	state, err := sessions.Authenticate(ctx.Context(), token)
	if errors.Is(err, session.ErrSessionBanned) {
		err = auth.ErrUserBanned
	}

	ctx.SetLocal(authResultLocal, authResult{token: token, state: state, err: err})

	return state, err
}

func hasSession(ctx fiber.Ctx, sessions *session.Manager) (bool, error) {
	token, err := sessions.Token(ctx)
	if err != nil {
		return false, err
	}

	if token == "" {
		return false, nil
	}

	_, err = authenticate(ctx, sessions, token)

	return err == nil, nil
}

func setAccount(ctx fiber.Ctx, state model.SessionAuthState) {
	ctx.SetLocal("userID", state.UserID)
	ctx.SetLocal("username", state.Username)
	ctx.SetLocal("reader", spec.Reader{ID: state.UserID, HidesMature: state.HideMature, Languages: state.StoryLanguages})
	ctx.SetContext(authctx.WithUserID(ctx.Context(), state.UserID))
}

func setVisitor(ctx fiber.Ctx) {
	ctx.SetLocal("userID", uuid.Nil)
	ctx.SetLocal("reader", spec.Reader{Languages: visitorLanguages(ctx.Get(languagesHeader))})
}

func visitorLanguages(header string) []string {
	languages := []string{}
	for part := range strings.SplitSeq(header, ",") {
		code := strings.TrimSpace(part)
		if code != "" && !slices.Contains(languages, code) {
			languages = append(languages, code)
		}
	}

	return languages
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

func RequirePermission(sessions *session.Manager, authzSvc authz.Service, perm authz.Permission) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		state, ok, err := requireAccount(ctx, sessions)
		if err != nil || !ok {
			return err
		}

		if !authzSvc.Can(ctx.Context(), state.UserID, perm) {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "insufficient permissions",
			})
		}

		setAccount(ctx, state)
		return ctx.Next()
	}
}

func OptionalAuth(sessions *session.Manager) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		token, err := sessions.Token(ctx)
		if err != nil {
			return err
		}

		if token == "" {
			setVisitor(ctx)
			return ctx.Next()
		}

		state, err := authenticate(ctx, sessions, token)
		if err != nil {
			setVisitor(ctx)
			return ctx.Next()
		}

		setAccount(ctx, state)
		return ctx.Next()
	}
}

func RequireAuth(sessions *session.Manager) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		state, ok, err := requireAccount(ctx, sessions)
		if err != nil || !ok {
			return err
		}

		setAccount(ctx, state)
		return ctx.Next()
	}
}

func requireAccount(ctx fiber.Ctx, sessions *session.Manager) (model.SessionAuthState, bool, error) {
	var refused model.SessionAuthState

	token, err := sessions.Token(ctx)
	if err != nil {
		return refused, false, err
	}

	if token == "" {
		return refused, false, ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "authentication required",
		})
	}

	state, err := authenticate(ctx, sessions, token)
	if errors.Is(err, auth.ErrUserBanned) {
		return refused, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "your account has been banned",
		})
	}
	if err != nil {
		return refused, false, ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or expired session",
		})
	}

	if state.Locked && isWriteMethod(ctx.Method()) && !isLockExemptPath(ctx.Method(), ctx.Path()) {
		return refused, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "your account is locked",
		})
	}

	if state.RequiresEmailVerification && isWriteMethod(ctx.Method()) && !isVerifyExemptPath(ctx.Method(), ctx.Path()) {
		return refused, false, ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "please verify your email address to continue",
			"code":  "email_unverified",
		})
	}

	return state, true, nil
}
