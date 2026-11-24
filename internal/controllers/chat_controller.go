package controllers

import (
	"errors"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/chat"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	chatMessagesDefault = 50
)

func (s *Service) getAllChatRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupResolveDMRoute,
		s.setupSendFirstDMRoute,
		s.setupListRoomsRoute,
		s.setupGetRoomRoute,
		s.setupGetMessagesRoute,
		s.setupSendMessageRoute,
		s.setupDeleteChatRoute,
		s.setupChatUnreadCountRoute,
		s.setupMarkRoomReadRoute,
		s.setupDeleteMessageRoute,
		s.setupEditMessageRoute,
	}
}

func (s *Service) setupResolveDMRoute(r fiber.Router) {
	r.Get("/chat/dm/:userID/resolve", s.requireAuth(), s.resolveDM)
}

func (s *Service) setupSendFirstDMRoute(r fiber.Router) {
	r.Post("/chat/dm/:userID/messages", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitChatSend, config.SettingRateLimitLetters, middleware.ByUser), s.limitUploads(), s.sendFirstDM)
}

func (s *Service) setupListRoomsRoute(r fiber.Router) {
	r.Get("/chat/rooms", s.requireAuth(), s.listRooms)
}

func (s *Service) setupGetRoomRoute(r fiber.Router) {
	r.Get("/chat/rooms/:roomID", s.requireAuth(), s.getRoom)
}

func (s *Service) setupGetMessagesRoute(r fiber.Router) {
	r.Get("/chat/rooms/:roomID/messages", s.requireAuth(), s.getMessages)
}

func (s *Service) setupSendMessageRoute(r fiber.Router) {
	r.Post("/chat/rooms/:roomID/messages", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitChatSend, config.SettingRateLimitLetters, middleware.ByUser), s.limitUploads(), s.sendMessage)
}

func (s *Service) setupDeleteChatRoute(r fiber.Router) {
	r.Delete("/chat/rooms/:roomID", s.requireAuth(), s.leaveRoom)
}

func (s *Service) setupChatUnreadCountRoute(r fiber.Router) {
	r.Get("/chat/unread-count", s.requireAuth(), s.chatUnreadCount)
}

func (s *Service) setupMarkRoomReadRoute(r fiber.Router) {
	r.Post("/chat/rooms/:roomID/read", s.requireAuth(), s.markRoomRead)
}

func (s *Service) setupDeleteMessageRoute(r fiber.Router) {
	r.Delete("/chat/messages/:messageID", s.requireAuth(), s.deleteMessage)
}

func (s *Service) setupEditMessageRoute(r fiber.Router) {
	r.Patch("/chat/messages/:messageID", s.requireAuth(), s.editMessage)
}

func dmRouteError(ctx fiber.Ctx, err error) error {
	if errors.Is(err, chat.ErrUserBlocked) {
		return utils.Forbidden(ctx, "you cannot message this user")
	}
	if errors.Is(err, chat.ErrDmsDisabled) {
		return utils.Forbidden(ctx, err.Error())
	}
	if errors.Is(err, chat.ErrUserNotFound) {
		return utils.NotFound(ctx, "user not found")
	}
	if errors.Is(err, chat.ErrCannotDMSelf) {
		return utils.BadRequest(ctx, "you cannot message yourself")
	}

	return messageSendError(ctx, err)
}

