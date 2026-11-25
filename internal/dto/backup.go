package dto

const (
	BackupManifestName = "fanfiction-moe.json"
	BackupFormat       = "fanfiction.moe backup"
	BackupVersion      = 2
	PlainBackupVersion = 1
)

type (
	BackupManifest struct {
		Format     string        `json:"format"`
		Version    int           `json:"version"`
		ExportedAt string        `json:"exported_at"`
		Stories    []BackupStory `json:"stories"`
	}

	BackupStory struct {
		Title         string            `json:"title"`
		Summary       string            `json:"summary"`
		Notes         string            `json:"notes"`
		Rating        string            `json:"rating"`
		Language      string            `json:"language"`
		Status        string            `json:"status"`
		IsOneshot     bool              `json:"is_oneshot"`
		Visibility    string            `json:"visibility"`
		AllowDownload bool              `json:"allow_download"`
		Anonymous     bool              `json:"anonymous,omitempty"`
		Warnings      []string          `json:"warnings"`
		Genres        []string          `json:"genres"`
		Tags          []string          `json:"tags"`
		Categories    []BackupCategory  `json:"categories"`
		Characters    []BackupCharacter `json:"characters"`
		Pairings      []BackupPairing   `json:"pairings,omitempty"`
		Cover         string            `json:"cover,omitempty"`
		CoverCaption  string            `json:"cover_caption,omitempty"`
		CoverKey      string            `json:"-"`
		Chapters      []BackupChapter   `json:"chapters"`
		Pictures      []BackupPicture   `json:"pictures,omitempty"`
		PublishedAt   string            `json:"published_at,omitempty"`
		UpdatedAt     string            `json:"updated_at"`
	}

	BackupCategory struct {
		Name      string `json:"name"`
		Kind      string `json:"kind"`
		MediaType string `json:"media_type,omitempty"`
	}

	BackupCharacter struct {
		Name         string `json:"name"`
		Category     string `json:"category"`
		IsOriginal   bool   `json:"is_original"`
		PairingGroup *int   `json:"pairing_group,omitempty"`
	}

	BackupPairing struct {
		Kind       string   `json:"kind"`
		Side       bool     `json:"side,omitempty"`
		Characters []string `json:"characters"`
	}

	BackupChapter struct {
		Title       string `json:"title"`
		Body        string `json:"body"`
		NotesBefore string `json:"notes_before,omitempty"`
		NotesAfter  string `json:"notes_after,omitempty"`
	}

	BackupPicture struct {
		Source string `json:"source"`
		File   string `json:"file"`
	}
)
