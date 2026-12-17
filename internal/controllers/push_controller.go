package controllers

import (
	"errors"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification/push"

	"github.com/gofiber/fiber/v3"
)

func (s *Service) getAllPushRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupRegisterPhoneRoute,
	}
}

func (s *Service) setupRegisterPhoneRoute(r fiber.Router) {
	r.Post("/push/device", s.requireAuth(), s.registerPhone)
}

func (s *Service) registerPhone(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.PushInstallationRequest](ctx)
	if !ok {
		return nil
	}

	credential, err := s.AuthService.Credential(ctx)
	if err != nil {
		return utils.InternalError(ctx, "failed to register the phone", err)
	}

	err = s.PushService.Register(ctx.Context(), spec.NewPushInstallation{ID: req.InstallationID, SessionToken: credential.Token})
	if errors.Is(err, push.ErrInvalidInstallation) {
		return utils.BadRequest(ctx, err.Error())
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to register the phone", err)
	}

	return utils.OK(ctx)
}
