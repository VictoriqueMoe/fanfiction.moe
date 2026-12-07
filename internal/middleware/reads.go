package middleware

import (
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engine"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/token"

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

	readCheckCookieName    = "ffm_read_check"
	storyMetaWithheldLocal = "story_meta_withheld"
)

func (l *RateLimiter) LimitReads(crawlers *dronebl.Checker) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		ip := clientIP(ctx)
		userID := signedInID(ctx)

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
		checkDue := ""

		for _, who := range readers {
			if minute := l.allow(ctx, cache.RateLimitReadMinute, config.SettingReadsPerMinute, who); !minute.Allowed {
				return refuseRead(ctx, who, refusedMinute, retryAfterSeconds(minute.RetryAfter), readLimitMessage, readLimitCode)
			}

			if day := l.allow(ctx, cache.RateLimitReadDay, config.SettingReadsPerDay, who); !day.Allowed {
				return refuseRead(ctx, who, refusedDay, retryAfterSeconds(day.RetryAfter), readLimitMessage, readLimitCode)
			}

			if checkOn && !l.allow(ctx, cache.RateLimitReadCheck, config.SettingReadsBeforeCheck, who).Allowed {
				checkDue = who
			}
		}

		if checkDue != "" && !l.holdsReadPass(ctx) {
			return refuseRead(ctx, checkDue, refusedCheck, 0, readCheckMessage, readCheckCode)
		}

		storyReads.WithLabelValues(readerKind(userID)).Inc()

		return ctx.Next()
	}
}

func (l *RateLimiter) MeterStoryPages(crawlers *dronebl.Checker) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if !l.ownAllowance(ctx, crawlers, cache.RateLimitPageMinute, cache.RateLimitPageDay).Allowed {
			ctx.SetLocal(storyMetaWithheldLocal, true)
		}

		return ctx.Next()
	}
}

func (l *RateLimiter) LimitComments(crawlers *dronebl.Checker) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		allowance := l.ownAllowance(ctx, crawlers, cache.RateLimitCommentMinute, cache.RateLimitCommentDay)
		if !allowance.Allowed {
			return refuse(ctx, retryAfterSeconds(allowance.RetryAfter), fiber.Map{"error": tooManyRequestsMessage})
		}

		return ctx.Next()
	}
}

func StoryMetaWithheld(ctx fiber.Ctx) bool {
	withheld, _ := ctx.Locals(storyMetaWithheldLocal).(bool)

	return withheld
}

func (l *RateLimiter) PassReadCheck() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if !l.settingsSvc.GetBool(ctx.Context(), config.SettingTurnstileEnabled) {
			return ctx.SendStatus(fiber.StatusNoContent)
		}

		issued, err := token.New()
		if err != nil {
			return err
		}

		if err := l.cache.Set(ctx.Context(), cache.ReadCheckPassed.Key(token.Hash(issued)), true); err != nil {
			return err
		}

		pass, err := l.passCookies.Cookie(ctx.Context(), issued)
		if err != nil {
			return err
		}

		ctx.Cookie(pass)

		return ctx.SendStatus(fiber.StatusNoContent)
	}
}

func (l *RateLimiter) holdsReadPass(ctx fiber.Ctx) bool {
	presented, err := l.passCookies.Token(ctx)
	if err != nil {
		logger.Ctx(ctx.Context()).Warn().Err(err).Msg("could not read the person check pass, asking for the check again")
		return false
	}

	if presented == "" {
		return false
	}

	pass := token.Hash(presented)

	issued, err := l.cache.Get[bool](ctx.Context(), cache.ReadCheckPassed.Key(pass))
	if err != nil || !issued {
		return false
	}

	return l.allow(ctx, cache.RateLimitReadPass, config.SettingReadsBeforeCheck, pass).Allowed
}

func (l *RateLimiter) ownAllowance(ctx fiber.Ctx, crawlers *dronebl.Checker, perMinute, perDay cache.Namespace) engine.Allowance {
	userID := signedInID(ctx)

	exempt, err := crawlers.Allowlisted(ctx.Context(), clientIP(ctx), userID)
	if err != nil {
		logger.Ctx(ctx.Context()).Warn().Err(err).Msg("crawler check failed, limiting the request as an ordinary reader")
	}

	if exempt {
		return engine.Allowance{Allowed: true}
	}

	for _, who := range readerSubjects(clientNetwork(ctx), userID) {
		if minute := l.allow(ctx, perMinute, config.SettingReadsPerMinute, who); !minute.Allowed {
			return minute
		}

		if day := l.allow(ctx, perDay, config.SettingReadsPerDay, who); !day.Allowed {
			return day
		}
	}

	return engine.Allowance{Allowed: true}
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
