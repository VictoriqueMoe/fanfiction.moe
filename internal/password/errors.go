package password

import "errors"

var (
	ErrMalformedHash = errors.New("password hash is not a supported argon2id hash")
	ErrInvalidParams = errors.New("argon2id parameters are out of range")
)
