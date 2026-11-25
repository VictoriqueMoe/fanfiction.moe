package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/richtext"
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
	if !util.HasExtension(src.Filename, ".zip") || !util.IsZip(src) {
		return false
	}

	a, err := util.OpenArchive(src)

	return err == nil && a.Has(dto.BackupManifestName)
}

func backupText(version int, value string) string {
	if version > dto.PlainBackupVersion {
		return value
	}

	return richtext.FromPlainText(value)
}

func readManifest(a *util.Archive) (*dto.BackupManifest, error) {
	opened, err := a.Open(dto.BackupManifestName)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = opened.Close()
	}()

	var manifest dto.BackupManifest
	if err := json.NewDecoder(opened).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	return &manifest, nil
}

func (b *Backup) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	a, err := util.OpenArchive(src)
	if err != nil {
		return nil, err
	}

	manifest, err := readManifest(a)
	if err != nil {
		return nil, err
	}
	if manifest.Format != dto.BackupFormat || manifest.Version > dto.BackupVersion {
		return nil, fmt.Errorf("%w: not a backup this site can read", engine.ErrUnsupported)
	}

	works := make([]engine.Work, 0, len(manifest.Stories))
	for _, story := range manifest.Stories {
		work := engine.Work{
			Title:         story.Title,
			Summary:       backupText(manifest.Version, story.Summary),
			Notes:         backupText(manifest.Version, story.Notes),
			Rating:        story.Rating,
			Language:      story.Language,
			Complete:      story.Status == model.FanficStatusComplete,
			IsOneshot:     story.IsOneshot,
			Visibility:    story.Visibility,
			AllowDownload: story.AllowDownload,
			Anonymous:     story.Anonymous,
			Warnings:      story.Warnings,
			Genres:        story.Genres,
			Tags:          story.Tags,
			NoFandom:      len(story.Categories) == 0,
		}

		for _, category := range story.Categories {
			if category.Kind == model.CategoryKindUniverse {
				work.Universe = category.Name
				continue
			}
			work.Fandoms = append(work.Fandoms, engine.Fandom{Name: category.Name, MediaType: category.MediaType})
		}

		groups := map[int][]string{}
		var order []int
		for _, character := range story.Characters {
			work.Characters = append(work.Characters, engine.Character{Name: character.Name, Fandom: character.Category, IsOriginal: character.IsOriginal})

			if character.PairingGroup != nil {
				if _, ok := groups[*character.PairingGroup]; !ok {
					order = append(order, *character.PairingGroup)
				}
				groups[*character.PairingGroup] = append(groups[*character.PairingGroup], character.Name)
			}
		}

		for _, group := range order {
			work.Pairings = append(work.Pairings, engine.Pairing{Kind: model.PairingRomantic, Names: groups[group]})
		}

		for _, pairing := range story.Pairings {
			work.Pairings = append(work.Pairings, engine.Pairing{Kind: model.PairingKind(pairing.Kind), Side: pairing.Side, Names: pairing.Characters})
		}

		for _, chapter := range story.Chapters {
			work.Chapters = append(work.Chapters, engine.Chapter{
				Title:       chapter.Title,
				Body:        chapter.Body,
				NotesBefore: backupText(manifest.Version, chapter.NotesBefore),
				NotesAfter:  backupText(manifest.Version, chapter.NotesAfter),
			})
		}

		for _, picture := range story.Pictures {
			work.Pictures = append(work.Pictures, engine.Picture{
				Source: picture.Source,
				File:   picture.File,
				Size:   a.Size(picture.File),
				Open: func() (io.ReadCloser, error) {
					if !a.Has(picture.File) {
						return nil, fmt.Errorf("%w: %s", engine.ErrMissingPicture, picture.File)
					}

					return a.Open(picture.File)
				},
			})
		}

		if story.Cover != "" && a.Has(story.Cover) {
			cover := story.Cover
			work.Cover = &engine.Cover{
				Filename: filepath.Base(cover),
				Size:     a.Size(cover),
				Open: func() (io.ReadCloser, error) {
					return a.Open(cover)
				},
				Caption: story.CoverCaption,
			}
		}

		works = append(works, work)
	}

	if len(works) == 0 {
		return nil, engine.ErrEmpty
	}

	return works, nil
}
