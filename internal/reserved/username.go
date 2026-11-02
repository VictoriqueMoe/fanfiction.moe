package reserved

const (
	UsernameChars  = `a-zA-Z0-9_`
	UsernameSource = `[` + UsernameChars + `]+(?:-[` + UsernameChars + `]+)*`
)
