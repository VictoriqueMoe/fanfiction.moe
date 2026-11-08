package controllers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"fanfiction.moe/internal/admin"
	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/giphy/banlist"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/upload"
	usersvc "fanfiction.moe/internal/user"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	roleMutation func(ctx context.Context, actorID, targetID uuid.UUID, r role.Role) error
)

func (s *Service) getAllAdminRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupAdminUsernameAvailable,
		s.setupAdminListUsers,
		s.setupAdminGetUser,
		s.setupAdminSetRole,
		s.setupAdminRemoveRole,
		s.setupAdminBanUser,
		s.setupAdminUnbanUser,
		s.setupAdminLockUser,
		s.setupAdminUnlockUser,
		s.setupAdminDeleteUser,
		s.setupAdminResetPassword,
		s.setupAdminSetUserEmail,
		s.setupAdminVerifyUserEmail,
		s.setupAdminUnverifyUserEmail,
		s.setupAdminSetDisplayName,
		s.setupAdminSetDisplayNameLock,
		s.setupAdminForceLogout,
		s.setupAdminUserAuditLog,
		s.setupAdminGetSettings,
		s.setupAdminUpdateSettings,
		s.setupAdminUploadOGImage,
		s.setupAdminSendTestEmail,
		s.setupAdminGetAuditLog,
		s.setupAdminCreateInvite,
		s.setupAdminListInvites,
		s.setupAdminDeleteInvite,
		s.setupAdminGetPermissions,
		s.setupAdminUpdateRolePermissions,
		s.setupAdminListBannedGiphy,
		s.setupAdminAddBannedGiphy,
		s.setupAdminRemoveBannedGiphy,
	}
}

func (s *Service) setupAdminListBannedGiphy(r fiber.Router) {
	r.Get("/admin/banned-gifs", s.requirePerm(authz.PermManageSettings), s.adminListBannedGiphy)
}

func (s *Service) setupAdminAddBannedGiphy(r fiber.Router) {
	r.Post("/admin/banned-gifs", s.requirePerm(authz.PermManageSettings), s.adminAddBannedGiphy)
}

func (s *Service) setupAdminRemoveBannedGiphy(r fiber.Router) {
	r.Delete("/admin/banned-gifs/:kind/:value", s.requirePerm(authz.PermManageSettings), s.adminRemoveBannedGiphy)
}

func (s *Service) adminListBannedGiphy(ctx fiber.Ctx) error {
	resp, err := s.AdminService.ListBannedGiphy(ctx.Context())
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(resp)
}

func (s *Service) adminAddBannedGiphy(ctx fiber.Ctx) error {
	actorID := utils.UserID(ctx)
	req, ok := utils.BindJSON[dto.AddBannedGiphyRequest](ctx)
	if !ok {
		return nil
	}
	resp, err := s.AdminService.AddBannedGiphy(ctx.Context(), actorID, req)
	if err != nil {
		if errors.Is(err, banlist.ErrInvalidInput) {
			return utils.BadRequest(ctx, "could not recognise a Giphy URL or ID in the input")
		}
		if errors.Is(err, banlist.ErrKindMismatch) {
			return utils.BadRequest(ctx, "supplied kind does not match the URL")
		}
		return handleAdminError(ctx, err)
	}
	return ctx.Status(fiber.StatusCreated).JSON(resp)
}

