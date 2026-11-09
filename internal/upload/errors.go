package upload

import "errors"

var (
	ErrFileTooLarge    = errors.New("file too large")
	ErrInvalidFileType = errors.New("file must be PNG, JPG, GIF, or WebP")
	ErrTooManyFiles    = errors.New("too many pictures")
	ErrTooManyUploads  = errors.New("too many of your uploads are waiting to be processed, try again when some have finished")
)
