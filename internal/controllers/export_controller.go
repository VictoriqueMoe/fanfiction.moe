package controllers

import (
	"bufio"
	"errors"
	"fmt"
	"mime"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/export"
	"fanfiction.moe/internal/export/engine"
	fanficsvc "fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

const (
	formatQuery       = "format"
	attachmentType    = "attachment"
	filenameParameter = "filename"
)

func (s *Service) getAllExportRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupDownloadStory,
		s.setupDownloadBackup,
	}
}

func (s *Service) setupDownloadStory(r fiber.Router) {
	r.Get(
		"/fanfics/:id/download",
		s.optionalAuth(),
		s.RateLimiter.LimitReads(s.CrawlerChecker),
		s.downloadStory,
	)
}

func (s *Service) setupDownloadBackup(r fiber.Router) {
	r.Get("/me/backup", s.requireAuth(), s.downloadBackup)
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

	ctx.Set(fiber.HeaderContentType, download.ContentType)
	ctx.Set(fiber.HeaderContentDisposition, disposition)
	ctx.Set(fiber.HeaderCacheControl, "private, no-store")
	ctx.Set(middleware.RobotsHeader, "noindex, noai, noimageai")

	requestCtx := ctx.Context()

	return ctx.SendStreamWriter(func(w *bufio.Writer) {
		if err := download.Write(w); err != nil {
			logger.Ctx(requestCtx).Warn().Err(err).Str("file", download.FileName).Msg("download stopped part way")

			return
		}

		if err := w.Flush(); err != nil {
			logger.Ctx(requestCtx).Warn().Err(err).Str("file", download.FileName).Msg("download could not be finished")
		}
	})
}
