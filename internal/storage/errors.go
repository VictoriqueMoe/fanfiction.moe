package storage

import "errors"

var (
	ErrBackendUnavailable = errors.New("storage: backend is not enabled")
	ErrDeleteRaced        = errors.New("storage: stored files kept changing backend while they were deleted")
)
