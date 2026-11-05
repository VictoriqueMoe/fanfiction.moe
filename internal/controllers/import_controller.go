package controllers

import (
	"errors"
	"io"
	"strings"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/importer"
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	importLimit    = 30
	maxImportBytes = 32 << 20
)

func (s *Service) getAllImportRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupImport,
	}
}

func (s *Service) setupImport(r fiber.Router) {
	r.Post("/imports", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitImport, importLimit, middleware.ByUser), s.importStories)
}

func importCategoryIDs(raw string) ([]uuid.UUID, bool) {
	var ids []uuid.UUID
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		id, err := uuid.Parse(part)
		if err != nil {
			return nil, false
		}
		ids = append(ids, id)
	}

	return ids, true
}

func (s *Service) importStories(ctx fiber.Ctx) error {
	file, err := ctx.FormFile("file")
	if err != nil {
		return utils.BadRequest(ctx, "choose a file to import")
	}
	if file.Size > maxImportBytes {
		return utils.BadRequest(ctx, "files can be at most 32 MB")
	}

	categoryIDs, ok := importCategoryIDs(ctx.FormValue("category_ids"))
	if !ok {
		return utils.BadRequest(ctx, "invalid category_ids")
	}

	reader, err := file.Open()
	if err != nil {
		return utils.InternalError(ctx, "failed to read the file", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(io.LimitReader(reader, maxImportBytes+1))
	if err != nil {
		return utils.InternalError(ctx, "failed to read the file", err)
	}

	result, err := s.ImportService.Import(ctx.Context(), utils.UserID(ctx), dto.ImportRequest{CategoryIDs: categoryIDs}, engine.Source{Filename: file.Filename, Data: data})
	switch {
	case errors.Is(err, engine.ErrUnsupported):
		return utils.BadRequest(ctx, "this kind of file cannot be imported: use Word (.docx), OpenDocument (.odt), plain text, Markdown, an AO3 download (HTML or EPUB), any EPUB, or a backup from this site")
	case errors.Is(err, engine.ErrTooLarge), errors.Is(err, engine.ErrUnreadable), errors.Is(err, engine.ErrEmpty), errors.Is(err, importer.ErrTooManyStories):
		return utils.BadRequest(ctx, err.Error())
	case err != nil:
		return utils.InternalError(ctx, "the import failed", err)
	}

	return ctx.Status(fiber.StatusCreated).JSON(result)
}
