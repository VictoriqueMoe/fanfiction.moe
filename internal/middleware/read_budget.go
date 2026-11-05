package middleware

import (
	"strconv"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	readBurstLimit = 60
	readSoftLimit  = 300
	readDailyLimit = 2000

	ReadChallengeCode = "read_challenge"
	ReadLimitCode     = "read_limit"

	refusedBurst     = "burst"
	refusedDaily     = "daily"
	refusedChallenge = "challenge"
	exemptCrawler    = "crawler"
)

type (
	ReadBudget struct {
		cache       *cache.Manager
		settingsSvc settings.Service
		crawlers    *dronebl.Checker
	}
)

func NewReadBudget(cacheManager *cache.Manager, settingsSvc settings.Service, crawlers *dronebl.Checker) *ReadBudget {
	return &ReadBudget{cache: cacheManager, settingsSvc: settingsSvc, crawlers: crawlers}
}

func (b *ReadBudget) Reads() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		allowed, err := b.Charge(ctx, 1)
		if !allowed {
			return err
		}

		return ctx.Next()
	}
}

func OnlyVerifiedCrawlers(crawlers *dronebl.Checker) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if !crawlers.Allowlisted(ctx.Context(), clientIP(ctx)) {
			return ctx.SendStatus(fiber.StatusNotFound)
		}

		return ctx.Next()
	}
}

func (b *ReadBudget) Charge(ctx fiber.Ctx, reads int) (bool, error) {
	ip := clientIP(ctx)
	if b.crawlers.Allowlisted(ctx.Context(), ip) {
		storyReads.WithLabelValues(exemptCrawler).Add(float64(reads))

		return true, nil
	}

	subjects := []string{"ip:" + ip}
	if userID, ok := ctx.Locals("userID").(uuid.UUID); ok && userID != uuid.Nil {
		subjects = append(subjects, "user:"+userID.String())
	}

	challengeOn := b.settingsSvc.GetBool(ctx.Context(), config.SettingTurnstileEnabled)

	for range max(reads, 1) {
		for _, subject := range subjects {
			allowed, err := b.chargeSubject(ctx, subject, challengeOn)
			if !allowed {
				return false, err
			}
		}
	}

	storyReads.WithLabelValues(subjectKind(subjects)).Add(float64(reads))

	return true, nil
}

func subjectKind(subjects []string) string {
	if len(subjects) > 1 {
		return "user"
	}

	return "ip"
}

func (b *ReadBudget) chargeSubject(ctx fiber.Ctx, subject string, challengeOn bool) (bool, error) {
	key := boundSubject(subject)

	burst, err := b.cache.Allow(ctx.Context(), cache.RateLimitReadBurst.Key(key), readBurstLimit, cache.RateLimitReadBurst.TTL)
	if err != nil {
		return b.storeFailed(ctx, err)
	}
	if !burst.Allowed {
		return false, b.refuse(ctx, subject, refusedBurst, ReadLimitCode, retryAfterSeconds(burst.RetryAfter))
	}

	daily, err := b.cache.Allow(ctx.Context(), cache.RateLimitReadDaily.Key(key), readDailyLimit, cache.RateLimitReadDaily.TTL)
	if err != nil {
		return b.storeFailed(ctx, err)
	}
	if !daily.Allowed {
		return false, b.refuse(ctx, subject, refusedDaily, ReadLimitCode, retryAfterSeconds(daily.RetryAfter))
	}

	if !challengeOn {
		return true, nil
	}

	soft, err := b.cache.Allow(ctx.Context(), cache.RateLimitReadSoft.Key(key), readSoftLimit, cache.RateLimitReadSoft.TTL)
	if err != nil {
		return b.storeFailed(ctx, err)
	}
	if soft.Allowed || b.cleared(ctx, key) {
		return true, nil
	}

	return false, b.refuse(ctx, subject, refusedChallenge, ReadChallengeCode, 0)
}

func (b *ReadBudget) cleared(ctx fiber.Ctx, key string) bool {
	passed, err := b.cache.Get[bool](ctx.Context(), cache.ReadChallengePassed.Key(key))

	return err == nil && passed
}

func (b *ReadBudget) storeFailed(ctx fiber.Ctx, err error) (bool, error) {
	logger.Ctx(ctx.Context()).Warn().Err(err).Msg("read budget store failed, letting the request through")

	return true, nil
}

func (b *ReadBudget) refuse(ctx fiber.Ctx, subject, reason, code string, retryAfter int64) error {
	storyReadsRefused.WithLabelValues(reason).Inc()
	logger.Ctx(ctx.Context()).Warn().Str("subject", subject).Str("reason", reason).Str("path", ctx.Path()).Msg("story read refused by the read budget")

	if retryAfter > 0 {
		ctx.Set(fiber.HeaderRetryAfter, strconv.FormatInt(retryAfter, 10))
	}

	message := "you have read a lot today, please confirm you are a person to keep reading"
	if code == ReadLimitCode {
		message = "you have reached today's reading limit, please try again later"
	}

	return ctx.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
		"error": message,
		"code":  code,
	})
}

func (b *ReadBudget) Clear() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		subjects := []string{"ip:" + clientIP(ctx)}
		if userID, ok := ctx.Locals("userID").(uuid.UUID); ok && userID != uuid.Nil {
			subjects = append(subjects, "user:"+userID.String())
		}

		for _, subject := range subjects {
			if err := b.cache.Set(ctx.Context(), cache.ReadChallengePassed.Key(boundSubject(subject)), true); err != nil {
				return err
			}
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	}
}