func messageSendError(ctx fiber.Ctx, err error) error {
	if utils.MapFilterError(ctx, err) {
		return nil
	}
	if errors.Is(err, chat.ErrUserBlocked) {
		return utils.Forbidden(ctx, "you cannot message this user")
	}
	if errors.Is(err, chat.ErrMissingFields) {
		return utils.BadRequest(ctx, "message body is required")
	}
	if errors.Is(err, chat.ErrBodyTooLong) {
		return utils.BadRequest(ctx, err.Error())
	}
	if errors.Is(err, chat.ErrInvalidClientNonce) {
		return utils.BadRequest(ctx, "invalid client_nonce")
	}
	if errors.Is(err, chat.ErrClientNonceReused) {
		return utils.Conflict(ctx, err.Error())
	}
	if errors.Is(err, chat.ErrNotMember) {
		return utils.Forbidden(ctx, "you are not part of this conversation")
	}
	if errors.Is(err, chat.ErrLockedNonStaffDM) {
		return utils.Forbidden(ctx, "your account is locked and can only message site staff")
	}
	if utils.IsUploadRejection(err) {
		return utils.BadRequest(ctx, err.Error())
	}

	return utils.InternalError(ctx, "failed to send message", err)
}

func parseReplyToID(raw string) (*uuid.UUID, bool) {
	if raw == "" {
		return nil, true
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, false
	}

	return &id, true
}

func (s *Service) resolveDM(ctx fiber.Ctx) error {
	recipientID, ok := utils.ParseIDParam(ctx, "userID")
	if !ok {
		return nil
	}

	resp, err := s.ChatService.ResolveDMRoom(ctx.Context(), utils.UserID(ctx), recipientID)
	if err != nil {
		return dmRouteError(ctx, err)
	}

	return ctx.JSON(resp)
}

func (s *Service) sendFirstDM(ctx fiber.Ctx) error {
	recipientID, ok := utils.ParseIDParam(ctx, "userID")
	if !ok {
		return nil
	}

	form, err := utils.ReceiveUpload(ctx, s.UploadService, int64(ctx.App().Server().MaxRequestBodySize))
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer form.Close()

	spoilers, ok := utils.SpoilerIndexes(form.Value(utils.SpoilerIndexesField))
	if !ok {
		return utils.BadRequest(ctx, "invalid spoiler_indexes")
	}

	req := dto.SendDMRequest{
		Body:        form.Value("body"),
		ClientNonce: form.Value("client_nonce"),
	}
	files := form.FileUploads(utils.MediaField, spoilers)

	resp, err := s.ChatService.SendDMMessage(ctx.Context(), utils.UserID(ctx), recipientID, req, files)
	if err != nil {
		return dmRouteError(ctx, err)
	}

	return ctx.Status(fiber.StatusCreated).JSON(resp)
}

func (s *Service) listRooms(ctx fiber.Ctx) error {
	resp, err := s.ChatService.ListRooms(ctx.Context(), utils.UserID(ctx))
	if err != nil {
		return utils.InternalError(ctx, "failed to list conversations", err)
	}

	return ctx.JSON(resp)
}

func (s *Service) getRoom(ctx fiber.Ctx) error {
	roomID, ok := utils.ParseIDParam(ctx, "roomID")
	if !ok {
		return nil
	}

	resp, err := s.ChatService.GetRoom(ctx.Context(), roomID, utils.UserID(ctx))
	if errors.Is(err, chat.ErrNotMember) {
		return utils.NotFound(ctx, "conversation not found")
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to load conversation", err)
	}

	return ctx.JSON(resp)
}

func (s *Service) getMessages(ctx fiber.Ctx) error {
	roomID, ok := utils.ParseIDParam(ctx, "roomID")
	if !ok {
		return nil
	}

	limit := fiber.Query[int](ctx, "limit", chatMessagesDefault)

	resp, err := s.ChatService.GetMessagesBefore(ctx.Context(), utils.UserID(ctx), roomID, ctx.Query("before"), limit)
	if errors.Is(err, chat.ErrNotMember) {
		return utils.Forbidden(ctx, "you are not part of this conversation")
	}
	if errors.Is(err, chat.ErrInvalidCursor) {
		return utils.BadRequest(ctx, err.Error())
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to get messages", err)
	}

	return ctx.JSON(resp)
}

