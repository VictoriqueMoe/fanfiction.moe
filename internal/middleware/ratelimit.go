package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engine"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/cookie"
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
		passCookies *cookie.Builder
	}
)

const (
	maxSubjectLength    = 192
	hashedSubjectPrefix = "sha256:"
	ipv6SubnetBits      = 64

	tooManyRequestsMessage = "too many requests, please try again later"
)

func NewRateLimiter(cacheManager *cache.Manager, settingsSvc settings.Service) *RateLimiter {
	return &RateLimiter{
		cache:       cacheManager,
		settingsSvc: settingsSvc,
		passCookies: cookie.NewBuilder(settingsSvc, readCheckCookieName, cookie.Fixed(cache.ReadCheckPassed.TTL)),
	}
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
	allowed := l.settingsSvc.GetInt(ctx.Context(), limit)
	if allowed <= 0 {
		return engine.Allowance{Allowed: true}
	}

	allowance, err := l.cache.Allow(ctx.Context(), namespace.Key(boundSubject(who)), allowed, namespace.TTL)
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
	return "ip:" + clientNetwork(ctx), nil
}

func ByAccount(field string) RateLimitSubject {
	return func(ctx fiber.Ctx) (string, error) {
		value, ok := normalisedBodyField(ctx, field)
		if !ok {
			return "account:ip:" + clientNetwork(ctx), nil
		}

		return AccountSubject(field, value), nil
	}
}

func AccountSubject(field, value string) string {
	return "account:" + field + ":" + strings.ToLower(strings.TrimSpace(value))
}

func ByUser(ctx fiber.Ctx) (string, error) {
	userID := signedInID(ctx)
	if userID == uuid.Nil {
		return "", ErrRateLimitWithoutUser
	}

	return "user:" + userID.String(), nil
}

func ByUploader(ctx fiber.Ctx) (string, error) {
	if !utils.IsMultipart(ctx) {
		return "", nil
	}

	return ByUser(ctx)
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

func clientNetwork(ctx fiber.Ctx) string {
	ip := clientIP(ctx)

	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}

	addr = addr.Unmap()
	if !addr.Is6() {
		return addr.String()
	}

	network, err := addr.Prefix(ipv6SubnetBits)
	if err != nil {
		return ip
	}

	return network.String()
}

func clientIP(ctx fiber.Ctx) string {
	if ip, ok := ctx.Locals("client_ip").(string); ok && ip != "" {
		return ip
	}

	return ctx.IP()
}
