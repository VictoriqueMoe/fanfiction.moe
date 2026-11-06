package spec

import (
	"github.com/google/uuid"
)

type (
	CatalogueSeed struct {
		MediaType string
		Version   int
		Fandoms   []SeedFandom
	}

	SeedFandom struct {
		Name       string
		Aliases    []string
		Characters []SeedCharacter
	}

	SeedCharacter struct {
		Name    string
		Aliases []string
	}

	SeedFandomName struct {
		MediaType string
		Name      string
	}

	SeedAliases struct {
		OwnerID uuid.UUID
		Aliases []string
	}

	SeedCharacterNames struct {
		CategoryID uuid.UUID
		Names      []string
	}

	SeedCharacterAliases struct {
		CharacterIDs []uuid.UUID
		Aliases      []string
	}

	SeedVersion struct {
		MediaType string
		Version   int
	}
)
