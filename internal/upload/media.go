package upload

import (
	"context"
	"fmt"
	"io"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/media"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
)

type (
	FileUpload struct {
		ContentType string
		Filename    string
		Size        int64
		IsSpoiler   bool
		Open        func() (io.ReadCloser, error)
	}

	MediaRecord struct {
		File      FileUpload
		MediaURL  string
		Filename  string
		SortOrder int
		Width     int
		Height    int
	}

	MediaTarget struct {
		SubDir string
		Record func(r MediaRecord) (int64, error)
	}

	ValidatedMedia struct {
		files []FileUpload
	}
)

func ValidateMedia(ctx context.Context, settingsSvc settings.Service, files []FileUpload) (ValidatedMedia, error) {
	if len(files) == 0 {
		return ValidatedMedia{}, nil
	}

	if err := CheckAttachmentCount(ctx, settingsSvc, len(files)); err != nil {
		return ValidatedMedia{}, err
	}

	for _, f := range files {
		if err := ValidateMediaFile(ctx, settingsSvc, f); err != nil {
			return ValidatedMedia{}, err
		}
	}

	return ValidatedMedia{files: files}, nil
}

func CheckAttachmentCount(ctx context.Context, settingsSvc settings.Service, count int) error {
	limit := settingsSvc.GetInt(ctx, config.SettingMaxAttachments)
	if count > limit {
		return fmt.Errorf("%w: at most %d per comment or letter", ErrTooManyFiles, limit)
	}

	return nil
}

func ValidateMediaFile(ctx context.Context, settingsSvc settings.Service, f FileUpload) error {
	maxSize := int64(settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	if f.Size > maxSize {
		return fmt.Errorf("%w: file size %dMB exceeds maximum %dMB", ErrFileTooLarge, f.Size/(1024*1024), maxSize/(1024*1024))
	}

	r, err := f.Open()
	if err != nil {
		return fmt.Errorf("open media: %w", err)
	}
	defer r.Close()

	sniffed, wrapped, err := DetectContentType(r)
	if err != nil {
		return err
	}
	if _, ok := AllowedImageTypes[sniffed]; !ok {
		return ErrInvalidFileType
	}

	width, height := media.DecodeDimensions(wrapped)
	if width == 0 || height == 0 {
		return nil
	}

	return bounds.ImagePixels(width, height, settingsSvc.GetInt(ctx, config.SettingMaxImagePixels))
}

func ProbeMediaDimensions(f FileUpload) (int, int) {
	r, err := f.Open()
	if err != nil {
		return 0, 0
	}
	defer r.Close()

	return media.DecodeDimensions(r)
}

func (r MediaRecord) NewMedia(targetID uuid.UUID) spec.NewMedia {
	return spec.NewMedia{
		TargetID:  targetID,
		MediaURL:  r.MediaURL,
		Filename:  r.Filename,
		SortOrder: r.SortOrder,
		IsSpoiler: r.File.IsSpoiler,
	}
}

func (v ValidatedMedia) Save(ctx context.Context, uploads Service, target MediaTarget) ([]dto.MediaResponse, error) {
	if len(v.files) == 0 {
		return nil, nil
	}

	saved := make([]dto.MediaResponse, 0, len(v.files))
	for i, f := range v.files {
		resp, err := saveMediaFile(ctx, uploads, target, i, f)
		if err != nil {
			DiscardSaved(uploads, saved)

			return nil, err
		}

		saved = append(saved, *resp)
	}

	return saved, nil
}

func DiscardSaved(deleter Service, saved []dto.MediaResponse) {
	if len(saved) == 0 {
		return
	}

	stored := make([]string, 0, len(saved))
	for _, s := range saved {
		stored = append(stored, s.MediaURL)
	}

	deleter.Delete(stored...)
}

func saveMediaFile(ctx context.Context, uploads Service, target MediaTarget, sortOrder int, f FileUpload) (*dto.MediaResponse, error) {
	width, height := ProbeMediaDimensions(f)

	r, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("open media: %w", err)
	}
	defer r.Close()

	saved, err := uploads.SaveAttachment(ctx, target.SubDir, f.Filename, f.Size, r, f.IsSpoiler,
		func(mediaURL, filename string) (int64, error) {
			return target.Record(MediaRecord{
				File:      f,
				MediaURL:  mediaURL,
				Filename:  filename,
				SortOrder: sortOrder,
				Width:     width,
				Height:    height,
			})
		},
	)
	if err != nil {
		return nil, err
	}

	saved.SortOrder = sortOrder
	saved.Width = width
	saved.Height = height
	saved.IsSpoiler = f.IsSpoiler

	return saved, nil
}
