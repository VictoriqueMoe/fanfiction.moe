package controllers

import (
	"context"
	"errors"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/universe"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	universeListDefaultLimit = 40
)

var (
	universeBadRequests = []error{
		universe.ErrEmptyName,
		universe.ErrNameTooLong,
		universe.ErrTaglineTooLong,
		universe.ErrOverviewTooLong,
		universe.ErrEmptyTitle,
		universe.ErrTitleTooLong,
		universe.ErrBodyTooLong,
		universe.ErrTooManyPages,
		universe.ErrOrderMismatch,
		universe.ErrDescriptionLong,
		universe.ErrBackstoryTooLong,
		universe.ErrTooManyLinks,
		universe.ErrBadRelationship,
	}

	universeCommentTargets = []struct {
		path string
		kind spec.CommentKind
	}{
		{path: "/universes/:id/comments", kind: spec.CommentKindUniverse},
		{path: "/lore/:id/comments", kind: spec.CommentKindLorePage},
		{path: "/characters/:id/comments", kind: spec.CommentKindCharacter},
	}
)

func (s *Service) getAllUniverseRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListUniverses,
		s.setupListUserUniverses,
		s.setupUpdateUniverse,
		s.setupListLore,
		s.setupCreateLore,
		s.setupReorderLore,
		s.setupGetLore,
		s.setupUpdateLore,
		s.setupDeleteLore,
		s.setupGetCharacterProfile,
		s.setupUpdateCharacterProfile,
		s.setupUploadCharacterImage,
		s.setupSetCharacterRelationships,
		s.setupUniverseComments,
	}
}

func (s *Service) setupListUniverses(r fiber.Router) {
	r.Get("/universes", s.optionalAuth(), s.listUniverses)
}

func (s *Service) setupListUserUniverses(r fiber.Router) {
	r.Get("/users/:username/universes", s.optionalAuth(), s.listUserUniverses)
}

func (s *Service) setupUpdateUniverse(r fiber.Router) {
	r.Put("/universes/:id", s.requireAuth(), s.updateUniverse)
}

func (s *Service) setupListLore(r fiber.Router) {
	r.Get("/universes/:id/lore", s.listLore)
}

func (s *Service) setupCreateLore(r fiber.Router) {
	r.Post("/universes/:id/lore", s.requireAuth(), s.createLore)
}

func (s *Service) setupReorderLore(r fiber.Router) {
	r.Put("/universes/:id/lore/order", s.requireAuth(), s.reorderLore)
}

func (s *Service) setupGetLore(r fiber.Router) {
	r.Get("/lore/:id", s.getLore)
}

func (s *Service) setupUpdateLore(r fiber.Router) {
	r.Put("/lore/:id", s.requireAuth(), s.updateLore)
}

func (s *Service) setupDeleteLore(r fiber.Router) {
	r.Delete("/lore/:id", s.requireAuth(), s.deleteLore)
}

func (s *Service) setupGetCharacterProfile(r fiber.Router) {
	r.Get("/characters/:id/profile", s.optionalAuth(), s.getCharacterProfile)
}

func (s *Service) setupUpdateCharacterProfile(r fiber.Router) {
	r.Put("/characters/:id/profile", s.requireAuth(), s.updateCharacterProfile)
}

func (s *Service) setupUploadCharacterImage(r fiber.Router) {
	r.Post("/characters/:id/image", s.requireAuth(), s.uploadCharacterImage)
}

func (s *Service) setupSetCharacterRelationships(r fiber.Router) {
	r.Put("/characters/:id/relationships", s.requireAuth(), s.setCharacterRelationships)
}

func (s *Service) setupUniverseComments(r fiber.Router) {
	for _, target := range universeCommentTargets {
		r.Get(target.path, s.optionalAuth(), s.listUniverseComments(target.kind))
		r.Post(target.path, s.requireAuth(), s.createUniverseComment(target.kind))
	}
}

func universeError(ctx fiber.Ctx, err error, failure string) error {
	if utils.MapFilterError(ctx, err) {
		return nil
	}

	for _, bad := range universeBadRequests {
		if errors.Is(err, bad) {
			return utils.BadRequest(ctx, err.Error())
		}
	}

	switch {
	case errors.Is(err, universe.ErrNotOwner), errors.Is(err, universe.ErrNotCharacterOwner):
		return utils.Forbidden(ctx, err.Error())
	case errors.Is(err, universe.ErrNotFound):
		return utils.NotFound(ctx, "universe not found")
	case errors.Is(err, universe.ErrLorePageNotFound):
		return utils.NotFound(ctx, "lore page not found")
	case errors.Is(err, universe.ErrCharacterNotFound):
		return utils.NotFound(ctx, "character not found")
	case utils.IsUploadRejection(err):
		return utils.UploadRejected(ctx, err)
	}

	return utils.InternalError(ctx, failure, err)
}

