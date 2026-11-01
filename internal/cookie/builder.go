package cookie

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
)

type (
	Lifetime func(ctx context.Context) time.Duration

	Builder struct {
		settings settings.Service
		name     string
		lifetime Lifetime
	}
)

const (
	hostPrefix    = "__Host-"
	rootPath      = "/"
	expiredMaxAge = -1
	browserMaxAge = 0
	secureScheme  = "https"
)

func NewBuilder(settingsSvc settings.Service, name string, lifetime Lifetime) *Builder {
	return &Builder{settings: settingsSvc, name: name, lifetime: lifetime}
}

func Fixed(lifetime time.Duration) Lifetime {
	return func(context.Context) time.Duration {
		return lifetime
	}
}

func (b *Builder) Cookie(ctx context.Context, value string) (*fiber.Cookie, error) {
	secure, err := b.secure(ctx)
	if err != nil {
		return nil, err
	}

	return b.build(value, int(b.lifetime(ctx)/time.Second), secure), nil
}

func (b *Builder) BrowserCookie(ctx context.Context, value string) (*fiber.Cookie, error) {
	secure, err := b.secure(ctx)
	if err != nil {
		return nil, err
	}

	return b.build(value, browserMaxAge, secure), nil
}

func (b *Builder) ExpiredCookie(ctx context.Context) (*fiber.Cookie, error) {
	secure, err := b.secure(ctx)
	if err != nil {
		return nil, err
	}

	return b.build("", expiredMaxAge, secure), nil
}

func (b *Builder) Token(c fiber.Ctx) (string, error) {
	secure, err := b.secure(c.Context())
	if err != nil {
		return "", err
	}

	return c.Cookies(b.nameFor(secure)), nil
}

func (b *Builder) secure(ctx context.Context) (bool, error) {
	base, err := url.Parse(b.settings.Get(ctx, config.SettingBaseURL))
	if err != nil {
		return false, fmt.Errorf("parse base_url: %w", err)
	}

	return base.Scheme == secureScheme, nil
}

func (b *Builder) nameFor(secure bool) string {
	if secure {
		return hostPrefix + b.name
	}

	return b.name
}

func (b *Builder) build(value string, maxAge int, secure bool) *fiber.Cookie {
	return &fiber.Cookie{
		Name:     b.nameFor(secure),
		Value:    value,
		Path:     rootPath,
		MaxAge:   maxAge,
		Secure:   secure,
		HTTPOnly: true,
		SameSite: fiber.CookieSameSiteLaxMode,
	}
}