func (s *Service) adminRemoveBannedGiphy(ctx fiber.Ctx) error {
	actorID := utils.UserID(ctx)
	kind := ctx.Params("kind")
	value := ctx.Params("value")
	if err := s.AdminService.RemoveBannedGiphy(ctx.Context(), actorID, kind, value); err != nil {
		if errors.Is(err, banlist.ErrInvalidKind) {
			return utils.BadRequest(ctx, "kind must be gif or user")
		}
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) setupAdminListUsers(r fiber.Router) {
	r.Get("/admin/users", s.requirePerm(authz.PermViewUsers), s.adminListUsers)
}

func (s *Service) setupAdminUsernameAvailable(r fiber.Router) {
	r.Get("/admin/username-available", s.requirePerm(authz.PermViewUsers), s.adminUsernameAvailable)
}

func (s *Service) adminUsernameAvailable(ctx fiber.Ctx) error {
	username := strings.TrimSpace(ctx.Query("username"))
	if username == "" {
		return utils.BadRequest(ctx, "username is required")
	}

	err := s.UserService.CheckUsernameAvailable(ctx.Context(), username)
	if err != nil && !errors.Is(err, usersvc.ErrUsernameTaken) {
		return utils.InternalError(ctx, "failed to check username", err)
	}

	return ctx.JSON(dto.UsernameAvailabilityResponse{
		Username:  username,
		Available: err == nil,
	})
}

func (s *Service) setupAdminGetUser(r fiber.Router) {
	r.Get("/admin/users/:id", s.requirePerm(authz.PermViewUsers), s.adminGetUser)
}

func (s *Service) setupAdminSetRole(r fiber.Router) {
	r.Post("/admin/users/:id/role", s.requirePerm(authz.PermManageRoles), s.adminSetRole)
}

func (s *Service) setupAdminRemoveRole(r fiber.Router) {
	r.Delete("/admin/users/:id/role", s.requirePerm(authz.PermManageRoles), s.adminRemoveRole)
}

func (s *Service) setupAdminBanUser(r fiber.Router) {
	r.Post("/admin/users/:id/ban", s.requirePerm(authz.PermBanUser), s.adminBanUser)
}

func (s *Service) setupAdminUnbanUser(r fiber.Router) {
	r.Post("/admin/users/:id/unban", s.requirePerm(authz.PermBanUser), s.adminUnbanUser)
}

func (s *Service) setupAdminLockUser(r fiber.Router) {
	r.Post("/admin/users/:id/lock", s.requirePerm(authz.PermBanUser), s.adminLockUser)
}

func (s *Service) setupAdminUnlockUser(r fiber.Router) {
	r.Post("/admin/users/:id/unlock", s.requirePerm(authz.PermBanUser), s.adminUnlockUser)
}

func (s *Service) setupAdminDeleteUser(r fiber.Router) {
	r.Delete("/admin/users/:id", s.requirePerm(authz.PermDeleteAnyUser), s.adminDeleteUser)
}

func (s *Service) setupAdminResetPassword(r fiber.Router) {
	r.Post("/admin/users/:id/reset-password", s.requirePerm(authz.PermResetPassword), s.adminResetPassword)
}

func (s *Service) setupAdminSetUserEmail(r fiber.Router) {
	r.Put("/admin/users/:id/email", s.requirePerm(authz.PermManageUserEmail), s.adminSetUserEmail)
}

func (s *Service) setupAdminVerifyUserEmail(r fiber.Router) {
	r.Post("/admin/users/:id/verify-email", s.requirePerm(authz.PermSetEmailVerified), s.adminVerifyUserEmail)
}

func (s *Service) setupAdminUnverifyUserEmail(r fiber.Router) {
	r.Post("/admin/users/:id/unverify-email", s.requirePerm(authz.PermSetEmailVerified), s.adminUnverifyUserEmail)
}

func (s *Service) setupAdminSetDisplayName(r fiber.Router) {
	r.Put("/admin/users/:id/display-name", s.requirePerm(authz.PermManageUserAccount), s.adminSetDisplayName)
}

func (s *Service) setupAdminSetDisplayNameLock(r fiber.Router) {
	r.Put("/admin/users/:id/display-name-lock", s.requirePerm(authz.PermManageUserAccount), s.adminSetDisplayNameLock)
}

func (s *Service) setupAdminForceLogout(r fiber.Router) {
	r.Post("/admin/users/:id/force-logout", s.requirePerm(authz.PermBanUser), s.adminForceLogout)
}

func (s *Service) setupAdminUserAuditLog(r fiber.Router) {
	r.Get("/admin/users/:id/audit-log", s.requirePerm(authz.PermViewAuditLog), s.adminUserAuditLog)
}

func (s *Service) setupAdminGetSettings(r fiber.Router) {
	r.Get("/admin/settings", s.requirePerm(authz.PermManageSettings), s.adminGetSettings)
}

func (s *Service) setupAdminUpdateSettings(r fiber.Router) {
	r.Put("/admin/settings", s.requirePerm(authz.PermManageSettings), s.adminUpdateSettings)
}

func (s *Service) setupAdminSendTestEmail(r fiber.Router) {
	r.Post("/admin/settings/test-email", s.requirePerm(authz.PermManageSettings), s.adminSendTestEmail)
}

func (s *Service) setupAdminGetAuditLog(r fiber.Router) {
	r.Get("/admin/audit-log", s.requirePerm(authz.PermViewAuditLog), s.adminGetAuditLog)
}

func (s *Service) adminListUsers(ctx fiber.Ctx) error {
	search := ctx.Query("search")
	page := utils.Page(ctx, 20)

	result, err := s.AdminService.ListUsers(ctx.Context(), search, page)
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(result)
}

func (s *Service) adminGetUser(ctx fiber.Ctx) error {
	targetID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.AdminService.GetUser(ctx.Context(), targetID)
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(result)
}

func (s *Service) handleRoleMutation(ctx fiber.Ctx, op roleMutation) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.SetRoleRequest](ctx)
	if !ok {
		return nil
	}

	if err := op(ctx.Context(), actorID, targetID, role.Role(req.Role)); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminSetRole(ctx fiber.Ctx) error {
	return s.handleRoleMutation(ctx, s.AdminService.SetUserRole)
}