func (s *Service) listUniverses(ctx fiber.Ctx) error {
	_, signedIn := utils.OptionalUserID(ctx)

	result, err := s.UniverseService.List(ctx.Context(), nil, signedIn, utils.SearchTerm(ctx), utils.Page(ctx, universeListDefaultLimit))
	if err != nil {
		return universeError(ctx, err, "failed to list universes")
	}

	return ctx.JSON(result)
}

func (s *Service) listUserUniverses(ctx fiber.Ctx) error {
	ownerID, ok, err := s.memberID(ctx)
	if !ok {
		return err
	}
	_, signedIn := utils.OptionalUserID(ctx)

	result, err := s.UniverseService.List(ctx.Context(), &ownerID, signedIn, utils.SearchTerm(ctx), utils.Page(ctx, universeListDefaultLimit))
	if err != nil {
		return universeError(ctx, err, "failed to list universes")
	}

	return ctx.JSON(result)
}

func (s *Service) updateUniverse(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.UniverseUpdateRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.UniverseService.UpdateDetails(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return universeError(ctx, err, "failed to save the universe")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listLore(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.UniverseService.ListLore(ctx.Context(), id)
	if err != nil {
		return universeError(ctx, err, "failed to list lore")
	}

	return ctx.JSON(result)
}

func (s *Service) createLore(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.LorePageRequest](ctx)
	if !ok {
		return nil
	}

	pageID, err := s.UniverseService.CreateLorePage(ctx.Context(), id, utils.UserID(ctx), req)
	if err != nil {
		return universeError(ctx, err, "failed to add the lore page")
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"id": pageID})
}

func (s *Service) reorderLore(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.LoreOrderRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.UniverseService.ReorderLore(ctx.Context(), id, utils.UserID(ctx), req.PageIDs); err != nil {
		return universeError(ctx, err, "failed to reorder the lore")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) getLore(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.UniverseService.GetLorePage(ctx.Context(), id)
	if err != nil {
		return universeError(ctx, err, "failed to load the lore page")
	}

	return ctx.JSON(result)
}

func (s *Service) updateLore(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.LorePageRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.UniverseService.UpdateLorePage(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return universeError(ctx, err, "failed to save the lore page")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) deleteLore(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.UniverseService.DeleteLorePage(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return universeError(ctx, err, "failed to delete the lore page")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) getCharacterProfile(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.UniverseService.GetCharacterProfile(ctx.Context(), id, utils.UserID(ctx))
	if err != nil {
		return universeError(ctx, err, "failed to load the character")
	}

	if !result.IsOriginal {
		result.DetailsLoading = s.ListedService.FillCharacterDetails(ctx.Context(), id, utils.UserID(ctx))
	}

	return ctx.JSON(result)
}

func (s *Service) updateCharacterProfile(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.CharacterProfileRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.UniverseService.UpdateCharacterProfile(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return universeError(ctx, err, "failed to save the character")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) uploadCharacterImage(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	file, err := utils.ReceiveFile(ctx, s.UploadService, "image")
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer file.Close()

	url, err := s.UniverseService.UploadCharacterImage(ctx.Context(), id, utils.UserID(ctx), file.Size, file)
	if err != nil {
		return universeError(ctx, err, "failed to upload the picture")
	}

	return ctx.JSON(fiber.Map{"image_url": url})
}

func (s *Service) setCharacterRelationships(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.CharacterRelationshipsRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.UniverseService.SetRelationships(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return universeError(ctx, err, "failed to save the relationships")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listUniverseComments(kind spec.CommentKind) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		id, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		target := spec.CommentTarget{Kind: kind, ID: id}
		result, err := s.UniverseService.ListComments(ctx.Context(), target, utils.UserID(ctx), utils.Page(ctx, fanficListDefaultLimit))
		if err != nil {
			return universeError(ctx, err, "failed to list comments")
		}

		return ctx.JSON(result)
	}
}

func (s *Service) createUniverseComment(kind spec.CommentKind) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		id, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		userID := utils.UserID(ctx)
		target := spec.CommentTarget{Kind: kind, ID: id}

		return handleCreateComment(ctx, s.UploadService, func(c context.Context, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
			return s.UniverseService.CreateComment(c, target, userID, req, files)
		}, []errorResponse{
			{err: universe.ErrNotFound, respond: utils.NotFound, message: "universe not found"},
			{err: universe.ErrLorePageNotFound, respond: utils.NotFound, message: "lore page not found"},
			{err: universe.ErrCharacterNotFound, respond: utils.NotFound, message: "character not found"},
		})
	}
}
