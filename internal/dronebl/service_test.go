package dronebl

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engine"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type deps struct {
	settings *settings.MockService
	resolver *MockResolver
	cache    *cache.Manager
	authz    *authz.MockService
}

func newDeps(t *testing.T) *deps {
	t.Helper()

	return &deps{
		settings: settings.NewMockService(t),
		resolver: NewMockResolver(t),
		cache:    cache.NewManager(engines.NewInMemory(0)),
		authz:    authz.NewMockService(t),
	}
}

func (d *deps) checker() *Checker {
	return New(d.settings, d.cache, d.resolver, feed.New(d.settings, d.cache), d.authz)
}

func newChecker(t *testing.T) (*Checker, *deps) {
	t.Helper()

	d := newDeps(t)
	d.settings.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return("").Maybe()
	d.settings.EXPECT().Get(mock.Anything, config.SettingDroneBLIgnoredClasses).Return("").Maybe()

	return d.checker(), d
}

func listed(class byte) []netip.Addr {
	return []netip.Addr{netip.AddrFrom4([4]byte{127, 0, 0, class})}
}

func notFound() error {
	return &net.DNSError{Err: "no such host", IsNotFound: true}
}

func TestCheck_ListedAddressCarriesItsClass(t *testing.T) {
	// given an address DroneBL answers for
	checker, d := newChecker(t)
	d.resolver.EXPECT().
		LookupNetIP(mock.Anything, "ip4", "165.41.114.190.dnsbl.dronebl.org").
		Return(listed(13), nil).
		Once()

	// when
	verdict := checker.Check(context.Background(), "190.114.41.165")

	// then
	assert.True(t, verdict.Listed)
	assert.Equal(t, []int{13}, verdict.Classes)
}

func TestCheck_CleanAddressIsNotListed(t *testing.T) {
	// given DroneBL answers NXDOMAIN, which is how it reports a clean address
	checker, d := newChecker(t)
	d.resolver.EXPECT().LookupNetIP(mock.Anything, "ip4", mock.Anything).Return(nil, notFound()).Once()

	// when
	verdict := checker.Check(context.Background(), "8.8.8.8")

	// then
	assert.False(t, verdict.Listed)
}

func TestCheck_IPv6IsQueriedInNibbleFormat(t *testing.T) {
	// given a v6 member address
	checker, d := newChecker(t)
	d.resolver.EXPECT().
		LookupNetIP(mock.Anything, "ip4", "4.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.5.1.0.4.5.1.0.0.7.8.3.0.0.0.6.2.dnsbl.dronebl.org").
		Return(listed(17), nil).
		Once()

	// when
	verdict := checker.Check(context.Background(), "2600:387:15:4015::4")

	// then
	assert.True(t, verdict.Listed)
	assert.Equal(t, []int{17}, verdict.Classes)
}

func TestCheck_DNSFailureFailsOpen(t *testing.T) {
	// given the resolver itself is broken, not the address
	checker, d := newChecker(t)
	d.resolver.EXPECT().LookupNetIP(mock.Anything, "ip4", mock.Anything).Return(nil, errors.New("server misbehaving")).Once()

	// when
	verdict := checker.Check(context.Background(), "203.0.113.9")

	// then an unreachable blocklist must never lock the site down
	assert.False(t, verdict.Listed)
}

func TestCheck_VerdictLifetimeDependsOnWhetherTheLookupWorked(t *testing.T) {
	tests := []struct {
		name      string
		lookupErr error
		wantTTL   time.Duration
	}{
		{name: "an answered lookup holds for the verdict ttl", lookupErr: notFound(), wantTTL: cache.DroneBL.TTL},
		{name: "a failed lookup holds only briefly so the address is checked again soon", lookupErr: errors.New("server misbehaving"), wantTTL: failureTTL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given an empty store that expects the verdict in the slot Check reads
			key := cache.DroneBL.Key("203.0.113.9").String()

			store := engine.NewMockEngine(t)
			store.EXPECT().Enabled().Return(true).Maybe()
			store.EXPECT().Get(mock.Anything, key).Return(nil, cache.ErrMiss).Once()
			store.EXPECT().Set(mock.Anything, key, []byte(`{"listed":false}`), tt.wantTTL).Return(nil).Once()

			resolver := NewMockResolver(t)
			resolver.EXPECT().LookupNetIP(mock.Anything, "ip4", mock.Anything).Return(nil, tt.lookupErr).Once()

			cacheMgr := cache.NewManager(store)
			settingsSvc := settings.NewMockService(t)
			checker := New(settingsSvc, cacheMgr, resolver, feed.New(settingsSvc, cacheMgr), authz.NewMockService(t))

			// when
			verdict := checker.Check(context.Background(), "203.0.113.9")

			// then the store saw the expected lifetime, which the mock enforces
			assert.False(t, verdict.Listed)
		})
	}
}

