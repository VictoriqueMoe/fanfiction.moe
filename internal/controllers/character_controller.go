package controllers

import (
	"context"
	"errors"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/character"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	maxQueriedCategory = 2
)

var (
	characterBadRequests = []error{
		character.ErrTooManyCategories,
		character.ErrDescriptionLong,
		character.ErrBackstoryTooLong,
		character.ErrTooManyLinks,
		character.ErrBadRelationship,
		character.ErrNotFandomOC,
		character.ErrDeletedUniverse,
	}
)

func (s *Service) getAllCharacterRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListCharacters,
		s.setupMyCharactersWithoutFandom,
		s.setupGetCharacter,
		s.setupUpdateCharacter,
		s.setupDeleteCharacter,
		s.setupUploadCharacterImage,
		s.setupSetCharacterRelationships,
		s.setupMakeCharacterCanon,
		s.setupCharacterPairings,
		s.setupCharacterComments,
	}
}

func (s *Service) setupListCharacters(r fiber.Router) {
	r.Get("/characters", s.listCharacters)
}

func (s *Service) setupMyCharactersWithoutFandom(r fiber.Router) {
	r.Get("/me/characters/without-fandom", s.requireAuth(), s.myCharactersWithoutFandom)
}

func (s *Service) setupGetCharacter(r fiber.Router) {
	r.Get("/characters/:id", s.optionalAuth(), s.getCharacter)
}

func (s *Service) setupUpdateCharacter(r fiber.Router) {
	r.Put("/characters/:id", s.requireAuth(), s.updateCharacter)
}

func (s *Service) setupDeleteCharacter(r fiber.Router) {
	r.Delete("/characters/:id", s.requireAuth(), s.deleteCharacter)
}

func (s *Service) setupUploadCharacterImage(r fiber.Router) {
	r.Post("/characters/:id/image", s.requireAuth(), s.limitUploads(), s.uploadCharacterImage)
}

func (s *Service) setupSetCharacterRelationships(r fiber.Router) {
	r.Put("/characters/:id/relationships", s.requireAuth(), s.setCharacterRelationships)
}

func (s *Service) setupMakeCharacterCanon(r fiber.Router) {
	r.Post("/characters/:id/canon", s.requireAuth(), s.makeCharacterCanon)
}

func (s *Service) setupCharacterPairings(r fiber.Router) {
	r.Get("/characters/:id/pairings", s.requireAuth(), s.characterPairings)
}

func (s *Service) setupCharacterComments(r fiber.Router) {
	r.Get("/characters/:id/comments", s.optionalAuth(), s.listCharacterComments)
	r.Get("/characters/:id/comments/:commentId/likes", s.optionalAuth(), s.commentLikers(s.CharacterService.ListCommentLikers, characterError))
	r.Post("/characters/:id/comments", s.requireAuth(), s.limitUploads(), s.createCharacterComment)
}

func characterError(ctx fiber.Ctx, err error, failure string) error {
	for _, bad := range characterBadRequests {
		if errors.Is(err, bad) {
			return utils.BadRequest(ctx, err.Error())
		}
	}

	switch {
	case errors.Is(err, character.ErrNotUniverseOwner), errors.Is(err, character.ErrNotOwner):
		return utils.Forbidden(ctx, err.Error())
	case errors.Is(err, character.ErrInStories):
		return utils.Conflict(ctx, err.Error())
	case errors.Is(err, character.ErrNotFound):
		return utils.NotFound(ctx, "character not found")
	case utils.IsUploadRejection(err):
		return utils.UploadRejected(ctx, err)
	}

	return categoryError(ctx, err, failure)
}

func (s *Service) listCharacters(ctx fiber.Ctx) error {
	categoryIDs, ok := utils.UUIDListQuery(ctx, "category_ids", maxQueriedCategory)
	if !ok {
		return nil
	}

	characters, err := s.CharacterService.List(ctx.Context(), categoryIDs)
	if err != nil {
		return characterError(ctx, err, "failed to list characters")
	}

	return ctx.JSON(fiber.Map{"characters": characters})
}

func (s *Service) myCharactersWithoutFandom(ctx fiber.Ctx) error {
	characters, err := s.CharacterService.ListWithoutCategory(ctx.Context(), utils.UserID(ctx))
	if err != nil {
		return characterError(ctx, err, "failed to list your characters")
	}

	return ctx.JSON(fiber.Map{"characters": characters})
}

func (s *Service) getCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.CharacterService.Get(ctx.Context(), id, utils.UserID(ctx))
	if err != nil {
		return characterError(ctx, err, "failed to load the character")
	}

	if !result.IsOriginal {
		result.DetailsLoading = s.ListedService.FillCharacterDetails(ctx.Context(), result.ID, utils.UserID(ctx))
	}

	return ctx.JSON(result)
}

func (s *Service) updateCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.CharacterProfileRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CharacterService.UpdateProfile(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return characterError(ctx, err, "failed to save the character")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) deleteCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.CharacterService.Delete(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return characterError(ctx, err, "failed to delete the character")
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

	url, err := s.CharacterService.UploadImage(ctx.Context(), id, utils.UserID(ctx), file.Size, file)
	if err != nil {
		return characterError(ctx, err, "failed to upload the picture")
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

	if err := s.CharacterService.SetRelationships(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return characterError(ctx, err, "failed to save the relationships")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) makeCharacterCanon(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	canonID, err := s.CharacterService.MakeCanon(ctx.Context(), id, utils.UserID(ctx))
	if err != nil {
		return characterError(ctx, err, "failed to add the character to the fandom's cast")
	}

	return ctx.JSON(fiber.Map{"id": canonID})
}

func (s *Service) characterPairings(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.CharacterService.Pairings(ctx.Context(), utils.Reader(ctx), id, utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return characterError(ctx, err, "failed to list the character's pairings")
	}

	return ctx.JSON(result)
}

func (s *Service) listCharacterComments(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.CharacterService.ListComments(ctx.Context(), id, utils.UserID(ctx), utils.Page(ctx, fanficListDefaultLimit))
	if err != nil {
		return characterError(ctx, err, "failed to list comments")
	}

	return ctx.JSON(result)
}

func (s *Service) createCharacterComment(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)

	return handleCreateComment(ctx, s.UploadService, func(c context.Context, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
		return s.CharacterService.CreateComment(c, id, userID, req, files)
	}, []errorResponse{
		{err: character.ErrNotFound, respond: utils.NotFound, message: "character not found"},
	})
}
