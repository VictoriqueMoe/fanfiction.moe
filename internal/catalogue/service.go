package catalogue

import (
	"compress/gzip"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/catalogue/snapshot"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
)

type (
	Service interface {
		Seed(ctx context.Context) (int, error)
	}

	service struct {
		repo      repository.CatalogueRepository
		snapshots fs.FS
	}
)

const (
	snapshotDir  = "data"
	maxNameRunes = 100
)

var (
	//go:embed data/*.json.gz
	embedded embed.FS
)

func NewService(repo repository.CatalogueRepository) Service {
	return &service{repo: repo, snapshots: embedded}
}

func (s *service) Seed(ctx context.Context) (int, error) {
	entries, err := fs.ReadDir(s.snapshots, snapshotDir)
	if err != nil {
		return 0, fmt.Errorf("list catalogue snapshots: %w", err)
	}

	seeded := 0
	for _, entry := range entries {
		loaded, err := s.load(path.Join(snapshotDir, entry.Name()))
		if err != nil {
			return seeded, err
		}

		applied, err := s.repo.SeedVersion(ctx, loaded.MediaType)
		if err != nil {
			return seeded, err
		}
		if applied >= loaded.Version {
			continue
		}

		seed := toSeed(loaded)
		if err := s.repo.ApplySeed(ctx, seed); err != nil {
			return seeded, fmt.Errorf("seed %s catalogue: %w", loaded.MediaType, err)
		}

		logger.Ctx(ctx).Info().Str("media_type", loaded.MediaType).Int("version", loaded.Version).Int("fandoms", len(seed.Fandoms)).Msg("seeded the catalogue")
		seeded += len(seed.Fandoms)
	}

	return seeded, nil
}

func (s *service) load(name string) (*snapshot.Snapshot, error) {
	file, err := s.snapshots.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open catalogue snapshot %s: %w", name, err)
	}
	defer file.Close()

	reader, err := gzip.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("unzip catalogue snapshot %s: %w", name, err)
	}
	defer reader.Close()

	var loaded snapshot.Snapshot
	if err := json.NewDecoder(reader).Decode(&loaded); err != nil {
		return nil, fmt.Errorf("read catalogue snapshot %s: %w", name, err)
	}

	return &loaded, nil
}

func toSeed(loaded *snapshot.Snapshot) spec.CatalogueSeed {
	seed := spec.CatalogueSeed{MediaType: loaded.MediaType, Version: loaded.Version}
	taken := map[string]bool{}

	for _, fandom := range loaded.Fandoms {
		name, ok := cleanName(fandom.Name)
		if !ok || taken[strings.ToLower(name)] {
			continue
		}
		taken[strings.ToLower(name)] = true

		seed.Fandoms = append(seed.Fandoms, spec.SeedFandom{
			Name:       name,
			Aliases:    cleanAliases(name, fandom.Aliases),
			Characters: cleanCharacters(fandom.Characters),
		})
	}

	return seed
}

func cleanCharacters(characters []snapshot.Character) []spec.SeedCharacter {
	cleaned := make([]spec.SeedCharacter, 0, len(characters))
	taken := map[string]bool{}

	for _, character := range characters {
		name, ok := cleanName(character.Name)
		if !ok || taken[strings.ToLower(name)] {
			continue
		}
		taken[strings.ToLower(name)] = true

		cleaned = append(cleaned, spec.SeedCharacter{Name: name, Aliases: cleanAliases(name, character.Aliases)})
	}

	return cleaned
}

func cleanAliases(name string, aliases []string) []string {
	cleaned := make([]string, 0, len(aliases))
	taken := map[string]bool{strings.ToLower(name): true}

	for _, alias := range aliases {
		alias, ok := cleanName(alias)
		if !ok || taken[strings.ToLower(alias)] {
			continue
		}
		taken[strings.ToLower(alias)] = true

		cleaned = append(cleaned, alias)
	}

	return cleaned
}

func cleanName(raw string) (string, bool) {
	name := strings.Join(strings.Fields(raw), " ")

	return name, name != "" && utf8.RuneCountInString(name) <= maxNameRunes
}
