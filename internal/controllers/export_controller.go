package controllers

import (
	"bytes"
	"errors"
	"fmt"
	"mime"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/export"
	"fanfiction.moe/internal/export/engine"
	fanficsvc "fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

const (
	downloadLimit     = 60
	backupLimit       = 5
	formatQuery       = "format"
	attachmentType    = "attachment"
	filenameParameter = "filename"
)

var (
	errUnnamedDownload = errors.New("the download has no usable file name")
)

func (s *Service) getAllExportRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupDownloadStory,
		s.setupDownloadBackup,
	}
}

func (s *Service) setupDownloadStory(r fiber.Router) {
	r.Get("/fanfics/:id/download", s.optionalAuth(), s.RateLimiter.Limit(cache.RateLimitDownload, downloadLimit, middleware.ByClientIP), s.downloadStory)
}

func (s *Service) setupDownloadBackup(r fiber.Router) {
	r.Get("/me/backup", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitBackup, backupLimit, middleware.ByUser), s.downloadBackup)
}

func (s *Service) downloadStory(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	download, err := s.ExportService.Story(ctx.Context(), utils.UserID(ctx), id, engine.Format(ctx.Query(formatQuery, string(engine.FormatEPUB))))
	switch {
	case errors.Is(err, export.ErrUnknownFormat):
		return utils.BadRequest(ctx, err.Error())
	case errors.Is(err, fanficsvc.ErrNotFound):
		return utils.NotFound(ctx, "story not found")
	case err != nil:
		return utils.InternalError(ctx, "failed to prepare the download", err)
	}

	allowed, err := s.ReadBudget.Charge(ctx, download.Reads)
	if !allowed {
		return err
	}

	return sendDownload(ctx, download)
}

func (s *Service) downloadBackup(ctx fiber.Ctx) error {
	download, err := s.ExportService.Backup(ctx.Context(), utils.UserID(ctx))
	if err != nil {
		return utils.InternalError(ctx, "failed to prepare your backup", err)
	}

	return sendDownload(ctx, download)
}

func sendDownload(ctx fiber.Ctx, download *export.Download) error {
	disposition := mime.FormatMediaType(attachmentType, map[string]string{filenameParameter: download.FileName})
	if disposition == "" {
		return utils.InternalError(ctx, "failed to name the download", fmt.Errorf("%w: %q", errUnnamedDownload, download.FileName))
	}

	var body bytes.Buffer
	if err := download.Write(&body); err != nil {
		return utils.InternalError(ctx, "failed to write the download", err)
	}

	ctx.Set(fiber.HeaderContentType, download.ContentType)
	ctx.Set(fiber.HeaderContentDisposition, disposition)
	ctx.Set(fiber.HeaderCacheControl, "private, no-store")
	ctx.Set(middleware.RobotsHeader, "noindex, noai, noimageai")

	return ctx.Send(body.Bytes())
}
