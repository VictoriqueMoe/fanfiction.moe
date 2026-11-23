package ws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/auth/engine"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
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
	localsCredentialKey   = "ws.credential"
	sessionRecheckEvery   = 5 * time.Minute
	readDeadline          = 90 * time.Second
	membershipCheckLimit  = 3 * time.Second

	inboundPerSecond = 100
	inboundBurst     = 200

	rateLimitLogEvery = 5 * time.Second
)

type (
	RoomMembershipChecker interface {
		IsRoomMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error)
	}

	incomingMessage struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}

	pingData struct {
		Nonce int `json:"nonce,omitempty"`
	}

	roomActionData struct {
		RoomID string `json:"room_id"`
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

func stillAuthorised(authn auth.Service, credential engine.Credential, userID uuid.UUID) error {
	user, err := authn.Verify(context.Background(), credential)
	if errors.Is(err, auth.ErrUserBanned) {
		return errBanned
	}
	if err != nil {
		return fmt.Errorf("session no longer valid: %w", err)
	}
	if user.ID != userID {
		return errSessionMoved
	}

	return nil
}

func OriginAllowed(origin, allowed string) bool {
	if origin == "" || allowed == "" {
		return false
	}

	return origin == strings.TrimSuffix(allowed, "/")
}

func ensureRoomMembership(ctx context.Context, memberChecker RoomMembershipChecker, roomID, userID uuid.UUID) bool {
	checkCtx, cancel := context.WithTimeout(ctx, membershipCheckLimit)
	defer cancel()

	isMember, err := memberChecker.IsRoomMember(checkCtx, roomID, userID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("user_id", userID.String()).Str("room_id", roomID.String()).Msg("ws membership check failed")

		return false
	}

	return isMember
}

func parseRoomAction(raw json.RawMessage) (uuid.UUID, bool) {
	var data roomActionData
	if err := json.Unmarshal(raw, &data); err != nil {
		return uuid.Nil, false
	}

	roomID, err := uuid.Parse(data.RoomID)
	if err != nil {
		return uuid.Nil, false
	}

	return roomID, true
}

func Handler(hub *Hub, authn auth.Service, settingsSvc settings.Service, memberChecker RoomMembershipChecker) fiber.Handler {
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

		credential, _ := conn.Locals(localsCredentialKey).(engine.Credential)
		lastRecheck := time.Now()

		conn.SetPongHandler(func(string) error {
			if time.Since(lastRecheck) >= sessionRecheckEvery {
				lastRecheck = time.Now()
				if err := stillAuthorised(authn, credential, userID); err != nil {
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
				wsInboundDropped.Inc()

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

			handleWSMessage(client, msg, hub, memberChecker)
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

		credential, err := authn.Credential(ctx)
		if errors.Is(err, auth.ErrNotSignedIn) {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "authentication required",
			})
		}
		if err != nil {
			return err
		}

		user, err := authn.Verify(ctx.Context(), credential)
		if errors.Is(err, auth.ErrUserBanned) {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "account is banned",
			})
		}
		if err != nil {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid or expired session",
			})
		}

		ctx.SetLocal(localsUserIDKey, user.ID)
		ctx.SetLocal(localsCredentialKey, credential)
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

func handleWSMessage(client *Client, msg incomingMessage, hub *Hub, memberChecker RoomMembershipChecker) {
	userID := client.UserID

	spanCtx, span := hub.tracer.Start(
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

	case "join_room":
		roomID, ok := parseRoomAction(msg.Data)
		if !ok {
			return
		}
		if !ensureRoomMembership(spanCtx, memberChecker, roomID, userID) {
			return
		}
		hub.AddViewer(roomID, userID)

	case "leave_room":
		roomID, ok := parseRoomAction(msg.Data)
		if !ok {
			return
		}
		hub.RemoveViewer(roomID, userID)
	}
}
