package controllers

import (
	"encoding/json/v2"
	"errors"
	"os"
	"strings"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/importer"
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/model/spec"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	maxImportBytes = 100 << 20
)

func (s *Service) getAllImportRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupImport,
		s.setupPendingCharacters,
		s.setupDismissPendingCharacters,
	}
}

func (s *Service) setupImport(r fiber.Router) {
	r.Post("/imports", s.requireAuth(), s.importStories)
}

func (s *Service) setupPendingCharacters(r fiber.Router) {
	r.Get("/stories/:id/pending-characters", s.requireAuth(), s.pendingCharacters)
}

func (s *Service) setupDismissPendingCharacters(r fiber.Router) {
	r.Delete("/stories/:id/pending-characters", s.requireAuth(), s.dismissPendingCharacters)
}

func (s *Service) pendingCharacters(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	pending, err := s.ImportService.PendingCharacters(ctx.Context(), spec.PendingCharacterOwner{FanficID: id, OwnerID: utils.UserID(ctx)})
	if err != nil {
		return utils.InternalError(ctx, "failed to list the characters still to come", err)
	}

	return ctx.JSON(pending)
}

func (s *Service) dismissPendingCharacters(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.ImportService.DismissPendingCharacters(ctx.Context(), spec.PendingCharacterOwner{FanficID: id, OwnerID: utils.UserID(ctx)}); err != nil {
		return utils.InternalError(ctx, "failed to clear the characters still to come", err)
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func importCategoryIDs(raw string) ([]uuid.UUID, bool) {
	var ids []uuid.UUID
	for part := range strings.SplitSeq(raw, ",") {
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

func importNewUniverse(raw string) (*dto.CreateUniverseRequest, bool) {
	if strings.TrimSpace(raw) == "" {
		return nil, true
	}

	var universe dto.CreateUniverseRequest
	if err := json.Unmarshal([]byte(raw), &universe); err != nil {
		return nil, false
	}

	return &universe, true
}

func importNewFandoms(raw string) ([]dto.CreateCategoryRequest, bool) {
	if strings.TrimSpace(raw) == "" {
		return nil, true
	}

	var fandoms []dto.CreateCategoryRequest
	if err := json.Unmarshal([]byte(raw), &fandoms); err != nil {
		return nil, false
	}

	return fandoms, true
}

func (s *Service) importStories(ctx fiber.Ctx) error {
	form, err := utils.ReceiveUpload(ctx, s.UploadService, maxImportBytes)
	if errors.Is(err, utils.ErrUploadTooLarge) {
		return utils.BadRequest(ctx, "files can be at most 100 MB")
	}
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer form.Close()

	received, ok := form.File("file")
	if !ok {
		return utils.BadRequest(ctx, "choose a file to import")
	}

	categoryIDs, ok := importCategoryIDs(form.Value("category_ids"))
	if !ok {
		return utils.BadRequest(ctx, "invalid category_ids")
	}

	newFandoms, ok := importNewFandoms(form.Value("new_fandoms"))
	if !ok {
		return utils.BadRequest(ctx, "invalid new_fandoms")
	}

	newUniverse, ok := importNewUniverse(form.Value("new_universe"))
	if !ok {
		return utils.BadRequest(ctx, "invalid new_universe")
	}

	req := dto.ImportRequest{CategoryIDs: categoryIDs, NewFandoms: newFandoms, NewUniverse: newUniverse, NoFandom: form.Value("no_fandom") == "true"}

	file, err := os.Open(received.Path)
	if err != nil {
		return utils.InternalError(ctx, "failed to read the file", err)
	}
	defer file.Close()

	source := engine.Source{Filename: received.Filename, Content: file, Size: received.Size}
	result, err := s.ImportService.Import(ctx.Context(), utils.UserID(ctx), req, source)
	switch {
	case errors.Is(err, engine.ErrUnsupported):
		return utils.BadRequest(ctx, "this kind of file cannot be imported: use Word (.docx), OpenDocument (.odt), plain text, Markdown, an AO3 download (HTML or EPUB), any EPUB, or a backup from this site")
	case errors.Is(err, engine.ErrUnreadable), errors.Is(err, engine.ErrEmpty), errors.Is(err, importer.ErrTooManyStories):
		return utils.BadRequest(ctx, err.Error())
	case err != nil:
		return utils.InternalError(ctx, "the import failed", err)
	}

	return ctx.Status(fiber.StatusCreated).JSON(result)
}
