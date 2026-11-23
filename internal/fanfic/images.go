package fanfic

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
)

func (s *service) ownPicturesOnly(ctx context.Context, body string, pictures richtext.PictureSort, owners ...uuid.UUID) (string, richtext.PictureSort, error) {
	if len(pictures.Kept) == 0 {
		return body, pictures, nil
	}

	owned, err := s.fanficRepo.ListOwnedImages(ctx, spec.ImageOwnership{OwnerIDs: owners, URLs: pictures.Kept})
	if err != nil {
		return "", richtext.PictureSort{}, err
	}

	foreign := map[string]string{}
	for _, url := range pictures.Kept {
		if !slices.Contains(owned, url) {
			foreign[url] = ""
		}
	}
	if len(foreign) == 0 {
		return body, pictures, nil
	}

	body, pictures = richtext.SortPictures(richtext.RepointPictures(body, foreign), IsStoryImage)

	return body, pictures, nil
}

func IsStoryImage(src string) bool {
	name, ok := strings.CutPrefix(src, upload.URLForKey(storyImageSubDir+"/"))

	return ok && storyImageName.MatchString(name)
}

func (s *service) CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error) {
	if strings.HasPrefix(key, storyImageSubDir+"/") {
		return s.canSeeStoryImage(ctx, upload.URLForKey(key), viewerID)
	}

	if !strings.HasPrefix(key, coverSubDir+"/") {
		return true, nil
	}

	found, err := s.fanficRepo.GetUploadFanficID(ctx, upload.URLForKey(key))
	if errors.Is(err, daoerr.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return s.readable(ctx, found.AuthorID, found.Status, found.Visibility, viewerID)
}

func (s *service) canSeeStoryImage(ctx context.Context, url string, viewerID uuid.UUID) (bool, error) {
	uses, err := s.fanficRepo.ListImageUses(ctx, url)
	if err != nil {
		return false, err
	}

	for _, use := range uses {
		if use.Unused && use.AuthorID == viewerID {
			return true, nil
		}

		if use.Unused {
			continue
		}

		readable, err := s.readable(ctx, use.AuthorID, use.Status, use.Visibility, viewerID)
		if err != nil {
			return false, err
		}
		if readable {
			return true, nil
		}
	}

	return false, nil
}

func (s *service) UploadStoryImage(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, storyImageSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.fanficRepo.AddUnusedImage(ctx, spec.FanficImageUpload{URL: urlPath, UserID: userID}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	return urlPath, nil
}

func (s *service) KeptStoryImages(ctx context.Context, userID uuid.UUID, urls []string) ([]string, error) {
	if len(urls) == 0 {
		return []string{}, nil
	}

	kept, err := s.fanficRepo.ListOwnedImages(ctx, spec.ImageOwnership{OwnerIDs: []uuid.UUID{userID}, URLs: urls})
	if err != nil {
		return nil, err
	}

	if kept == nil {
		return []string{}, nil
	}

	return kept, nil
}

func (s *service) ExpireUnusedImages(ctx context.Context) (int, error) {
	expired, err := s.fanficRepo.ExpireUnusedImages(ctx, time.Now().Add(-unusedImageLifetime))
	if err != nil {
		return 0, err
	}

	s.uploadSvc.Delete(expired...)

	return len(expired), nil
}

func (s *service) UploadCoverImage(ctx context.Context, fanficID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	if _, err := s.authorise(ctx, fanficID, userID, authz.PermEditAnyFanfic); err != nil {
		return "", err
	}

	previous, err := s.fanficRepo.GetCoverImagePaths(ctx, fanficID)
	if err != nil {
		return "", err
	}

	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, coverSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.fanficRepo.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: fanficID, ImageURL: urlPath}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	s.uploadSvc.Delete(previous...)

	return urlPath, nil
}

func (s *service) RemoveCoverImage(ctx context.Context, fanficID, userID uuid.UUID) error {
	if _, err := s.authorise(ctx, fanficID, userID, authz.PermEditAnyFanfic); err != nil {
		return err
	}

	previous, err := s.fanficRepo.GetCoverImagePaths(ctx, fanficID)
	if err != nil {
		return err
	}

	if err := s.fanficRepo.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: fanficID}); err != nil {
		return err
	}

	s.uploadSvc.Delete(previous...)

	return nil
}
