package admin

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/password"
	"fanfiction.moe/internal/role"
	userpkg "fanfiction.moe/internal/user"

	"github.com/google/uuid"
)

func (s *service) listUsers(ctx context.Context, search string, page bounds.Page) ([]model.User, int, error) {
	if search == "" {
		return s.userRepo.ListAll(ctx, spec.UserListFilter{Limit: page.Limit(), Offset: page.Offset()})
	}

	lookup := spec.SearchQuery{
		IncludeHidden: true,
		Query:         search,
		Types:         []model.SearchEntityType{model.SearchEntityUser},
		Limit:         page.Limit(),
		Offset:        page.Offset(),
	}

	results, err := s.searchRepo.Search(ctx, lookup)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.searchRepo.Count(ctx, lookup)
	if err != nil {
		return nil, 0, err
	}

	ids := make([]uuid.UUID, 0, len(results))
	for _, result := range results {
		id, err := uuid.Parse(result.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("search result id: %w", err)
		}
		ids = append(ids, id)
	}

	found, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	byID := make(map[uuid.UUID]model.User, len(found))
	for _, user := range found {
		byID[user.ID] = user
	}

	users := make([]model.User, 0, len(ids))
	for _, id := range ids {
		if user, ok := byID[id]; ok {
			users = append(users, user)
		}
	}

	return users, total, nil
}

func (s *service) ListUsers(ctx context.Context, search string, page bounds.Page) (*dto.AdminUserListResponse, error) {
	users, total, err := s.listUsers(ctx, strings.TrimSpace(search), page)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	items := make([]dto.AdminUserItem, len(users))
	for i, u := range users {
		items[i] = dto.AdminUserItem{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			AvatarURL:   u.AvatarURL,
			Role:        role.Role(u.Role),
			Banned:      u.BannedAt != nil,
			Locked:      u.LockedAt != nil,
			CreatedAt:   u.CreatedAt,
		}
	}

	return &dto.AdminUserListResponse{
		Users:       items,
		Total:       min(total, userSearchLimit),
		TotalCapped: total > userSearchLimit,
		Limit:       page.Limit(),
		Offset:      page.Offset(),
	}, nil
}

func (s *service) GetUser(ctx context.Context, targetID uuid.UUID) (*dto.AdminUserDetailResponse, error) {
	u, err := s.userRepo.GetAdminDetail(ctx, targetID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	resp := &dto.AdminUserDetailResponse{
		ID:                u.ID,
		Username:          u.Username,
		DisplayName:       u.DisplayName,
		AvatarURL:         u.AvatarURL,
		Role:              role.Role(u.Role),
		Banned:            u.BannedAt != nil,
		Locked:            u.LockedAt != nil,
		CreatedAt:         u.CreatedAt,
		Email:             u.Email,
		EmailVerified:     u.EmailVerified,
		DisplayNameLocked: u.DisplayNameLocked,
		BanReason:         u.BanReason,
		LockReason:        u.LockReason,
	}

	if u.BannedAt != nil {
		resp.BannedAt = *u.BannedAt
	}
	if u.BannedByUser != nil {
		resp.BannedBy = u.BannedByUser.ToResponse()
	}
	if u.LockedAt != nil {
		resp.LockedAt = *u.LockedAt
	}

	return resp, nil
}

func generatePassword() (string, error) {
	const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	const length = 16

	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	out := make([]byte, length)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}

func (s *service) assertCanGrantRole(ctx context.Context, actorID uuid.UUID, granted role.Role) error {
	if granted.Rank() == 0 {
		return ErrUnknownRole
	}

	actorRole, err := s.roleRepo.GetRole(ctx, actorID)
	if err != nil {
		return fmt.Errorf("get actor role: %w", err)
	}

	if granted.Rank() >= actorRole.Rank() {
		return ErrRoleOutranksActor
	}

	return nil
}

func (s *service) SetUserRole(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, r role.Role) error {
	if err := s.assertCanGrantRole(ctx, actorID, r); err != nil {
		return err
	}

	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.roleRepo.SetRole(ctx, spec.UserRoleSpec{UserID: targetID, Role: r}); err != nil {
			return fmt.Errorf("set role: %w", err)
		}
		s.auditUserDetails(ctx, actorID, audit.ActionSetRole, targetID, string(r))
		return nil
	})
}

func (s *service) RemoveUserRole(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, r role.Role) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.roleRepo.RemoveRole(ctx, spec.UserRoleSpec{UserID: targetID, Role: r}); err != nil {
			return fmt.Errorf("remove role: %w", err)
		}
		s.auditUserDetails(ctx, actorID, audit.ActionRemoveRole, targetID, string(r))
		return nil
	})
}

func (s *service) BanUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, reason string) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.userRepo.BanUser(ctx, spec.UserBan{UserID: targetID, BannedBy: actorID, Reason: reason}); err != nil {
			return fmt.Errorf("ban user: %w", err)
		}
		if err := s.authSvc.LogoutEverywhere(ctx, targetID); err != nil {
			logger.Ctx(ctx).Error().Err(err).Str("user_id", targetID.String()).Msg("failed to invalidate sessions after ban")
		}
		s.auditUserDetails(ctx, actorID, audit.ActionBanUser, targetID, reason)
		return nil
	})
}

