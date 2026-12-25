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

	User = Namespace{Prefix: "user:v2:", TTL: noExpiry}

	Setting = Namespace{Prefix: "setting:", TTL: noExpiry}

	SiteInfo = Namespace{Prefix: "siteinfo", TTL: minute}

	RolePermissions = Namespace{Prefix: "authz:role-perms", TTL: minute}

	UserBlockedIDs = Namespace{Prefix: "block:ids:", TTL: noExpiry}

	Character     = Namespace{Prefix: "character:v2:", TTL: noExpiry}
	CharacterCast = Namespace{Prefix: "character-cast:v2:", TTL: noExpiry}

	Category = Namespace{Prefix: "category:v2:", TTL: noExpiry}

	ViewHashKey = Namespace{Prefix: "views:key:", TTL: 2 * day}
	ViewQueue   = Namespace{Prefix: "views:queue", TTL: noExpiry}

	DroneBL       = Namespace{Prefix: "dronebl:", TTL: day}
	CrawlerRanges = Namespace{Prefix: "dronebl:crawler-ranges", TTL: noExpiry}

	RateLimitRegister           = Namespace{Prefix: "ratelimit:register:", TTL: minute}
	RateLimitLogin              = Namespace{Prefix: "ratelimit:login:", TTL: minute}
	RateLimitResetPassword      = Namespace{Prefix: "ratelimit:reset-password:", TTL: minute}
	RateLimitForgotPassword     = Namespace{Prefix: "ratelimit:forgot-password:", TTL: hour}
	RateLimitSetEmail           = Namespace{Prefix: "ratelimit:set-email:", TTL: hour}
	RateLimitResendVerification = Namespace{Prefix: "ratelimit:resend-verification:", TTL: hour}
	RateLimitChatSend           = Namespace{Prefix: "ratelimit:chat-send:", TTL: 5 * time.Second}
	RateLimitLinkPreview        = Namespace{Prefix: "ratelimit:link-preview:", TTL: minute}
	RateLimitUploads            = Namespace{Prefix: "ratelimit:uploads:", TTL: minute}
	RateLimitReadMinute         = Namespace{Prefix: "ratelimit:read-minute:", TTL: minute}
	RateLimitReadDay            = Namespace{Prefix: "ratelimit:read-day:", TTL: day}
	RateLimitReadCheck          = Namespace{Prefix: "ratelimit:read-check:", TTL: day}
	ReadCheckPassed             = Namespace{Prefix: "ratelimit:read-check-passed:", TTL: day}
	RateLimitReadPass           = Namespace{Prefix: "ratelimit:read-pass:", TTL: day}
	RateLimitPageMinute         = Namespace{Prefix: "ratelimit:page-minute:", TTL: minute}
	RateLimitPageDay            = Namespace{Prefix: "ratelimit:page-day:", TTL: day}
	RateLimitCommentMinute      = Namespace{Prefix: "ratelimit:comment-minute:", TTL: minute}
	RateLimitCommentDay         = Namespace{Prefix: "ratelimit:comment-day:", TTL: day}

	LinkPreview = Namespace{Prefix: "linkpreview:", TTL: day}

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
