package controllers

import (
	"errors"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/notification"

	"github.com/gofiber/fiber/v3"
)

const (
	notificationShowQuery  = "show"
	notificationShowUnread = "unread"
	notificationShowAll    = "all"
)

func (s *Service) getAllNotificationRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListNotificationsRoute,
		s.setupMarkNotificationReadRoute,
		s.setupMarkAllNotificationsReadRoute,
		s.setupUnreadCountRoute,
		s.setupGetNotificationRoute,
	}
}

func (s *Service) setupListNotificationsRoute(r fiber.Router) {
	r.Get("/notifications", s.requireAuth(), s.listNotifications)
}

func (s *Service) setupMarkNotificationReadRoute(r fiber.Router) {
	r.Post("/notifications/:id<int>/read", s.requireAuth(), s.markNotificationRead)
}

func (s *Service) setupMarkAllNotificationsReadRoute(r fiber.Router) {
	r.Post("/notifications/read", s.requireAuth(), s.markAllNotificationsRead)
}

func (s *Service) setupUnreadCountRoute(r fiber.Router) {
	r.Get("/notifications/unread-count", s.requireAuth(), s.unreadCount)
}

func (s *Service) setupGetNotificationRoute(r fiber.Router) {
	r.Get("/notifications/:id<int>", s.requireAuth(), s.getNotification)
}

func (s *Service) getNotification(ctx fiber.Ctx) error {
	result, err := s.NotificationService.Get(ctx.Context(), fiber.Params[int](ctx, "id"), utils.UserID(ctx))
	if errors.Is(err, notification.ErrNotFound) {
		return utils.NotFound(ctx, err.Error())
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to get notification", err)
	}

	return ctx.JSON(result)
}

func (s *Service) listNotifications(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)
	page := utils.Page(ctx, 20)

	show := ctx.Query(notificationShowQuery, notificationShowUnread)
	if show != notificationShowUnread && show != notificationShowAll {
		return utils.BadRequest(ctx, "show must be unread or all")
	}

	result, err := s.NotificationService.List(ctx.Context(), userID, show == notificationShowUnread, page)
	if err != nil {
		return utils.InternalError(ctx, "failed to list notifications", err)
	}

	return ctx.JSON(result)
}

func (s *Service) markNotificationRead(ctx fiber.Ctx) error {
	id := fiber.Params[int](ctx, "id")
	userID := utils.UserID(ctx)

	if err := s.NotificationService.MarkRead(ctx.Context(), id, userID); err != nil {
		return utils.InternalError(ctx, "failed to mark notification as read", err)
	}

	return utils.OK(ctx)
}

func (s *Service) markAllNotificationsRead(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)

	if err := s.NotificationService.MarkAllRead(ctx.Context(), userID); err != nil {
		return utils.InternalError(ctx, "failed to mark all notifications as read", err)
	}

	return utils.OK(ctx)
}

func (s *Service) unreadCount(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)

	count, err := s.NotificationService.UnreadCount(ctx.Context(), userID)
	if err != nil {
		return utils.InternalError(ctx, "failed to get unread count", err)
	}

	return ctx.JSON(dto.UnreadCountResponse{Count: count})
}
