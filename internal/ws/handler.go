package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/time/rate"
)

const (
	maxInboundMessageSize = 8 * 1024
	wsTracerName          = "fanfiction.moe/ws"
	localsUserIDKey       = "ws.user_id"
	localsTokenKey        = "ws.token"
	sessionRecheckEvery   = 5 * time.Minute
	readDeadline          = 90 * time.Second

	inboundPerSecond = 100
	inboundBurst     = 200

	rateLimitLogEvery = 5 * time.Second
)

type (
	incomingMessage struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}

	pingData struct {
		Nonce int `json:"nonce,omitempty"`
	}
)

func recoverHandler(conn *websocket.Conn) {
	r := recover()
	if r == nil {
		return
	}

	userID := ""
	if uid, ok := conn.Locals(localsUserIDKey).(uuid.UUID); ok {
		userID = uid.String()
	}

	logger.Log.Error().
		Err(fmt.Errorf("panic: %v", r)).
		Str("user_id", userID).
		Bytes("stack", debug.Stack()).
		Msg("ws handler panic")

	_ = conn.WriteJSON(fiber.Map{"error": "internal error"})
}

func stillAuthorised(sessionMgr *session.Manager, authzSvc authz.Service, token string, userID uuid.UUID) error {
	ctx := context.Background()

	current, err := sessionMgr.Validate(ctx, token)
	if err != nil {
		return fmt.Errorf("session no longer valid: %w", err)
	}
	if current != userID {
		return errSessionMoved
	}

	if authzSvc.IsBanned(ctx, userID) {
		return errBanned
	}

	return nil
}

func OriginAllowed(origin, allowed string) bool {
	if origin == "" || allowed == "" {
		return false
	}

	return origin == strings.TrimSuffix(allowed, "/")
}

func Handler(hub *Hub, sessionMgr *session.Manager, authzSvc authz.Service, settingsSvc settings.Service) fiber.Handler {
	wsHandler := websocket.New(func(conn *websocket.Conn) {
		userID, ok := conn.Locals(localsUserIDKey).(uuid.UUID)
		if !ok {
			return
		}

		logger.Log.Debug().Str("user_id", userID.String()).Msg("ws client connected")
		conn.SetReadLimit(maxInboundMessageSize)
		client := NewClient(userID, conn)

		hub.Register(client)
		defer hub.Unregister(client)

		token, _ := conn.Locals(localsTokenKey).(string)
		lastRecheck := time.Now()

		conn.SetPongHandler(func(string) error {
			if time.Since(lastRecheck) >= sessionRecheckEvery {
				lastRecheck = time.Now()
				if err := stillAuthorised(sessionMgr, authzSvc, token, userID); err != nil {
					logger.Log.Info().Str("user_id", userID.String()).Msg("ws session no longer valid, closing socket")

					return err
				}
			}

			return conn.SetReadDeadline(time.Now().Add(readDeadline))
		})
		_ = conn.SetReadDeadline(time.Now().Add(readDeadline))

		limiter := rate.NewLimiter(inboundPerSecond, inboundBurst)
		var lastLimitLog time.Time

		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err,
					websocket.CloseNormalClosure,
					websocket.CloseGoingAway,
					websocket.CloseNoStatusReceived,
					websocket.CloseAbnormalClosure,
					websocket.CloseServiceRestart,
					websocket.CloseTryAgainLater,
					websocket.CloseTLSHandshake,
				) {
					logger.Log.Warn().Err(err).Str("user_id", userID.String()).Msg("unexpected ws close")
				}
				break
			}

			tokens := limiter.Tokens()
			if !limiter.Allow() {
				recordDropped()

				if now := time.Now(); now.Sub(lastLimitLog) >= rateLimitLogEvery {
					lastLimitLog = now
					logger.Log.Warn().Str("user_id", userID.String()).Float64("tokens", tokens).Msg("ws inbound rate limit exceeded")
				}

				continue
			}

			var msg incomingMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				continue
			}

			recordInbound(msg.Type, tokens)

			handleWSMessage(client, msg, hub)
		}
	}, websocket.Config{
		Origins:           []string{"*"},
		RecoverHandler:    recoverHandler,
		HandshakeTimeout:  10 * time.Second,
		EnableCompression: false,
	})

	return func(ctx fiber.Ctx) error {
		origin := ctx.Get("Origin")
		if !OriginAllowed(origin, settingsSvc.Get(ctx.Context(), config.SettingBaseURL)) {
			logger.Ctx(ctx.Context()).Warn().Str("origin", origin).Msg("ws upgrade rejected: origin not allowed")
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "origin not allowed",
			})
		}

		token, err := sessionMgr.Token(ctx)
		if err != nil {
			return err
		}
		if token == "" {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "authentication required",
			})
		}

		userID, err := sessionMgr.Validate(ctx.Context(), token)
		if err != nil {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid or expired session",
			})
		}

		if authzSvc.IsBanned(ctx.Context(), userID) {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "account is banned",
			})
		}

		ctx.SetLocal(localsUserIDKey, userID)
		ctx.SetLocal(localsTokenKey, token)
		return wsHandler(ctx)
	}
}

func parsePing(raw json.RawMessage) pingData {
	var in pingData
	if len(raw) == 0 {
		return in
	}

	if err := json.Unmarshal(raw, &in); err != nil {
		return pingData{}
	}

	return in
}

func replyPong(client *Client, in pingData) {
	data, err := json.Marshal(Message{Type: "pong", Data: pingData{Nonce: in.Nonce}})
	if err != nil {
		return
	}

	client.enqueue(data)
}

func handleWSMessage(client *Client, msg incomingMessage, hub *Hub) {
	_, span := hub.tracer.Start(
		context.Background(),
		"ws."+msg.Type,
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(
			attribute.String("ws.user_id", client.UserID.String()),
			attribute.String("ws.message_type", msg.Type),
		),
	)
	defer span.End()

	switch msg.Type {
	case "ping":
		replyPong(client, parsePing(msg.Data))
	}
}