func (s *service) UnbanUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.userRepo.UnbanUser(ctx, targetID); err != nil {
			return fmt.Errorf("unban user: %w", err)
		}
		s.auditUser(ctx, actorID, audit.ActionUnbanUser, targetID)
		return nil
	})
}

func (s *service) LockUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, reason string) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.userRepo.LockUser(ctx, spec.UserLock{UserID: targetID, LockedBy: actorID, Reason: reason}); err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		s.auditUserDetails(ctx, actorID, audit.ActionLockUser, targetID, reason)
		return nil
	})
}

func (s *service) UnlockUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.userRepo.UnlockUser(ctx, targetID); err != nil {
			return fmt.Errorf("unlock user: %w", err)
		}
		s.auditUser(ctx, actorID, audit.ActionUnlockUser, targetID)
		return nil
	})
}

func (s *service) DeleteUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error {
	return s.guardedAction(ctx, actorID, targetID, func(target *model.User) error {
		details := ""
		if target.Username != "" {
			details = "username=" + target.Username
		}

		err := s.userRepo.RemoveAccount(ctx, spec.AccountDeletion{
			UserID: targetID,
			Audit: audit.NewEntry{
				ActorID:    actorID,
				Action:     audit.ActionDeleteUser,
				TargetType: audit.TargetUser,
				TargetID:   targetID.String(),
				Details:    details,
			},
		})
		if err != nil {
			return fmt.Errorf("delete user: %w", err)
		}

		if err := s.authSvc.LogoutEverywhere(ctx, targetID); err != nil {
			logger.Ctx(ctx).Error().Err(err).Str("user_id", targetID.String()).Msg("failed to log a deleted user out")
		}

		return nil
	})
}

func (s *service) ResetUserPassword(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) (string, error) {
	var newPassword string
	err := s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		generated, err := generatePassword()
		if err != nil {
			return fmt.Errorf("generate password: %w", err)
		}

		passwordHash, err := password.Current().Hash(ctx, generated)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}

		if err := s.userRepo.SetPasswordHash(ctx, spec.UserPasswordHashUpdate{UserID: targetID, PasswordHash: passwordHash}); err != nil {
			return fmt.Errorf("set password: %w", err)
		}

		if err := s.authSvc.LogoutEverywhere(ctx, targetID); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("user_id", targetID.String()).Msg("failed to invalidate sessions after password reset")
		}
		s.auditUser(ctx, actorID, audit.ActionResetPassword, targetID)
		newPassword = generated
		return nil
	})
	if err != nil {
		return "", err
	}
	return newPassword, nil
}

func (s *service) SetUserEmail(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, email string) error {
	return s.guardedAction(ctx, actorID, targetID, func(target *model.User) error {
		if err := s.authSvc.SetEmail(ctx, targetID, email); err != nil {
			return fmt.Errorf("set email: %w", err)
		}

		s.auditUserDetails(ctx, actorID, audit.ActionSetUserEmail, targetID, audit.ChangeDetails(target.Email, email))
		return nil
	})
}

func (s *service) VerifyUserEmail(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.authSvc.MarkEmailVerified(ctx, targetID); err != nil {
			return fmt.Errorf("verify email: %w", err)
		}

		s.auditUser(ctx, actorID, audit.ActionVerifyUserEmail, targetID)
		return nil
	})
}

func (s *service) UnverifyUserEmail(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.authSvc.MarkEmailUnverified(ctx, targetID); err != nil {
			return fmt.Errorf("unverify email: %w", err)
		}

		s.auditUser(ctx, actorID, audit.ActionUnverifyUserEmail, targetID)
		return nil
	})
}

func (s *service) SetUserDisplayName(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, displayName string) error {
	return s.guardedAction(ctx, actorID, targetID, func(target *model.User) error {
		clamped := userpkg.ClampDisplayName(displayName)
		if clamped == "" {
			return ErrEmptyDisplayName
		}

		if err := s.userRepo.SetDisplayName(ctx, spec.UserDisplayNameUpdate{UserID: targetID, DisplayName: clamped}); err != nil {
			return fmt.Errorf("set display name: %w", err)
		}

		s.auditUserDetails(ctx, actorID, audit.ActionSetDisplayName, targetID, audit.ChangeDetails(target.DisplayName, clamped))
		return nil
	})
}

func (s *service) SetDisplayNameLocked(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, locked bool) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.userRepo.SetDisplayNameLocked(ctx, spec.UserDisplayNameLockUpdate{UserID: targetID, Locked: locked}); err != nil {
			return fmt.Errorf("set display name lock: %w", err)
		}

		action := audit.ActionUnlockDisplayName
		if locked {
			action = audit.ActionLockDisplayName
		}
		s.auditUser(ctx, actorID, action, targetID)
		return nil
	})
}

func (s *service) ForceLogout(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error {
	return s.guardedAction(ctx, actorID, targetID, func(*model.User) error {
		if err := s.authSvc.LogoutEverywhere(ctx, targetID); err != nil {
			return fmt.Errorf("delete sessions: %w", err)
		}

		s.auditUser(ctx, actorID, audit.ActionForceLogout, targetID)
		return nil
	})
}
