package controllers

import (
	"errors"

	"fanfiction.moe/internal/bookmark"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"

	"github.com/gofiber/fiber/v3"
)

func (s *Service) getAllBookmarkRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupSaveBookmark,
		s.setupRemoveBookmark,
		s.setupListBookmarks,
	}
}

func (s *Service) setupSaveBookmark(r fiber.Router) {
	r.Put("/fanfics/:id/bookmark", s.requireAuth(), s.saveBookmark)
}

func (s *Service) setupRemoveBookmark(r fiber.Router) {
	r.Delete("/fanfics/:id/bookmark", s.requireAuth(), s.removeBookmark)
}

func (s *Service) setupListBookmarks(r fiber.Router) {
	r.Get("/users/:username/bookmarks", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.listBookmarks)
}

func bookmarkError(ctx fiber.Ctx, err error, failure string) error {
	switch {
	case errors.Is(err, bookmark.ErrNotesTooLong):
		return utils.BadRequest(ctx, err.Error())
	case errors.Is(err, bookmark.ErrStoryMissing):
		return utils.NotFound(ctx, "story not found")
	case errors.Is(err, bookmark.ErrNotFound):
		return utils.NotFound(ctx, "bookmark not found")
	}

	return fanficError(ctx, err, failure)
}

func (s *Service) saveBookmark(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.BookmarkRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.BookmarkService.Save(ctx.Context(), utils.UserID(ctx), id, req); err != nil {
		return bookmarkError(ctx, err, "failed to save the bookmark")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) removeBookmark(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.BookmarkService.Remove(ctx.Context(), utils.UserID(ctx), id); err != nil {
		return bookmarkError(ctx, err, "failed to remove the bookmark")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listBookmarks(ctx fiber.Ctx) error {
	ownerID, ok, err := s.memberID(ctx)
	if !ok {
		return err
	}

	result, err := s.BookmarkService.List(ctx.Context(), ownerID, utils.Reader(ctx), utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return bookmarkError(ctx, err, "failed to list bookmarks")
	}

	return ctx.JSON(result)
}
