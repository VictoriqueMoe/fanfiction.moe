package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	CatalogueRepository interface {
		dao.CatalogueDAO
		ApplySeed(ctx context.Context, seed spec.CatalogueSeed, tx ...*sql.Tx) error
	}

	catalogueRepository struct {
		dao.CatalogueDAO

		db *sql.DB
	}
)

func NewCatalogueRepo(handle *sql.DB, d dao.CatalogueDAO) CatalogueRepository {
	return &catalogueRepository{CatalogueDAO: d, db: handle}
}

func (r *catalogueRepository) ApplySeed(ctx context.Context, seed spec.CatalogueSeed, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		for _, fandom := range seed.Fandoms {
			if err := r.seedFandom(ctx, seed.MediaType, fandom, tx); err != nil {
				return fmt.Errorf("seed fandom %q: %w", fandom.Name, err)
			}
		}

		return r.SetSeedVersion(ctx, spec.SeedVersion{MediaType: seed.MediaType, Version: seed.Version}, tx)
	})
}

func (r *catalogueRepository) seedFandom(ctx context.Context, mediaType string, fandom spec.SeedFandom, tx *sql.Tx) error {
	categoryID, err := r.UpsertSeedFandom(ctx, spec.SeedFandomName{MediaType: mediaType, Name: fandom.Name}, tx)
	if err != nil {
		return err
	}

	if err := r.AddSeedFandomAliases(ctx, spec.SeedAliases{OwnerID: categoryID, Aliases: fandom.Aliases}, tx); err != nil {
		return err
	}

	names := make([]string, 0, len(fandom.Characters))
	for _, character := range fandom.Characters {
		names = append(names, character.Name)
	}

	seeded, err := r.UpsertSeedCharacters(ctx, spec.SeedCharacterNames{CategoryID: categoryID, Names: names}, tx)
	if err != nil {
		return err
	}

	ids := make(map[string]uuid.UUID, len(seeded))
	for _, character := range seeded {
		ids[strings.ToLower(character.Name)] = character.ID
	}

	aliases := spec.SeedCharacterAliases{}
	for _, character := range fandom.Characters {
		id, ok := ids[strings.ToLower(character.Name)]
		if !ok {
			continue
		}

		for _, alias := range character.Aliases {
			aliases.CharacterIDs = append(aliases.CharacterIDs, id)
			aliases.Aliases = append(aliases.Aliases, alias)
		}
	}

	return r.AddSeedCharacterAliases(ctx, aliases, tx)
}
