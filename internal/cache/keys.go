package cache

import (
	"strings"
	"time"
)

type (
	Namespace struct {
		Prefix string
		TTL    time.Duration
	}

	Key struct {
		name string
		ttl  time.Duration
	}
)

const (
	noExpiry time.Duration = 0
	minute                 = time.Minute
	hour                   = time.Hour
	day                    = 24 * time.Hour
	week                   = 7 * day
)

var (
	UserRole = Namespace{Prefix: "role:", TTL: noExpiry}

	Setting = Namespace{Prefix: "setting:", TTL: noExpiry}

	SiteInfo = Namespace{Prefix: "siteinfo", TTL: minute}

	RolePermissions = Namespace{Prefix: "authz:role-perms", TTL: minute}

	UserBlockedIDs = Namespace{Prefix: "block:ids:", TTL: noExpiry}

	ViewHashKey = Namespace{Prefix: "views:key:", TTL: 2 * day}

	DroneBL       = Namespace{Prefix: "dronebl:", TTL: day}
	CrawlerRanges = Namespace{Prefix: "dronebl:crawler-ranges", TTL: noExpiry}

	RateLimitRegister           = Namespace{Prefix: "ratelimit:register:", TTL: minute}
	RateLimitLogin              = Namespace{Prefix: "ratelimit:login:", TTL: minute}
	RateLimitResetPassword      = Namespace{Prefix: "ratelimit:reset-password:", TTL: minute}
	RateLimitForgotPassword     = Namespace{Prefix: "ratelimit:forgot-password:", TTL: hour}
	RateLimitSetEmail           = Namespace{Prefix: "ratelimit:set-email:", TTL: hour}
	RateLimitResendVerification = Namespace{Prefix: "ratelimit:resend-verification:", TTL: hour}
	RateLimitCreateCategory     = Namespace{Prefix: "ratelimit:create-category:", TTL: hour}
	RateLimitChatSend           = Namespace{Prefix: "ratelimit:chat-send:", TTL: 5 * time.Second}
	RateLimitImport             = Namespace{Prefix: "ratelimit:import:", TTL: hour}
	RateLimitDownload           = Namespace{Prefix: "ratelimit:download:", TTL: hour}
	RateLimitBackup             = Namespace{Prefix: "ratelimit:backup:", TTL: hour}
	RateLimitReport             = Namespace{Prefix: "ratelimit:report:", TTL: hour}

	RateLimitReadBurst  = Namespace{Prefix: "ratelimit:read-burst:", TTL: minute}
	RateLimitReadSoft   = Namespace{Prefix: "ratelimit:read-soft:", TTL: day}
	RateLimitReadDaily  = Namespace{Prefix: "ratelimit:read-daily:", TTL: day}
	ReadChallengePassed = Namespace{Prefix: "ratelimit:read-cleared:", TTL: day}

	LinkPreview          = Namespace{Prefix: "linkpreview:", TTL: day}
	RateLimitLinkPreview = Namespace{Prefix: "ratelimit:link-preview:", TTL: minute}

	GiphyResponse         = Namespace{Prefix: "giphy:response:", TTL: hour}
	GiphyGifUser          = Namespace{Prefix: "giphy:gif-user:", TTL: week}
	GiphyRateLimitedUntil = Namespace{Prefix: "giphy:rate-limited-until", TTL: noExpiry}

	Sitemap = Namespace{Prefix: "sitemap:", TTL: hour}

	OGImage = Namespace{Prefix: "og:image:", TTL: week}
)

func (n Namespace) Key(parts ...string) Key {
	return Key{name: n.Prefix + strings.Join(parts, ":"), ttl: n.TTL}
}

func (k Key) String() string {
	return k.name
}

func (k Key) WithTTL(ttl time.Duration) Key {
	k.ttl = ttl

	return k
}
