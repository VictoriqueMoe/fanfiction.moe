package controllers

import (
	"errors"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/subscription"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func (s *Service) getAllSubscriptionRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupSubscribe,
		s.setupUnsubscribe,
		s.setupSubscriptionState,
		s.setupListSubscriptions,
		s.setupFollowPairing,
	}
}

func (s *Service) setupSubscribe(r fiber.Router) {
	r.Put("/subscriptions/:kind/:id", s.requireAuth(), s.subscribe)
}

func (s *Service) setupUnsubscribe(r fiber.Router) {
	r.Delete("/subscriptions/:kind/:id", s.requireAuth(), s.unsubscribe)
}

func (s *Service) setupSubscriptionState(r fiber.Router) {
	r.Get("/subscriptions/:kind/:id", s.requireAuth(), s.subscriptionState)
}

func (s *Service) setupListSubscriptions(r fiber.Router) {
	r.Get("/subscriptions", s.requireAuth(), s.listSubscriptions)
}

func (s *Service) setupFollowPairing(r fiber.Router) {
	r.Put("/pairings/:first/:second/subscription", s.requireAuth(), s.followPairing)
}

func subscriptionError(ctx fiber.Ctx, err error, failure string) error {
	switch {
	case errors.Is(err, subscription.ErrUnknownKind),
		errors.Is(err, subscription.ErrCannotFollowSelf),
		errors.Is(err, subscription.ErrPairingOfOne),
		errors.Is(err, subscription.ErrUnknownPairingKind):
		return utils.BadRequest(ctx, err.Error())
	case errors.Is(err, block.ErrUserBlocked):
		return utils.Forbidden(ctx, "user is blocked")
	case errors.Is(err, subscription.ErrNotFound):
		return utils.NotFound(ctx, "nothing to subscribe to")
	}

	return utils.InternalError(ctx, failure, err)
}

func subscriptionTarget(ctx fiber.Ctx) (spec.SubscriptionTarget, bool) {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return spec.SubscriptionTarget{}, false
	}

	return spec.SubscriptionTarget{TargetKind: spec.SubscriptionKind(ctx.Params("kind")), TargetID: id}, true
}

func (s *Service) subscribe(ctx fiber.Ctx) error {
	target, ok := subscriptionTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.SubscriptionService.Subscribe(ctx.Context(), utils.UserID(ctx), target); err != nil {
		return subscriptionError(ctx, err, "failed to subscribe")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) unsubscribe(ctx fiber.Ctx) error {
	target, ok := subscriptionTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.SubscriptionService.Unsubscribe(ctx.Context(), utils.UserID(ctx), target); err != nil {
		return subscriptionError(ctx, err, "failed to unsubscribe")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) subscriptionState(ctx fiber.Ctx) error {
	target, ok := subscriptionTarget(ctx)
	if !ok {
		return nil
	}

	subscribed, err := s.SubscriptionService.IsSubscribed(ctx.Context(), utils.UserID(ctx), target)
	if err != nil {
		return subscriptionError(ctx, err, "failed to check the subscription")
	}

	return ctx.JSON(dto.SubscriptionStateResponse{Subscribed: subscribed})
}

func pairingCharacters(ctx fiber.Ctx) ([2]uuid.UUID, bool) {
	first, ok := utils.ParseIDParam(ctx, "first")
	if !ok {
		return [2]uuid.UUID{}, false
	}

	second, ok := utils.ParseIDParam(ctx, "second")
	if !ok {
		return [2]uuid.UUID{}, false
	}

	return [2]uuid.UUID{first, second}, true
}

func (s *Service) followPairing(ctx fiber.Ctx) error {
	characters, ok := pairingCharacters(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.FollowPairingRequest](ctx)
	if !ok {
		return nil
	}

	if _, err := s.SubscriptionService.FollowPairing(ctx.Context(), utils.UserID(ctx), characters, model.PairingKind(req.Kind)); err != nil {
		return subscriptionError(ctx, err, "failed to follow the pairing")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listSubscriptions(ctx fiber.Ctx) error {
	result, err := s.SubscriptionService.List(ctx.Context(), utils.UserID(ctx), spec.SubscriptionKind(ctx.Query("kind")), utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return subscriptionError(ctx, err, "failed to list subscriptions")
	}

	return ctx.JSON(result)
}