func (s *Service) sendMessage(ctx fiber.Ctx) error {
	roomID, ok := utils.ParseIDParam(ctx, "roomID")
	if !ok {
		return nil
	}

	form, err := utils.ReceiveUpload(ctx, s.UploadService, int64(ctx.App().Server().MaxRequestBodySize))
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer form.Close()

	replyToID, ok := parseReplyToID(form.Value("reply_to_id"))
	if !ok {
		return utils.BadRequest(ctx, "invalid reply_to_id")
	}

	spoilers, ok := utils.SpoilerIndexes(form.Value(utils.SpoilerIndexesField))
	if !ok {
		return utils.BadRequest(ctx, "invalid spoiler_indexes")
	}

	req := dto.SendMessageRequest{
		Body:        form.Value("body"),
		ReplyToID:   replyToID,
		ClientNonce: form.Value("client_nonce"),
	}
	files := form.FileUploads(utils.MediaField, spoilers)

	resp, err := s.ChatService.SendMessage(ctx.Context(), utils.UserID(ctx), roomID, req, files)
	if err != nil {
		return messageSendError(ctx, err)
	}

	return ctx.Status(fiber.StatusCreated).JSON(resp)
}

func (s *Service) leaveRoom(ctx fiber.Ctx) error {
	roomID, ok := utils.ParseIDParam(ctx, "roomID")
	if !ok {
		return nil
	}

	err := s.ChatService.LeaveRoom(ctx.Context(), roomID, utils.UserID(ctx))
	if errors.Is(err, chat.ErrNotMember) {
		return utils.Forbidden(ctx, "you are not part of this conversation")
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to delete conversation", err)
	}

	return utils.OK(ctx)
}

func (s *Service) chatUnreadCount(ctx fiber.Ctx) error {
	count, err := s.ChatService.GetUnreadCount(ctx.Context(), utils.UserID(ctx))
	if err != nil {
		return utils.InternalError(ctx, "failed to get unread count", err)
	}

	return ctx.JSON(dto.ChatUnreadResponse{Count: count})
}

func (s *Service) markRoomRead(ctx fiber.Ctx) error {
	roomID, ok := utils.ParseIDParam(ctx, "roomID")
	if !ok {
		return nil
	}

	err := s.ChatService.MarkRead(ctx.Context(), roomID, utils.UserID(ctx))
	if errors.Is(err, chat.ErrNotMember) {
		return utils.Forbidden(ctx, "you are not part of this conversation")
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to mark conversation read", err)
	}

	return utils.OK(ctx)
}

func (s *Service) deleteMessage(ctx fiber.Ctx) error {
	messageID, ok := utils.ParseIDParam(ctx, "messageID")
	if !ok {
		return nil
	}

	err := s.ChatService.DeleteMessage(ctx.Context(), messageID, utils.UserID(ctx))
	if errors.Is(err, chat.ErrMessageNotFound) {
		return utils.NotFound(ctx, "message not found")
	}
	if errors.Is(err, chat.ErrMessageDeletePermission) {
		return utils.Forbidden(ctx, err.Error())
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to delete message", err)
	}

	return utils.OK(ctx)
}

func (s *Service) editMessage(ctx fiber.Ctx) error {
	messageID, ok := utils.ParseIDParam(ctx, "messageID")
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.EditMessageRequest](ctx)
	if !ok {
		return nil
	}

	resp, err := s.ChatService.EditMessage(ctx.Context(), messageID, utils.UserID(ctx), req.Body)
	if utils.MapFilterError(ctx, err) {
		return nil
	}
	if errors.Is(err, chat.ErrMissingFields) {
		return utils.BadRequest(ctx, "message body is required")
	}
	if errors.Is(err, chat.ErrBodyTooLong) {
		return utils.BadRequest(ctx, err.Error())
	}
	if errors.Is(err, chat.ErrMessageNotFound) {
		return utils.NotFound(ctx, "message not found")
	}
	if errors.Is(err, chat.ErrMessageEditPermission) || errors.Is(err, chat.ErrNotMember) {
		return utils.Forbidden(ctx, err.Error())
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to edit message", err)
	}

	return ctx.JSON(resp)
}
