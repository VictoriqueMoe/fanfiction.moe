package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engine"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	RateLimitSubject func(ctx fiber.Ctx) (string, error)

	RateLimiter struct {
		cache       *cache.Manager
		settingsSvc settings.Service
	}
)

const (
	maxSubjectLength    = 192
	hashedSubjectPrefix = "sha256:"

	tooManyRequestsMessage = "too many requests, please try again later"
)

func NewRateLimiter(cacheManager *cache.Manager, settingsSvc settings.Service) *RateLimiter {
	return &RateLimiter{cache: cacheManager, settingsSvc: settingsSvc}
}

func (l *RateLimiter) Limit(namespace cache.Namespace, limit *config.SiteSettingDef, subject RateLimitSubject) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		who, err := subject(ctx)
		if err != nil {
			return err
		}

		if who == "" {
			return ctx.Next()
		}

		allowance := l.allow(ctx, namespace, limit, who)
		if !allowance.Allowed {
			return refuse(ctx, retryAfterSeconds(allowance.RetryAfter), fiber.Map{"error": tooManyRequestsMessage})
		}

		return ctx.Next()
	}
}

func (l *RateLimiter) allow(ctx fiber.Ctx, namespace cache.Namespace, limit *config.SiteSettingDef, who string) engine.Allowance {
	allowance, err := l.cache.Allow(ctx.Context(), namespace.Key(boundSubject(who)), l.settingsSvc.GetInt(ctx.Context(), limit), namespace.TTL)
	if err != nil {
		logger.Ctx(ctx.Context()).Warn().
			Err(err).
			Str("namespace", namespace.Prefix).
			Msg("rate limit store failed, letting the request through")

		return engine.Allowance{Allowed: true}
	}

	return allowance
}

func refuse(ctx fiber.Ctx, retryAfter int64, body fiber.Map) error {
	if retryAfter > 0 {
		ctx.Set(fiber.HeaderRetryAfter, strconv.FormatInt(retryAfter, 10))
	}

	return ctx.Status(fiber.StatusTooManyRequests).JSON(body)
}

func ByClientIP(ctx fiber.Ctx) (string, error) {
	return "ip:" + clientIP(ctx), nil
}

func ByAccount(field string) RateLimitSubject {
	return func(ctx fiber.Ctx) (string, error) {
		value, ok := normalisedBodyField(ctx, field)
		if !ok {
			return "account:ip:" + clientIP(ctx), nil
		}

		return AccountSubject(field, value), nil
	}
}

func AccountSubject(field, value string) string {
	return "account:" + field + ":" + strings.ToLower(strings.TrimSpace(value))
}

func ByUser(ctx fiber.Ctx) (string, error) {
	userID, ok := ctx.Locals("userID").(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return "", ErrRateLimitWithoutUser
	}

	return "user:" + userID.String(), nil
}

func boundSubject(subject string) string {
	if len(subject) <= maxSubjectLength && !strings.HasPrefix(subject, hashedSubjectPrefix) {
		return subject
	}

	sum := sha256.Sum256([]byte(subject))

	return hashedSubjectPrefix + hex.EncodeToString(sum[:])
}

func retryAfterSeconds(remaining time.Duration) int64 {
	seconds := int64((remaining + time.Second - 1) / time.Second)

	return max(seconds, 1)
}

func normalisedBodyField(ctx fiber.Ctx, field string) (string, bool) {
	if utils.IsMultipart(ctx) {
		return "", false
	}

	var body map[string]json.RawMessage
	if err := json.Unmarshal(ctx.Body(), &body); err != nil {
		return "", false
	}

	var value string
	if err := json.Unmarshal(body[field], &value); err != nil {
		return "", false
	}

	value = strings.ToLower(strings.TrimSpace(value))

	return value, value != ""
}

func clientIP(ctx fiber.Ctx) string {
	if ip, ok := ctx.Locals("client_ip").(string); ok && ip != "" {
		return ip
	}

	return ctx.IP()
}
