package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	UserRepository interface {
		dao.UserDAO

		RegisterAccount(ctx context.Context, registration spec.NewRegistration, tx ...*sql.Tx) (*model.User, error)
		ResetPassword(ctx context.Context, update spec.PasswordUpdate, tx ...*sql.Tx) error
		SetEmailVerified(ctx context.Context, s spec.UserEmailVerification, tx ...*sql.Tx) error
		ConfirmEmailVerification(ctx context.Context, s spec.UserEmailConfirmation, tx ...*sql.Tx) error
	}

	userRepository struct {
		dao.UserDAO

		db            *sql.DB
		cache         *cache.Manager
		roles         RoleRepository
		auditLogs     AuditLogRepository
		verifications EmailVerificationRepository
		invites       InviteRepository
		sessions      SessionRepository
		resets        PasswordResetRepository
		twoFactor     TwoFactorRepository
		characters    CharacterRepository
		categories    CategoryRepository
	}
)

func NewUserRepo(database *sql.DB, d dao.UserDAO, c *cache.Manager, roles RoleRepository, auditLogs AuditLogRepository, verifications EmailVerificationRepository, invites InviteRepository, sessions SessionRepository, resets PasswordResetRepository, twoFactor TwoFactorRepository, characters CharacterRepository, categories CategoryRepository) UserRepository {
	return &userRepository{
		UserDAO:       d,
		db:            database,
		cache:         c,
		roles:         roles,
		auditLogs:     auditLogs,
		verifications: verifications,
		invites:       invites,
		sessions:      sessions,
		resets:        resets,
		twoFactor:     twoFactor,
		characters:    characters,
		categories:    categories,
	}
}

func (r *userRepository) RegisterAccount(ctx context.Context, registration spec.NewRegistration, tx ...*sql.Tx) (*model.User, error) {
	var created *model.User

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		var err error

		created, err = r.UserDAO.Create(ctx, registration.Account.User, tx)
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		if registration.Account.Role != "" {
			assignment := spec.UserRoleSpec{
				UserID: created.ID,
				Role:   registration.Account.Role,
			}

			if err := r.roles.SetRole(ctx, assignment, tx); err != nil {
				return fmt.Errorf("assign initial role: %w", err)
			}
		}

		if !registration.Account.User.EmailVerified {
			verification := spec.NewEmailVerification{
				TokenHash: registration.VerificationHash,
				UserID:    created.ID,
				ExpiresAt: registration.VerificationExpiresAt,
			}

			if err := r.verifications.Issue(ctx, verification, tx); err != nil {
				return fmt.Errorf("store verification token: %w", err)
			}
		}

		entry := audit.NewEntry{
			ActorID:    created.ID,
			Action:     audit.ActionUserCreated,
			TargetType: audit.TargetUser,
			TargetID:   created.ID.String(),
			Details:    "username=" + registration.Account.User.Username,
			SubjectID:  created.ID,
		}

		if err := r.auditLogs.Create(ctx, entry, tx); err != nil {
			return fmt.Errorf("write user_created audit log: %w", err)
		}

		if registration.InviteCode != "" {
			if err := r.invites.MarkUsed(ctx, spec.InviteRedemption{Code: registration.InviteCode, UsedBy: created.ID}, tx); err != nil {
				if errors.Is(err, daoerr.ErrInviteUnavailable) {
					return err
				}

				return fmt.Errorf("mark invite as used: %w", err)
			}
		}

		if err := r.sessions.Create(ctx, spec.NewSession{Token: registration.SessionToken, UserID: created.ID, ExpiresAt: registration.SessionExpiresAt}, tx); err != nil {
			return fmt.Errorf("create session: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if registration.Account.Role != "" {
		logger.Ctx(ctx).Info().Str("user_id", created.ID.String()).Str("username", registration.Account.User.Username).Msg("first user created, assigned super admin role")
	}

	return created, nil
}

func (r *userRepository) ResetPassword(ctx context.Context, update spec.PasswordUpdate, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		password := spec.UserPasswordHashUpdate{
			UserID:       update.UserID,
			PasswordHash: update.PasswordHash,
		}

		if err := r.UserDAO.SetPasswordHash(ctx, password, tx); err != nil {
			return fmt.Errorf("set password: %w", err)
		}

		if err := r.resets.MarkUsed(ctx, update.TokenHash, tx); err != nil {
			return fmt.Errorf("mark reset token used: %w", err)
		}

		if err := r.sessions.DeleteAllForUser(ctx, update.UserID, tx); err != nil {
			return fmt.Errorf("invalidate sessions after password reset: %w", err)
		}

		if err := r.verifications.DeletePendingEmailChangesForUser(ctx, update.UserID, tx); err != nil {
			return fmt.Errorf("cancel pending email changes after password reset: %w", err)
		}

		if err := r.twoFactor.DeleteTrustedDevicesForUser(ctx, update.UserID, tx); err != nil {
			return fmt.Errorf("forget trusted devices after password reset: %w", err)
		}

		entry := audit.NewEntry{
			ActorID:    update.UserID,
			Action:     audit.ActionPasswordReset,
			TargetType: audit.TargetUser,
			TargetID:   update.UserID.String(),
			SubjectID:  update.UserID,
		}

		if err := r.auditLogs.Create(ctx, entry, tx); err != nil {
			return fmt.Errorf("write password_reset audit log: %w", err)
		}

		return nil
	})
}

