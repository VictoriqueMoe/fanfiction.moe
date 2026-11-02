package upload

import "errors"

var (
	ErrFileTooLarge     = errors.New("file too large")
	ErrInvalidFileType  = errors.New("file must be PNG, JPG, GIF, or WebP")
	ErrInvalidVideoType = errors.New("file must be MP4, WebM, AVI, or MKV")
)
