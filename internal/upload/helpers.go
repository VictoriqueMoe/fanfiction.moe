package upload

import (
	"strings"
)

const (
	urlPrefix = "/uploads/"
)

func URLForKey(key string) string {
	return urlPrefix + key
}

func keyFromURL(urlPath string) (string, bool) {
	key, ok := strings.CutPrefix(urlPath, urlPrefix)

	return key, ok && key != ""
}
