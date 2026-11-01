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
)

var (
	UserRole = Namespace{Prefix: "role:", TTL: noExpiry}

	Setting = Namespace{Prefix: "setting:", TTL: noExpiry}

	SiteInfo = Namespace{Prefix: "siteinfo", TTL: minute}

	RolePermissions = Namespace{Prefix: "authz:role-perms", TTL: minute}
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
