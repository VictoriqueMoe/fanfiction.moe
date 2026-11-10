package og

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"slices"
	"strings"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"

	"github.com/google/uuid"
	_ "golang.org/x/image/webp"
)

type (
	ImageService struct {
		fanficRepo    repository.FanficRepository
		characterRepo repository.CharacterRepository
		storage       storage.Service
		settings      settings.Service
		cache         *cache.Manager
		painter       *painter
	}
)

const (
	uploadsPrefix = "/uploads/"
)

func NewImageService(fanficRepo repository.FanficRepository, characterRepo repository.CharacterRepository, storageSvc storage.Service, settingsSvc settings.Service, cacheMgr *cache.Manager) (*ImageService, error) {
	fonts, err := loadFonts()
	if err != nil {
		return nil, err
	}

	return &ImageService{fanficRepo: fanficRepo, characterRepo: characterRepo, storage: storageSvc, settings: settingsSvc, cache: cacheMgr, painter: &painter{fonts: fonts}}, nil
}

func (s *ImageService) CharacterPicture(ctx context.Context, id uuid.UUID) ([]byte, error) {
	character, err := s.characterRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if character == nil || !strings.HasPrefix(character.Image.URL, uploadsPrefix) {
		return nil, ErrNotFound
	}

	return s.cache.Load(ctx, cache.OGImage.Key(id.String(), character.Image.URL), func(ctx context.Context) ([]byte, error) {
		picture, err := s.cover(ctx, character.Image.URL)
		if err != nil {
			return nil, err
		}

		var out bytes.Buffer
		if err := jpeg.Encode(&out, picture, &jpeg.Options{Quality: jpegQuality}); err != nil {
			return nil, fmt.Errorf("encode the picture of character %s: %w", id, err)
		}

		return out.Bytes(), nil
	})
}

func (s *ImageService) StoryCard(ctx context.Context, id uuid.UUID) ([]byte, error) {
	story, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if story == nil || story.Status == model.FanficStatusDraft || story.Visibility != publicVisibility {
		return nil, ErrNotFound
	}

	return s.cache.Load(ctx, cache.OGImage.Key(id.String(), story.UpdatedAt), func(ctx context.Context) ([]byte, error) {
		fandoms := make([]string, 0, len(story.Relations.Categories))
		for _, category := range story.Relations.Categories {
			fandoms = append(fandoms, category.Name)
		}

		restricted := slices.Contains(adultRatings, story.Rating)
		author := story.Author.DisplayName
		if author == "" {
			author = story.Author.Username
		}

		card := storyCard{
			Title:      story.Title,
			Author:     author,
			Fandoms:    fandoms,
			Rating:     story.Rating,
			Words:      story.WordCount,
			Chapters:   story.ChapterCount,
			Complete:   story.Status == model.FanficStatusComplete,
			Restricted: restricted,
			Site:       s.settings.Get(ctx, config.SettingSiteName),
			Seed:       id.String(),
		}

		if restricted {
			return s.painter.story(card, nil)
		}

		card.Summary = strings.Join(strings.Fields(story.Summary), " ")

		var cover image.Image
		if story.Cover.URL != "" {
			cover, err = s.cover(ctx, story.Cover.URL)
			if err != nil {
				return nil, err
			}
		}

		return s.painter.story(card, cover)
	})
}

func (s *ImageService) cover(ctx context.Context, url string) (image.Image, error) {
	key, ok := strings.CutPrefix(url, uploadsPrefix)
	if !ok || key == "" {
		return nil, fmt.Errorf("cover %q is not a stored upload", url)
	}

	info, err := s.storage.Stat(ctx, key)
	if err != nil {
		return nil, err
	}

	reader, err := s.storage.Open(ctx, info)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	decoded, _, err := image.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("decode cover %s: %w", key, err)
	}

	return decoded, nil
}
