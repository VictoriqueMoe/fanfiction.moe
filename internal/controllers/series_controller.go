package controllers

import (
	"errors"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/series"

	"github.com/gofiber/fiber/v3"
)

var (
	seriesBadRequests = []error{
		series.ErrEmptyTitle,
		series.ErrTitleTooLong,
		series.ErrSummaryTooLong,
		series.ErrSeriesFull,
		series.ErrOrderMismatch,
		series.ErrAnonymousStory,
	}
)

func (s *Service) getAllSeriesRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupCreateSeries,
		s.setupGetSeries,
		s.setupUpdateSeries,
		s.setupDeleteSeries,
		s.setupListUserSeries,
		s.setupAddSeriesStory,
		s.setupRemoveSeriesStory,
		s.setupReorderSeries,
		s.setupUploadSeriesCover,
		s.setupDeleteSeriesCover,
	}
}

func (s *Service) setupUploadSeriesCover(r fiber.Router) {
	r.Post("/series/:id/cover", s.requireAuth(), s.limitUploads(), s.uploadSeriesCover)
}

func (s *Service) setupDeleteSeriesCover(r fiber.Router) {
	r.Delete("/series/:id/cover", s.requireAuth(), s.deleteSeriesCover)
}

func (s *Service) setupCreateSeries(r fiber.Router) {
	r.Post("/series", s.requireAuth(), s.createSeries)
}

func (s *Service) setupGetSeries(r fiber.Router) {
	r.Get("/series/:id", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.getSeries)
}

func (s *Service) setupUpdateSeries(r fiber.Router) {
	r.Put("/series/:id", s.requireAuth(), s.updateSeries)
}

func (s *Service) setupDeleteSeries(r fiber.Router) {
	r.Delete("/series/:id", s.requireAuth(), s.deleteSeries)
}

func (s *Service) setupListUserSeries(r fiber.Router) {
	r.Get("/users/:username/series", s.optionalAuth(), s.listUserSeries)
}

func (s *Service) setupAddSeriesStory(r fiber.Router) {
	r.Post("/series/:id/stories", s.requireAuth(), s.addSeriesStory)
}

func (s *Service) setupRemoveSeriesStory(r fiber.Router) {
	r.Delete("/series/:id/stories/:fanficId", s.requireAuth(), s.removeSeriesStory)
}

func (s *Service) setupReorderSeries(r fiber.Router) {
	r.Put("/series/:id/order", s.requireAuth(), s.reorderSeries)
}

func seriesError(ctx fiber.Ctx, err error, failure string) error {
	for _, bad := range seriesBadRequests {
		if errors.Is(err, bad) {
			return utils.BadRequest(ctx, err.Error())
		}
	}

	switch {
	case errors.Is(err, series.ErrNotOwner), errors.Is(err, series.ErrNotStoryAuthor):
		return utils.Forbidden(ctx, err.Error())
	case errors.Is(err, series.ErrNotFound):
		return utils.NotFound(ctx, "series not found")
	case errors.Is(err, series.ErrStoryMissing):
		return utils.NotFound(ctx, "story not found")
	case utils.IsUploadRejection(err):
		return utils.UploadRejected(ctx, err)
	}

	return utils.InternalError(ctx, failure, err)
}

func (s *Service) uploadSeriesCover(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	file, err := utils.ReceiveFile(ctx, s.UploadService, "image")
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer file.Close()

	url, err := s.SeriesService.UploadCover(ctx.Context(), id, utils.UserID(ctx), file.Size, file)
	if err != nil {
		return seriesError(ctx, err, "failed to upload the cover")
	}

	return ctx.JSON(fiber.Map{"image_url": url})
}

func (s *Service) deleteSeriesCover(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.SeriesService.RemoveCover(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return seriesError(ctx, err, "failed to remove the cover")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) createSeries(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.SeriesRequest](ctx)
	if !ok {
		return nil
	}

	id, err := s.SeriesService.Create(ctx.Context(), utils.UserID(ctx), req)
	if err != nil {
		return seriesError(ctx, err, "failed to create the series")
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (s *Service) getSeries(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.SeriesService.Get(ctx.Context(), id, utils.Reader(ctx))
	if err != nil {
		return seriesError(ctx, err, "failed to load the series")
	}

	return ctx.JSON(result)
}

func (s *Service) updateSeries(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.SeriesRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.SeriesService.Update(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return seriesError(ctx, err, "failed to update the series")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) deleteSeries(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.SeriesService.Delete(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return seriesError(ctx, err, "failed to delete the series")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listUserSeries(ctx fiber.Ctx) error {
	id, ok, err := s.memberID(ctx)
	if !ok {
		return err
	}

	result, err := s.SeriesService.ListByUser(ctx.Context(), id, utils.Reader(ctx), utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return seriesError(ctx, err, "failed to list series")
	}

	return ctx.JSON(result)
}

func (s *Service) addSeriesStory(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.SeriesStoryRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.SeriesService.AddStory(ctx.Context(), id, utils.UserID(ctx), req.FanficID); err != nil {
		return seriesError(ctx, err, "failed to add the story to the series")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) removeSeriesStory(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	fanficID, ok := utils.ParseIDParam(ctx, "fanficId")
	if !ok {
		return nil
	}

	if err := s.SeriesService.RemoveStory(ctx.Context(), id, utils.UserID(ctx), fanficID); err != nil {
		return seriesError(ctx, err, "failed to remove the story from the series")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) reorderSeries(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.SeriesOrderRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.SeriesService.Reorder(ctx.Context(), id, utils.UserID(ctx), req.FanficIDs); err != nil {
		return seriesError(ctx, err, "failed to reorder the series")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}
