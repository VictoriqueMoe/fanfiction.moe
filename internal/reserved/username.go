package reserved

import "strings"

const (
	UsernameChars  = `a-zA-Z0-9_`
	UsernameSource = `[` + UsernameChars + `]+(?:-[` + UsernameChars + `]+)*`
)

var (
	usernamePatterns = []string{"fanfictionmoe", "fanfiction-moe", "fanfiction_moe", "administrator", "moderator", "wrangler"}
)

func IsUsername(username string) bool {
	lower := strings.ToLower(username)

	for _, pattern := range usernamePatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	return false
}
