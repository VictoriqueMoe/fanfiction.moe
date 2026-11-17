package controllers

import (
	"context"
	"errors"

	"fanfiction.moe/internal/announcement"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	announcementListDefaultLimit = 20
)

var (
	announcementBadRequests = []error{
		announcement.ErrEmptyTitle,
		announcement.ErrTitleTooLong,
		announcement.ErrEmptyBody,
		announcement.ErrBodyTooLong,
	}
)

func (s *Service) getAllAnnouncementRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListAnnouncements,
		s.setupLatestAnnouncement,
		s.setupGetAnnouncement,
		s.setupCreateAnnouncement,
		s.setupUpdateAnnouncement,
		s.setupPinAnnouncement,
		s.setupDeleteAnnouncement,
		s.setupAnnouncementComments,
	}
}

func (s *Service) setupListAnnouncements(r fiber.Router) {
	r.Get("/announcements", s.listAnnouncements)
}

func (s *Service) setupLatestAnnouncement(r fiber.Router) {
	r.Get("/announcements/latest", s.latestAnnouncement)
}

func (s *Service) setupGetAnnouncement(r fiber.Router) {
	r.Get("/announcements/:id", s.getAnnouncement)
}

func (s *Service) setupCreateAnnouncement(r fiber.Router) {
	r.Post("/admin/announcements", s.requirePerm(authz.PermManageSettings), s.createAnnouncement)
}

func (s *Service) setupUpdateAnnouncement(r fiber.Router) {
	r.Put("/admin/announcements/:id", s.requirePerm(authz.PermManageSettings), s.updateAnnouncement)
}

func (s *Service) setupPinAnnouncement(r fiber.Router) {
	r.Put("/admin/announcements/:id/pin", s.requirePerm(authz.PermManageSettings), s.pinAnnouncement)
}

func (s *Service) setupDeleteAnnouncement(r fiber.Router) {
	r.Delete("/admin/announcements/:id", s.requirePerm(authz.PermManageSettings), s.deleteAnnouncement)
}

func (s *Service) setupAnnouncementComments(r fiber.Router) {
	r.Get("/announcements/:id/comments", s.optionalAuth(), s.listAnnouncementComments)
	r.Get("/announcements/:id/comments/:commentId/likes", s.optionalAuth(), s.commentLikers(s.AnnouncementService.ListCommentLikers, announcementError))
	r.Post("/announcements/:id/comments", s.requireAuth(), s.limitUploads(), s.createAnnouncementComment)
}

func announcementError(ctx fiber.Ctx, err error, failure string) error {
	for _, bad := range announcementBadRequests {
		if errors.Is(err, bad) {
			return utils.BadRequest(ctx, err.Error())
		}
	}

	if errors.Is(err, announcement.ErrNotFound) {
		return utils.NotFound(ctx, "announcement not found")
	}

	return utils.InternalError(ctx, failure, err)
}

func (s *Service) listAnnouncements(ctx fiber.Ctx) error {
	result, err := s.AnnouncementService.List(ctx.Context(), utils.Page(ctx, announcementListDefaultLimit))
	if err != nil {
		return announcementError(ctx, err, "failed to list announcements")
	}

	return ctx.JSON(result)
}

func (s *Service) latestAnnouncement(ctx fiber.Ctx) error {
	result, err := s.AnnouncementService.Latest(ctx.Context())
	if err != nil {
		return announcementError(ctx, err, "failed to load the latest announcement")
	}

	return ctx.JSON(result)
}

func (s *Service) getAnnouncement(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.AnnouncementService.Get(ctx.Context(), id)
	if err != nil {
		return announcementError(ctx, err, "failed to load the announcement")
	}

	return ctx.JSON(result)
}

func (s *Service) createAnnouncement(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.AnnouncementRequest](ctx)
	if !ok {
		return nil
	}

	id, err := s.AnnouncementService.Create(ctx.Context(), utils.UserID(ctx), req)
	if err != nil {
		return announcementError(ctx, err, "failed to publish the announcement")
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (s *Service) updateAnnouncement(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.AnnouncementRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AnnouncementService.Update(ctx.Context(), utils.UserID(ctx), id, req); err != nil {
		return announcementError(ctx, err, "failed to save the announcement")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) pinAnnouncement(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.AnnouncementPinRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AnnouncementService.SetPinned(ctx.Context(), utils.UserID(ctx), id, req.Pinned); err != nil {
		return announcementError(ctx, err, "failed to pin the announcement")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) deleteAnnouncement(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.AnnouncementService.Delete(ctx.Context(), utils.UserID(ctx), id); err != nil {
		return announcementError(ctx, err, "failed to delete the announcement")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listAnnouncementComments(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.AnnouncementService.ListComments(ctx.Context(), id, utils.UserID(ctx), utils.Page(ctx, fanficListDefaultLimit))
	if err != nil {
		return announcementError(ctx, err, "failed to list comments")
	}

	return ctx.JSON(result)
}

func (s *Service) createAnnouncementComment(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)

	return handleCreateComment(ctx, s.UploadService, func(c context.Context, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
		return s.AnnouncementService.CreateComment(c, id, userID, req, files)
	}, []errorResponse{
		{err: announcement.ErrNotFound, respond: utils.NotFound, message: "announcement not found"},
	})
}
