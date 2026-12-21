package sitemap

import "errors"

var (
	ErrNoSuchFile    = errors.New("no such sitemap file")
	ErrBadSigningKey = errors.New("a signing key fingerprint is 64 hex digits, with or without colons between each pair")
)