func (s *Service) adminRemoveRole(ctx fiber.Ctx) error {
	return s.handleRoleMutation(ctx, s.AdminService.RemoveUserRole)
}

func (s *Service) adminBanUser(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.BanUserRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.BanUser(ctx.Context(), actorID, targetID, req.Reason); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminUnbanUser(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.UnbanUser(ctx.Context(), actorID, targetID); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminLockUser(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.LockUserRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.LockUser(ctx.Context(), actorID, targetID, req.Reason); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminUnlockUser(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.UnlockUser(ctx.Context(), actorID, targetID); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminDeleteUser(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.DeleteUser(ctx.Context(), actorID, targetID); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminResetPassword(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	password, err := s.AdminService.ResetUserPassword(ctx.Context(), actorID, targetID)
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(dto.AdminResetPasswordResponse{Password: password})
}

func (s *Service) adminSetUserEmail(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.AdminSetEmailRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.SetUserEmail(ctx.Context(), actorID, targetID, req.Email); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminVerifyUserEmail(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.VerifyUserEmail(ctx.Context(), actorID, targetID); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminUnverifyUserEmail(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.UnverifyUserEmail(ctx.Context(), actorID, targetID); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminSetDisplayName(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.AdminSetDisplayNameRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.SetUserDisplayName(ctx.Context(), actorID, targetID, req.DisplayName); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminSetDisplayNameLock(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.AdminSetDisplayNameLockRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.SetDisplayNameLocked(ctx.Context(), actorID, targetID, req.Locked); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminForceLogout(ctx fiber.Ctx) error {
	actorID, targetID, ok := utils.ActorAndTarget(ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.ForceLogout(ctx.Context(), actorID, targetID); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminUserAuditLog(ctx fiber.Ctx) error {
	targetID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	page := utils.Page(ctx, 20)

	result, err := s.AdminService.GetUserAuditLog(ctx.Context(), targetID, page)
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(result)
}

func (s *Service) adminGetSettings(ctx fiber.Ctx) error {
	result, err := s.AdminService.GetSettings(ctx.Context())
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(result)
}

func (s *Service) adminUpdateSettings(ctx fiber.Ctx) error {
	actorID := utils.UserID(ctx)

	req, ok := utils.BindJSON[dto.UpdateSettingsRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.UpdateSettings(ctx.Context(), actorID, req.Settings); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) setupAdminUploadOGImage(r fiber.Router) {
	r.Post("/admin/settings/og-image", s.requirePerm(authz.PermManageSettings), s.adminUploadOGImage)
}

func (s *Service) adminUploadOGImage(ctx fiber.Ctx) error {
	file, err := utils.ReceiveFile(ctx, s.UploadService, "image")
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer file.Close()

	if file.Size > int64(s.SettingsService.GetInt(ctx.Context(), config.SettingMaxImageSize)) {
		return utils.BadRequest(ctx, "file too large")
	}

	sniffed, wrapped, err := upload.DetectContentType(file.File)
	if err != nil {
		return utils.BadRequest(ctx, "failed to read file")
	}
	if sniffed != "image/jpeg" {
		return utils.BadRequest(ctx, "only jpg images are allowed")
	}

	filename := fmt.Sprintf("og_default_%d.jpg", time.Now().UnixMilli())
	url, err := s.UploadService.SaveFile(ctx.Context(), "branding", filename, wrapped)
	if err != nil {
		return utils.InternalError(ctx, "failed to save image", err)
	}

	return ctx.JSON(fiber.Map{"image_url": url})
}

func (s *Service) adminSendTestEmail(ctx fiber.Ctx) error {
	actorID := utils.UserID(ctx)

	if err := s.AdminService.SendTestEmail(ctx.Context(), actorID); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func (s *Service) adminGetAuditLog(ctx fiber.Ctx) error {
	action := audit.Action(ctx.Query("action"))
	page := utils.Page(ctx, 50)

	result, err := s.AdminService.GetAuditLog(ctx.Context(), action, page)
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(result)
}

func (s *Service) setupAdminCreateInvite(r fiber.Router) {
	r.Post("/admin/invites", s.requirePerm(authz.PermManageRoles), s.adminCreateInvite)
}

func (s *Service) setupAdminListInvites(r fiber.Router) {
	r.Get("/admin/invites", s.requirePerm(authz.PermManageRoles), s.adminListInvites)
}

func (s *Service) setupAdminDeleteInvite(r fiber.Router) {
	r.Delete("/admin/invites/:code", s.requirePerm(authz.PermManageRoles), s.adminDeleteInvite)
}

func (s *Service) adminCreateInvite(ctx fiber.Ctx) error {
	actorID := utils.UserID(ctx)

	result, err := s.AdminService.CreateInvite(ctx.Context(), actorID)
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.Status(fiber.StatusCreated).JSON(result)
}

func (s *Service) adminListInvites(ctx fiber.Ctx) error {
	page := utils.Page(ctx, 50)

	result, err := s.AdminService.ListInvites(ctx.Context(), page)
	if err != nil {
		return handleAdminError(ctx, err)
	}
	return ctx.JSON(result)
}

func (s *Service) adminDeleteInvite(ctx fiber.Ctx) error {
	actorID := utils.UserID(ctx)
	code := ctx.Params("code")

	if err := s.AdminService.DeleteInvite(ctx.Context(), actorID, code); err != nil {
		return handleAdminError(ctx, err)
	}
	return utils.OK(ctx)
}

func handleAdminError(ctx fiber.Ctx, err error) error {
	if errors.Is(err, admin.ErrUserNotFound) {
		return utils.NotFound(ctx, "user not found")
	}
	if errors.Is(err, admin.ErrProtectedUser) {
		return utils.Forbidden(ctx, "this user cannot be modified")
	}
	if errors.Is(err, admin.ErrUnknownRole) {
		return utils.BadRequest(ctx, "unknown role")
	}
	if errors.Is(err, admin.ErrRoleOutranksActor) {
		return utils.Forbidden(ctx, "cannot grant a role equal to or above your own")
	}
	if errors.Is(err, admin.ErrImmutableRole) {
		return utils.Forbidden(ctx, "this role's permissions cannot be edited")
	}
	if errors.Is(err, admin.ErrRestrictedPermission) {
		return utils.Forbidden(ctx, admin.ErrRestrictedPermission.Error())
	}
	if errors.Is(err, admin.ErrUnknownPermission) {
		return utils.BadRequest(ctx, "unknown permission")
	}
	if errors.Is(err, admin.ErrNoEmailAddress) {
		return utils.BadRequest(ctx, "your account has no email address set")
	}
	if errors.Is(err, admin.ErrEmptyDisplayName) {
		return utils.BadRequest(ctx, "display name is required")
	}
	if errors.Is(err, auth.ErrInvalidEmail) {
		return utils.BadRequest(ctx, "a valid email address is required")
	}
	if errors.Is(err, auth.ErrEmailTaken) {
		return utils.BadRequest(ctx, "that email address is already in use")
	}
	if errors.Is(err, auth.ErrEmailAlreadyVerified) {
		return utils.BadRequest(ctx, "this email address is already verified")
	}
	if errors.Is(err, auth.ErrEmailNotVerified) {
		return utils.BadRequest(ctx, "this email address is not verified")
	}
	if errors.Is(err, auth.ErrNoEmailAddress) {
		return utils.BadRequest(ctx, "this user has no email address set")
	}
	if errors.Is(err, auth.ErrUserNotFound) {
		return utils.NotFound(ctx, "user not found")
	}
	if rejected, ok := errors.AsType[*settings.RejectedError](err); ok {
		return utils.BadRequest(ctx, rejected.Error())
	}
	return utils.InternalError(ctx, "admin action failed", err)
}

func (s *Service) setupAdminGetPermissions(r fiber.Router) {
	r.Get("/admin/permissions", s.requirePerm(authz.PermManageRoles), s.adminGetPermissions)
}

func (s *Service) setupAdminUpdateRolePermissions(r fiber.Router) {
	r.Put("/admin/permissions/roles/:role", s.requirePerm(authz.PermManageRoles), s.adminUpdateRolePermissions)
}

func (s *Service) adminGetPermissions(ctx fiber.Ctx) error {
	result, err := s.AdminService.GetPermissionSettings(ctx.Context())
	if err != nil {
		return handleAdminError(ctx, err)
	}

	return ctx.JSON(result)
}

func (s *Service) adminUpdateRolePermissions(ctx fiber.Ctx) error {
	actorID := utils.UserID(ctx)
	roleName := ctx.Params("role")

	req, ok := utils.BindJSON[dto.UpdatePermissionsRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.AdminService.UpdateRolePermissions(ctx.Context(), actorID, roleName, req.Permissions); err != nil {
		return handleAdminError(ctx, err)
	}

	return utils.OK(ctx)
}