func (r *userRepository) SetEmailVerified(ctx context.Context, s spec.UserEmailVerification, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if s.Verified {
			if err := r.UserDAO.MarkEmailVerified(ctx, s.UserID, tx); err != nil {
				return fmt.Errorf("mark email verified: %w", err)
			}
		} else {
			if err := r.UserDAO.MarkEmailUnverified(ctx, s.UserID, tx); err != nil {
				return fmt.Errorf("mark email unverified: %w", err)
			}
		}

		if err := r.verifications.DeleteUnusedForUser(ctx, s.UserID, tx); err != nil {
			return fmt.Errorf("clear verification tokens: %w", err)
		}

		return nil
	})
}

func (r *userRepository) ConfirmEmailVerification(ctx context.Context, s spec.UserEmailConfirmation, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if s.PendingEmail != "" {
			if err := r.UserDAO.SetEmail(ctx, spec.UserEmailUpdate{UserID: s.UserID, Email: s.PendingEmail}, tx); err != nil {
				return fmt.Errorf("apply the new email address: %w", err)
			}
		}

		if err := r.UserDAO.MarkEmailVerified(ctx, s.UserID, tx); err != nil {
			return fmt.Errorf("mark email verified: %w", err)
		}

		if err := r.verifications.MarkUsed(ctx, s.TokenHash, tx); err != nil {
			return fmt.Errorf("mark verification token used: %w", err)
		}

		return nil
	})
}

func (r *userRepository) DeleteAccount(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	deleting, err := r.characters.ListOfUser(ctx, userID, tx...)
	if err != nil {
		return err
	}

	related, err := r.characters.ListRelatedTo(ctx, characterIDs(deleting), tx...)
	if err != nil {
		return err
	}

	universes, err := r.categories.ListUniversesByOwner(ctx, userID, tx...)
	if err != nil {
		return err
	}

	if err := r.UserDAO.DeleteAccount(ctx, userID, tx...); err != nil {
		return err
	}

	r.invalidateAfterUserDelete(ctx, userID, deleting, related, universes, tx)

	return nil
}

func (r *userRepository) AdminDeleteAccount(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	deleting, err := r.characters.ListOfUser(ctx, userID, tx...)
	if err != nil {
		return err
	}

	related, err := r.characters.ListRelatedTo(ctx, characterIDs(deleting), tx...)
	if err != nil {
		return err
	}

	universes, err := r.categories.ListUniversesByOwner(ctx, userID, tx...)
	if err != nil {
		return err
	}

	if err := r.UserDAO.AdminDeleteAccount(ctx, userID, tx...); err != nil {
		return err
	}

	r.invalidateAfterUserDelete(ctx, userID, deleting, related, universes, tx)

	return nil
}

func characterIDs(characters []model.CharacterSummary) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(characters))
	for _, character := range characters {
		ids = append(ids, character.ID)
	}

	return ids
}

func (r *userRepository) invalidateAfterUserDelete(ctx context.Context, userID uuid.UUID, characters []model.CharacterSummary, related []uuid.UUID, universes []model.FanficCategory, tx []*sql.Tx) {
	if err := r.cache.Del(ctx, cache.UserRole.Key(userID.String()), cache.UserBlockedIDs.Key(userID.String())); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to invalidate caches after deleting a user")
	}

	invalidateCharacterCache(ctx, r.cache, tx, characters)
	invalidateCharacterCacheByID(ctx, r.cache, tx, related...)

	universeIDs := make([]uuid.UUID, 0, len(universes))
	for _, universe := range universes {
		universeIDs = append(universeIDs, universe.ID)
	}

	invalidateCategoryCache(ctx, r.cache, tx, universeIDs...)
}
