package snapshot

type (
	Snapshot struct {
		MediaType string   `json:"media_type"`
		Version   int      `json:"version"`
		Source    string   `json:"source"`
		Fandoms   []Fandom `json:"fandoms"`
	}

	Fandom struct {
		Name       string      `json:"name"`
		Aliases    []string    `json:"aliases,omitempty"`
		Characters []Character `json:"characters,omitempty"`
	}

	Character struct {
		Name    string   `json:"name"`
		Aliases []string `json:"aliases,omitempty"`
	}
)
