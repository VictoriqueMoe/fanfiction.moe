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
		s.setupSeriesCover,
		s.setupUniverseCover,
	}
}

func (s *Service) setupStoryCard(r fiber.Router) {
	r.Get(og.StoryCardPath+":id.jpg", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.storyCard)
}

func (s *Service) setupCharacterPicture(r fiber.Router) {
	r.Get(og.CharacterPath+":id.jpg", s.characterPicture)
}

func (s *Service) setupSeriesCover(r fiber.Router) {
	r.Get(og.SeriesCoverPath+":id.jpg", s.seriesCover)
}

func (s *Service) setupUniverseCover(r fiber.Router) {
	r.Get(og.UniverseCoverPath+":id.jpg", s.universeCover)
}

func sendOGImage(ctx fiber.Ctx, data []byte, err error, missing, failure string) error {
	switch {
	case errors.Is(err, og.ErrNotFound):
		return utils.NotFound(ctx, missing)
	case err != nil:
		return utils.InternalError(ctx, failure, err)
	}

	ctx.Set(fiber.HeaderContentType, jpegContentType)

	return ctx.Send(data)
}

func (s *Service) characterPicture(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	data, err := s.OGImageService.CharacterPicture(ctx.Context(), id)

	return sendOGImage(ctx, data, err, "character picture not found", "failed to prepare the character picture")
}

func (s *Service) seriesCover(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	data, err := s.OGImageService.SeriesCover(ctx.Context(), id)

	return sendOGImage(ctx, data, err, "series cover not found", "failed to prepare the series cover")
}

func (s *Service) universeCover(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	data, err := s.OGImageService.UniverseCover(ctx.Context(), id)

	return sendOGImage(ctx, data, err, "universe cover not found", "failed to prepare the universe cover")
}

func (s *Service) storyCard(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	data, err := s.OGImageService.StoryCard(ctx.Context(), id)

	return sendOGImage(ctx, data, err, "story card not found", "failed to draw the story card")
}
