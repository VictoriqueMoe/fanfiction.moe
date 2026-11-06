package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"
)

const (
	categoryKindUniverse = "universe"
	statusComplete       = "complete"
)

type (
	Backup struct{}
)

func NewBackup() *Backup {
	return &Backup{}
}

func (b *Backup) Name() string {
	return "backup"
}

func (b *Backup) Accepts(src engine.Source) bool {
	if !hasExtension(src.Filename, ".zip") || !util.IsZip(src.Data) {
		return false
	}

	a, err := util.OpenArchive(src.Data)

	return err == nil && a.Has(dto.BackupManifestName)
}

func (b *Backup) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	a, err := util.OpenArchive(src.Data)
	if err != nil {
		return nil, err
	}

	raw, err := a.ReadFile(dto.BackupManifestName)
	if err != nil {
		return nil, err
	}

	var manifest dto.BackupManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}
	if manifest.Format != dto.BackupFormat || manifest.Version > dto.BackupVersion {
		return nil, fmt.Errorf("%w: not a backup this site can read", engine.ErrUnsupported)
	}

	works := make([]engine.Work, 0, len(manifest.Stories))
	for _, story := range manifest.Stories {
		work := engine.Work{
			Title:         story.Title,
			Summary:       story.Summary,
			Notes:         story.Notes,
			Rating:        story.Rating,
			Language:      story.Language,
			Complete:      story.Status == statusComplete,
			IsOneshot:     story.IsOneshot,
			Visibility:    story.Visibility,
			AllowDownload: story.AllowDownload,
			Warnings:      story.Warnings,
			Genres:        story.Genres,
			Tags:          story.Tags,
		}

		for _, category := range story.Categories {
			if category.Kind == categoryKindUniverse {
				work.Universe = category.Name
				continue
			}
			work.Fandoms = append(work.Fandoms, engine.Fandom{Name: category.Name, MediaType: category.MediaType})
		}

		for _, character := range story.Characters {
			work.Characters = append(work.Characters, engine.Character{
				Name:         character.Name,
				Fandom:       character.Category,
				IsOriginal:   character.IsOriginal,
				PairingGroup: character.PairingGroup,
			})
		}

		for _, chapter := range story.Chapters {
			work.Chapters = append(work.Chapters, engine.Chapter{Title: chapter.Title, Body: chapter.Body})
		}

		if story.Cover != "" && a.Has(story.Cover) {
			data, err := a.ReadFile(story.Cover)
			if err != nil {
				return nil, err
			}
			work.Cover = &engine.Cover{Filename: filepath.Base(story.Cover), Data: data}
		}

		works = append(works, work)
	}

	if len(works) == 0 {
		return nil, engine.ErrEmpty
	}

	return works, nil
}
