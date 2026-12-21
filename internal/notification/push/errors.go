package push

import "errors"

var (
	ErrInvalidInstallation = errors.New("installation_id is not a Firebase installation ID")
)
