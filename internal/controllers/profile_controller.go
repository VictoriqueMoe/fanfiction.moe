package controllers

import (
	"context"
	"errors"
	"io"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/profile"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/user"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	imageUpload func(ctx context.Context, userID uuid.UUID, size int64, reader io.Reader) (string, error)
)

func (s *Service) getAllProfileRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupUpdateProfileRoute,
		s.setupSaveSettingRoute,
		s.setupUploadAvatarRoute,
		s.setupUploadBannerRoute,
		s.setupChangePasswordRoute,
		s.setupDeleteAccountRoute,
		s.setupGetProfileRoute,
		s.setupStaffRoute,
	}
}

func (s *Service) setupGetProfileRoute(r fiber.Router) {
	r.Get("/users/:username", s.optionalAuth(), s.getProfile)
}

func (s *Service) setupStaffRoute(r fiber.Router) {
	r.Get("/staff", s.staff)
}

func (s *Service) setupUpdateProfileRoute(r fiber.Router) {
	r.Put("/auth/profile", s.requireAuth(), s.updateProfile)
}

func (s *Service) setupSaveSettingRoute(r fiber.Router) {
	r.Put("/auth/settings/:key", s.requireAuth(), s.saveSetting)
}

func (s *Service) setupUploadAvatarRoute(r fiber.Router) {
	r.Post("/auth/avatar", s.requireAuth(), s.limitUploads(), s.profileImageHandler("avatar", "avatar_url", s.ProfileService.UploadAvatar))
}

func (s *Service) setupUploadBannerRoute(r fiber.Router) {
	r.Post("/auth/banner", s.requireAuth(), s.limitUploads(), s.profileImageHandler("banner", "banner_url", s.ProfileService.UploadBanner))
}

func (s *Service) setupChangePasswordRoute(r fiber.Router) {
	r.Put("/auth/password", s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByClientIP), s.requireAuth(), s.changePassword)
}

func (s *Service) setupDeleteAccountRoute(r fiber.Router) {
	r.Delete("/auth/account", s.RateLimiter.Limit(cache.RateLimitLogin, config.SettingRateLimitCredentials, middleware.ByClientIP), s.requireAuth(), s.deleteAccount)
}

func (s *Service) getProfile(ctx fiber.Ctx) error {
	result, err := s.ProfileService.GetProfile(ctx.Context(), ctx.Params("username"), utils.UserID(ctx))
	if err != nil {
		if errors.Is(err, profile.ErrUserNotFound) {
			return utils.NotFound(ctx, "user not found")
		}
		return utils.InternalError(ctx, "failed to get profile", err)
	}

	return ctx.JSON(result)
}

func (s *Service) staff(ctx fiber.Ctx) error {
	staff, err := s.UserService.ListStaff(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to load staff", err)
	}
	return ctx.JSON(staff)
}

func (s *Service) updateProfile(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.UpdateProfileRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.ProfileService.UpdateProfile(ctx.Context(), utils.UserID(ctx), req); err != nil {
		if utils.MapFilterError(ctx, err) {
			return nil
		}
		switch {
		case errors.Is(err, profile.ErrDisplayNameLocked):
			return utils.Forbidden(ctx, err.Error())
		case errors.Is(err, profile.ErrEmptyDisplayName),
			errors.Is(err, profile.ErrInvalidDOB),
			errors.Is(err, profile.ErrFutureDOB),
			errors.Is(err, profile.ErrInvalidDefaultProfileTab),
			errors.Is(err, profile.ErrInvalidDMsFrom),
			errors.Is(err, profile.ErrInvalidWebsite):
			return utils.BadRequest(ctx, err.Error())
		}
		return utils.InternalError(ctx, "failed to update profile", err)
	}

	return utils.OK(ctx)
}

func (s *Service) saveSetting(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.SaveSettingRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.UserService.SaveSetting(ctx.Context(), utils.UserID(ctx), ctx.Params("key"), req.Value); err != nil {
		switch {
		case errors.Is(err, user.ErrUnknownSetting):
			return utils.NotFound(ctx, err.Error())
		case errors.Is(err, user.ErrInvalidSetting):
			return utils.BadRequest(ctx, err.Error())
		}
		return utils.InternalError(ctx, "failed to save the setting", err)
	}

	return utils.OK(ctx)
}

func (s *Service) profileImageHandler(field, responseKey string, save imageUpload) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		file, err := utils.ReceiveFile(ctx, s.UploadService, field)
		if err != nil {
			return utils.UploadFailed(ctx, err)
		}
		defer file.Close()

		url, err := save(ctx.Context(), utils.UserID(ctx), file.Size, file)
		if err != nil {
			if errors.Is(err, upload.ErrFileTooLarge) || errors.Is(err, upload.ErrInvalidFileType) || errors.Is(err, upload.ErrTooManyUploads) {
				return utils.BadRequest(ctx, err.Error())
			}
			return utils.InternalError(ctx, "failed to upload "+field, err)
		}

		return ctx.JSON(fiber.Map{responseKey: url})
	}
}

func (s *Service) changePassword(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.ChangePasswordRequest](ctx)
	if !ok {
		return nil
	}

	token, err := s.SessionManager.Token(ctx)
	if err != nil {
		return utils.InternalError(ctx, "failed to read your session", err)
	}

	if err := s.AuthService.ChangePassword(ctx.Context(), utils.UserID(ctx), token, req); err != nil {
		return s.passwordError(ctx, err, "failed to change password")
	}

	return utils.OK(ctx)
}

func (s *Service) deleteAccount(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.DeleteAccountRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.ProfileService.DeleteAccount(ctx.Context(), utils.UserID(ctx), req); err != nil {
		return s.passwordError(ctx, err, "failed to delete your account")
	}

	cleared, err := s.SessionManager.ExpiredCookie(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "your account is deleted, but the session cookie could not be cleared", err)
	}
	ctx.Cookie(cleared)

	return utils.OK(ctx)
}

func (s *Service) passwordError(ctx fiber.Ctx, err error, fallback string) error {
	var short user.PasswordTooShortError

	switch {
	case errors.Is(err, user.ErrIncorrectPassword):
		return utils.Forbidden(ctx, err.Error())
	case errors.As(err, &short):
		return utils.BadRequest(ctx, short.Error())
	case errors.Is(err, user.ErrPasswordTooLong):
		return utils.BadRequest(ctx, err.Error())
	case errors.Is(err, user.ErrUserNotFound):
		return utils.NotFound(ctx, err.Error())
	}

	return utils.InternalError(ctx, fallback, err)
}

func (s *Service) memberID(ctx fiber.Ctx) (uuid.UUID, bool, error) {
	id, err := s.UserService.IDByUsername(ctx.Context(), ctx.Params("username"))
	switch {
	case errors.Is(err, user.ErrUserNotFound):
		return uuid.Nil, false, utils.NotFound(ctx, "member not found")
	case err != nil:
		return uuid.Nil, false, utils.InternalError(ctx, "failed to find the member", err)
	}

	return id, true, nil
}
