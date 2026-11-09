package controllers

import (
	"errors"
)

var (
	errUnnamedDownload = errors.New("the download has no usable file name")
)
