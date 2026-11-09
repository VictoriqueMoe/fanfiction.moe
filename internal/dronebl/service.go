package dronebl

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"
)

type (
	Resolver interface {
		LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
	}

	Verdict struct {
		Listed  bool  `json:"listed"`
		Classes []int `json:"classes,omitempty"`
	}

	Checker struct {
		settingsSvc settings.Service
		cache       *cache.Manager
		resolver    Resolver
		crawlers    *feed.Service
		authzSvc    authz.Service
		group       singleflight.Group
	}
)

const (
	lookupTimeout = 2 * time.Second
	failureTTL    = 5 * time.Minute
)

func New(settingsSvc settings.Service, cacheMgr *cache.Manager, resolver Resolver, crawlers *feed.Service, authzSvc authz.Service) *Checker {
	return &Checker{
		settingsSvc: settingsSvc,
		cache:       cacheMgr,
		resolver:    resolver,
		crawlers:    crawlers,
		authzSvc:    authzSvc,
	}
}

func (c *Checker) Enabled(ctx context.Context) bool {
	return c.settingsSvc.GetBool(ctx, config.SettingDroneBLEnabled)
}

func (c *Checker) Allowlisted(ctx context.Context, ip string, userID uuid.UUID) (bool, error) {
	if allowlisted(parseAllowlist(c.settingsSvc.Get(ctx, config.SettingDroneBLAllowlist)), ip) {
		return true, nil
	}

	if userID != uuid.Nil && c.authzSvc.Can(ctx, userID, authz.PermViewAdminPanel) {
		return true, nil
	}

	ranges, err := c.crawlers.Ranges(ctx)
	if err != nil {
		return false, err
	}

	return allowlisted(ranges, ip), nil
}

func (c *Checker) Blocked(ctx context.Context, ip string) (Verdict, bool) {
	verdict := c.Check(ctx, ip)
	if !verdict.Listed {
		return verdict, false
	}

	ignored := parseClassFilter(c.settingsSvc.Get(ctx, config.SettingDroneBLIgnoredClasses))

	return verdict, slices.ContainsFunc(verdict.Classes, func(class int) bool {
		return !ignored[class]
	})
}

func (c *Checker) Check(ctx context.Context, ip string) Verdict {
	name, ok := queryName(ip)
	if !ok {
		return Verdict{}
	}

	key := cache.DroneBL.Key(ip)
	if cached, err := c.cache.Get[Verdict](ctx, key); err == nil {
		return cached
	}

	result, _, _ := c.group.Do(key.String(), func() (any, error) {
		return c.lookup(context.WithoutCancel(ctx), key, name, ip), nil
	})

	verdict, ok := result.(Verdict)
	if !ok {
		return Verdict{}
	}

	return verdict
}

func (c *Checker) lookup(ctx context.Context, key cache.Key, name, ip string) Verdict {
	lookupCtx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()

	answers, err := c.resolver.LookupNetIP(lookupCtx, "ip4", name)
	if err != nil && !isNotFound(err) {
		logger.Ctx(ctx).Warn().Err(err).Str("ip", ip).Msg("dronebl lookup failed, treating the address as clean")
		c.remember(ctx, key.WithTTL(failureTTL), Verdict{})

		return Verdict{}
	}

	classes := classesFrom(answers)
	verdict := Verdict{Listed: len(classes) > 0, Classes: classes}
	c.remember(ctx, key, verdict)

	return verdict
}

func (c *Checker) remember(ctx context.Context, key cache.Key, verdict Verdict) {
	if err := c.cache.Set(ctx, key, verdict); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("dronebl verdict not cached, the next request will look it up again")
	}
}

func isNotFound(err error) bool {
	dnsErr, ok := errors.AsType[*net.DNSError](err)

	return ok && dnsErr.IsNotFound
}