func TestCheck_VerdictIsCachedSoEveryRequestIsNotALookup(t *testing.T) {
	// given one address asked for twice
	checker, d := newChecker(t)
	d.resolver.EXPECT().LookupNetIP(mock.Anything, "ip4", mock.Anything).Return(listed(9), nil).Once()

	// when
	first := checker.Check(context.Background(), "89.187.168.238")
	second := checker.Check(context.Background(), "89.187.168.238")

	// then the resolver is consulted once, which Once() enforces
	assert.True(t, first.Listed)
	assert.True(t, second.Listed)
}

func TestCheck_UnroutableAddressIsNeverSentToDroneBL(t *testing.T) {
	tests := []struct {
		name string
		ip   string
	}{
		{name: "private", ip: "10.0.0.4"},
		{name: "loopback", ip: "127.0.0.1"},
		{name: "junk", ip: "not-an-ip"},
		{name: "empty", ip: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given a resolver that must never be called
			checker, _ := newChecker(t)

			// when
			verdict := checker.Check(context.Background(), tc.ip)

			// then no expectation was registered, so any lookup would fail the test
			assert.False(t, verdict.Listed)
		})
	}
}

func TestBlocked_IgnoredClassesLetAMemberThrough(t *testing.T) {
	tests := []struct {
		name    string
		class   byte
		ignored string
		want    bool
	}{
		{name: "no ignore list blocks any listing", class: 13, ignored: "", want: true},
		{name: "the ignored class does not block", class: 13, ignored: "13", want: false},
		{name: "another class still blocks", class: 9, ignored: "13", want: true},
		{name: "several ignored classes", class: 18, ignored: "13, 18", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			d := newDeps(t)
			d.settings.EXPECT().Get(mock.Anything, config.SettingDroneBLIgnoredClasses).Return(tc.ignored).Maybe()
			d.resolver.EXPECT().LookupNetIP(mock.Anything, "ip4", mock.Anything).Return(listed(tc.class), nil).Once()

			// when
			verdict, blocked := d.checker().Blocked(context.Background(), "203.0.113.44")

			// then
			require.True(t, verdict.Listed)
			assert.Equal(t, tc.want, blocked)
		})
	}
}

func TestAllowlisted(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{name: "an address the operator rescued", ip: "203.0.113.7", want: true},
		{name: "a verified search crawler", ip: "66.249.64.5", want: true},
		{name: "anyone else", ip: "198.51.100.7", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given an operator allowlist and the crawler ranges the refresh job stored
			d := newDeps(t)
			d.settings.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return("203.0.113.0/24").Maybe()
			require.NoError(t, d.cache.Set(context.Background(), cache.CrawlerRanges.Key(), map[string][]netip.Prefix{
				"google": {netip.MustParsePrefix("66.249.64.0/27")},
			}))

			// when
			got, err := d.checker().Allowlisted(context.Background(), tc.ip, uuid.Nil)

			// then the resolver is never consulted
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAllowlisted_SignedInMembers(t *testing.T) {
	tests := []struct {
		name  string
		admin bool
		want  bool
	}{
		{name: "a member who can open the admin panel", admin: true, want: true},
		{name: "any other member", admin: false, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given an address on no list and a signed-in member
			userID := uuid.New()
			d := newDeps(t)
			d.settings.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return("").Once()
			d.authz.EXPECT().Can(mock.Anything, userID, authz.PermViewAdminPanel).Return(tc.admin).Once()

			// when
			got, err := d.checker().Allowlisted(context.Background(), "198.51.100.7", userID)

			// then only staff get past it
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAllowlisted_ReportsAFailedRangeRead(t *testing.T) {
	// given an empty operator allowlist and a cache that fails rather than misses
	store := engine.NewMockEngine(t)
	store.EXPECT().Enabled().Return(true).Maybe()
	store.EXPECT().Get(mock.Anything, cache.CrawlerRanges.Key().String()).Return(nil, errors.New("connection refused")).Once()

	cacheMgr := cache.NewManager(store)
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return("").Once()
	checker := New(settingsSvc, cacheMgr, NewMockResolver(t), feed.New(settingsSvc, cacheMgr), authz.NewMockService(t))

	// when
	got, err := checker.Allowlisted(context.Background(), "66.249.64.5", uuid.Nil)

	// then the caller hears about it instead of treating the crawler as a stranger
	require.ErrorContains(t, err, "connection refused")
	assert.False(t, got)
}

func TestEnabled(t *testing.T) {
	// given
	d := newDeps(t)
	d.settings.EXPECT().GetBool(mock.Anything, config.SettingDroneBLEnabled).Return(false).Once()

	// when
	got := d.checker().Enabled(context.Background())

	// then
	assert.False(t, got)
}
