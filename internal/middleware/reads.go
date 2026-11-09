package middleware

import (
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/logger"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	readLimitCode = "read_limit"
	readCheckCode = "read_challenge"

	readLimitMessage = "you have reached today's reading limit, please try again later"
	readCheckMessage = "you have read a lot today, please confirm you are a person to keep reading"

	refusedMinute = "minute"
	refusedDay    = "day"
	refusedCheck  = "check"
	exemptReader  = "crawler"
)

func (l *RateLimiter) LimitReads(crawlers *dronebl.Checker) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		ip := clientIP(ctx)
		userID, _ := ctx.Locals("userID").(uuid.UUID)

		exempt, err := crawlers.Allowlisted(ctx.Context(), ip, userID)
		if err != nil {
			logger.Ctx(ctx.Context()).Warn().Err(err).Msg("crawler check failed, limiting the request as an ordinary reader")
		}

		if exempt {
			storyReads.WithLabelValues(exemptReader).Inc()

			return ctx.Next()
		}

		readers := readerSubjects(clientNetwork(ctx), userID)
		checkOn := l.settingsSvc.GetBool(ctx.Context(), config.SettingTurnstileEnabled)

		for _, who := range readers {
			if minute := l.allow(ctx, cache.RateLimitReadMinute, config.SettingReadsPerMinute, who); !minute.Allowed {
				return refuseRead(ctx, who, refusedMinute, retryAfterSeconds(minute.RetryAfter), readLimitMessage, readLimitCode)
			}

			if day := l.allow(ctx, cache.RateLimitReadDay, config.SettingReadsPerDay, who); !day.Allowed {
				return refuseRead(ctx, who, refusedDay, retryAfterSeconds(day.RetryAfter), readLimitMessage, readLimitCode)
			}

			if checkOn && !l.allow(ctx, cache.RateLimitReadCheck, config.SettingReadsBeforeCheck, who).Allowed && !l.passedCheck(ctx, who) {
				return refuseRead(ctx, who, refusedCheck, 0, readCheckMessage, readCheckCode)
			}
		}

		storyReads.WithLabelValues(readerKind(userID)).Inc()

		return ctx.Next()
	}
}

func (l *RateLimiter) PassReadCheck() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		userID, _ := ctx.Locals("userID").(uuid.UUID)

		for _, who := range readerSubjects(clientNetwork(ctx), userID) {
			if err := l.cache.Set(ctx.Context(), cache.ReadCheckPassed.Key(boundSubject(who)), true); err != nil {
				return err
			}
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	}
}

func (l *RateLimiter) passedCheck(ctx fiber.Ctx, who string) bool {
	passed, err := l.cache.Get[bool](ctx.Context(), cache.ReadCheckPassed.Key(boundSubject(who)))

	return err == nil && passed
}

func readerSubjects(network string, userID uuid.UUID) []string {
	if userID == uuid.Nil {
		return []string{"ip:" + network}
	}

	return []string{"ip:" + network, "user:" + userID.String()}
}

func readerKind(userID uuid.UUID) string {
	if userID == uuid.Nil {
		return "ip"
	}

	return "user"
}

func refuseRead(ctx fiber.Ctx, who, reason string, retryAfter int64, message, code string) error {
	storyReadsRefused.WithLabelValues(reason).Inc()
	logger.Ctx(ctx.Context()).Warn().Str("subject", who).Str("reason", reason).Str("path", ctx.Path()).Msg("story read refused by the reading limit")

	return refuse(ctx, retryAfter, fiber.Map{"error": message, "code": code})
}
