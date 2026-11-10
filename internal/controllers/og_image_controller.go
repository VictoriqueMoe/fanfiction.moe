package controllers

import (
	"errors"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/og"

	"github.com/gofiber/fiber/v3"
)

const (
	jpegContentType = "image/jpeg"
)

func (s *Service) getAllOGImageRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupStoryCard,
		s.setupCharacterPicture,
	}
}

func (s *Service) setupStoryCard(r fiber.Router) {
	r.Get(og.StoryCardPath+":id.jpg", s.storyCard)
}

func (s *Service) setupCharacterPicture(r fiber.Router) {
	r.Get(og.CharacterPath+":id.jpg", s.characterPicture)
}

func (s *Service) characterPicture(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	data, err := s.OGImageService.CharacterPicture(ctx.Context(), id)
	switch {
	case errors.Is(err, og.ErrNotFound):
		return utils.NotFound(ctx, "character picture not found")
	case err != nil:
		return utils.InternalError(ctx, "failed to prepare the character picture", err)
	}

	ctx.Set(fiber.HeaderContentType, jpegContentType)

	return ctx.Send(data)
}

func (s *Service) storyCard(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	data, err := s.OGImageService.StoryCard(ctx.Context(), id)
	switch {
	case errors.Is(err, og.ErrNotFound):
		return utils.NotFound(ctx, "story card not found")
	case err != nil:
		return utils.InternalError(ctx, "failed to draw the story card", err)
	}

	ctx.Set(fiber.HeaderContentType, jpegContentType)

	return ctx.Send(data)
}
