package controllers

import (
	"errors"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bookmark"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	fanficsvc "fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/subscription"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func (s *Service) getAllShelfRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupGiveKudos,
		s.setupTakeBackKudos,
		s.setupSaveBookmark,
		s.setupRemoveBookmark,
		s.setupListBookmarks,
		s.setupSubscribe,
		s.setupUnsubscribe,
		s.setupSubscriptionState,
		s.setupListSubscriptions,
		s.setupFollowPairing,
		s.setupCharacterPairings,
	}
}

func (s *Service) setupFollowPairing(r fiber.Router) {
	r.Put("/pairings/:first/:second/subscription", s.requireAuth(), s.followPairing)
}

func (s *Service) setupCharacterPairings(r fiber.Router) {
	r.Get("/characters/:id/pairings", s.requireAuth(), s.characterPairings)
}

func (s *Service) setupGiveKudos(r fiber.Router) {
	r.Post("/fanfics/:id/kudos", s.requireAuth(), s.giveKudos)
}

func (s *Service) setupTakeBackKudos(r fiber.Router) {
	r.Delete("/fanfics/:id/kudos", s.requireAuth(), s.takeBackKudos)
}

func (s *Service) setupSaveBookmark(r fiber.Router) {
	r.Put("/fanfics/:id/bookmark", s.requireAuth(), s.saveBookmark)
}

func (s *Service) setupRemoveBookmark(r fiber.Router) {
	r.Delete("/fanfics/:id/bookmark", s.requireAuth(), s.removeBookmark)
}

func (s *Service) setupListBookmarks(r fiber.Router) {
	r.Get("/users/:username/bookmarks", s.optionalAuth(), s.listBookmarks)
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

func shelfError(ctx fiber.Ctx, err error, failure string) error {
	if utils.MapFilterError(ctx, err) {
		return nil
	}

	switch {
	case errors.Is(err, fanficsvc.ErrOwnStoryKudos),
		errors.Is(err, bookmark.ErrNotesTooLong),
		errors.Is(err, subscription.ErrUnknownKind),
		errors.Is(err, subscription.ErrCannotFollowSelf),
		errors.Is(err, subscription.ErrPairingOfOne):
		return utils.BadRequest(ctx, err.Error())
	case errors.Is(err, block.ErrUserBlocked):
		return utils.Forbidden(ctx, "user is blocked")
	case errors.Is(err, fanficsvc.ErrNotFound), errors.Is(err, bookmark.ErrStoryMissing):
		return utils.NotFound(ctx, "story not found")
	case errors.Is(err, bookmark.ErrNotFound):
		return utils.NotFound(ctx, "bookmark not found")
	case errors.Is(err, subscription.ErrNotFound):
		return utils.NotFound(ctx, "nothing to subscribe to")
	}

	return utils.InternalError(ctx, failure, err)
}

func (s *Service) giveKudos(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.GiveKudos(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return shelfError(ctx, err, "failed to leave kudos")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) takeBackKudos(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.TakeBackKudos(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return shelfError(ctx, err, "failed to take back kudos")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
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
		return shelfError(ctx, err, "failed to save the bookmark")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) removeBookmark(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.BookmarkService.Remove(ctx.Context(), utils.UserID(ctx), id); err != nil {
		return shelfError(ctx, err, "failed to remove the bookmark")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listBookmarks(ctx fiber.Ctx) error {
	ownerID, ok, err := s.memberID(ctx)
	if !ok {
		return err
	}

	result, err := s.BookmarkService.List(ctx.Context(), ownerID, utils.UserID(ctx), utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return shelfError(ctx, err, "failed to list bookmarks")
	}

	return ctx.JSON(result)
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
		return shelfError(ctx, err, "failed to subscribe")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) unsubscribe(ctx fiber.Ctx) error {
	target, ok := subscriptionTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.SubscriptionService.Unsubscribe(ctx.Context(), utils.UserID(ctx), target); err != nil {
		return shelfError(ctx, err, "failed to unsubscribe")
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
		return shelfError(ctx, err, "failed to check the subscription")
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

	if _, err := s.SubscriptionService.FollowPairing(ctx.Context(), utils.UserID(ctx), characters); err != nil {
		return shelfError(ctx, err, "failed to follow the pairing")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) characterPairings(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.SubscriptionService.CharacterPairings(ctx.Context(), utils.UserID(ctx), id, utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return shelfError(ctx, err, "failed to list the character's pairings")
	}

	return ctx.JSON(result)
}

func (s *Service) listSubscriptions(ctx fiber.Ctx) error {
	result, err := s.SubscriptionService.List(ctx.Context(), utils.UserID(ctx), spec.SubscriptionKind(ctx.Query("kind")), utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return shelfError(ctx, err, "failed to list subscriptions")
	}

	return ctx.JSON(result)
}
