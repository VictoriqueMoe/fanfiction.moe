package reserved

import "strings"

var pathSegments = map[string]bool{
	"about":           true,
	"admin":           true,
	"announcements":   true,
	"api":             true,
	"app":             true,
	"bookmarks":       true,
	"browse":          true,
	"categories":      true,
	"characters":      true,
	"content-policy":  true,
	"debug":           true,
	"forgot-password": true,
	"health":          true,
	"help":            true,
	"livez":           true,
	"login":           true,
	"logout":          true,
	"metrics":         true,
	"notifications":   true,
	"og-image":        true,
	"privacy":         true,
	"register":        true,
	"reset-password":  true,
	"robots":          true,
	"search":          true,
	"series":          true,
	"settings":        true,
	"sitemap":         true,
	"stories":         true,
	"subscriptions":   true,
	"terms":           true,
	"universes":       true,
	"uploads":         true,
	"user":            true,
	"users":           true,
	"verify-email":    true,
	"wrangling":       true,
}

func IsPathSegment(segment string) bool {
	return pathSegments[strings.ToLower(segment)]
}
