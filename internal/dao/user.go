package dao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	UserDAO interface {
		Create(ctx context.Context, s spec.NewUser, tx ...*sql.Tx) (*model.User, error)
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.User, error)
		GetByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.User, error)
		GetByUsername(ctx context.Context, username string, tx ...*sql.Tx) (*model.User, error)
		GetByUsernames(ctx context.Context, usernames []string, tx ...*sql.Tx) ([]model.User, error)
		ExistsByUsername(ctx context.Context, username string, tx ...*sql.Tx) (bool, error)
		Count(ctx context.Context, tx ...*sql.Tx) (int, error)
		GetProfileByUsername(ctx context.Context, s spec.UserProfileLookup, tx ...*sql.Tx) (*model.UserProfile, error)
		GetAdminDetail(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.UserAdminDetail, error)
		UpdateProfile(ctx context.Context, s spec.UserProfileUpdate, tx ...*sql.Tx) error
		UpdateAvatarURL(ctx context.Context, s spec.UserAvatarUpdate, tx ...*sql.Tx) error
		UpdateBannerURL(ctx context.Context, s spec.UserBannerUpdate, tx ...*sql.Tx) error
		UpdateAppearance(ctx context.Context, s spec.UserAppearanceUpdate, tx ...*sql.Tx) error
		SetSettings(ctx context.Context, s spec.UserSettingsUpdate, tx ...*sql.Tx) error
		SetPasswordHash(ctx context.Context, s spec.UserPasswordHashUpdate, tx ...*sql.Tx) error
		SetEmail(ctx context.Context, s spec.UserEmailUpdate, tx ...*sql.Tx) error
		SetDisplayName(ctx context.Context, s spec.UserDisplayNameUpdate, tx ...*sql.Tx) error
		SetDisplayNameLocked(ctx context.Context, s spec.UserDisplayNameLockUpdate, tx ...*sql.Tx) error
		MarkEmailVerified(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		MarkEmailUnverified(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		EmailInUse(ctx context.Context, s spec.UserEmailFilter, tx ...*sql.Tx) (bool, error)
		DeleteAccount(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		ListAll(ctx context.Context, s spec.UserListFilter, tx ...*sql.Tx) ([]model.User, int, error)
		ListPublic(ctx context.Context, tx ...*sql.Tx) ([]model.User, error)
		BanUser(ctx context.Context, s spec.UserBan, tx ...*sql.Tx) error
		UnbanUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		LockUser(ctx context.Context, s spec.UserLock, tx ...*sql.Tx) error
		UnlockUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		IsLocked(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) (bool, error)
	}

	userDAO struct {
		db *sql.DB
	}

	userJoinRow = sqlcgen.GetUserByIDRow
)

func toUserModel(row userJoinRow) (model.User, error) {
	var settings model.UserSettings
	if len(row.Settings) > 0 {
		if err := json.Unmarshal(row.Settings, &settings); err != nil {
			return model.User{}, fmt.Errorf("read settings of user %s: %w", row.ID, err)
		}
	}

	return model.User{
		ID:                 row.ID,
		Username:           row.Username,
		PasswordHash:       row.PasswordHash,
		DisplayName:        row.DisplayName,
		DisplayNameLocked:  row.DisplayNameLocked,
		CreatedAt:          row.CreatedAt.UTC().Format(time.RFC3339),
		Bio:                row.Bio,
		AvatarURL:          row.AvatarUrl,
		BannerURL:          row.BannerUrl,
		Gender:             row.Gender,
		PronounSubject:     row.PronounSubject,
		PronounPossessive:  row.PronounPossessive,
		BannedAt:           nullTimeToStringPtr(row.BannedAt),
		BannedBy:           row.BannedBy,
		BanReason:          row.BanReason,
		LockedAt:           nullTimeToStringPtr(row.LockedAt),
		LockedBy:           row.LockedBy,
		LockReason:         row.LockReason,
		SocialTwitter:      row.SocialTwitter,
		SocialDiscord:      row.SocialDiscord,
		SocialTumblr:       row.SocialTumblr,
		SocialGithub:       row.SocialGithub,
		SocialBluesky:      row.SocialBluesky,
		SocialFediverse:    row.SocialFediverse,
		Website:            row.Website,
		BannerPosition:     float64(row.BannerPosition),
		Email:              row.Email,
		EmailPublic:        row.EmailPublic,
		EmailVerified:      row.EmailVerified,
		VerifyGraceUntil:   row.VerifyGraceUntil.UTC().Format(time.RFC3339),
		EmailNotifications: row.EmailNotifications,
		DefaultProfileTab:  row.DefaultProfileTab,
		Theme:              row.Theme,
		DMsFrom:            row.DmsFrom,
		HideMature:         row.HideMature,
		DOB:                row.Dob,
		DOBPublic:          row.DobPublic,
		AllowKudos:         row.AllowKudos,
		NotificationPopups: row.NotificationPopups,
		DefaultLanguage:    row.DefaultLanguage,
		StoryLanguages:     row.StoryLanguages,
		Settings:           settings,
		Role:               row.Role,
		RolePermissions:    row.RolePermissions,
	}, nil
}

func embeddedUserRow(user sqlcgen.User, role string) userJoinRow {
	return userJoinRow{
		ID:                 user.ID,
		Username:           user.Username,
		PasswordHash:       user.PasswordHash,
		DisplayName:        user.DisplayName,
		DisplayNameLocked:  user.DisplayNameLocked,
		CreatedAt:          user.CreatedAt,
		Bio:                user.Bio,
		AvatarUrl:          user.AvatarUrl,
		BannerUrl:          user.BannerUrl,
		Gender:             user.Gender,
		PronounSubject:     user.PronounSubject,
		PronounPossessive:  user.PronounPossessive,
		BannedAt:           user.BannedAt,
		BannedBy:           user.BannedBy,
		BanReason:          user.BanReason,
		LockedAt:           user.LockedAt,
		LockedBy:           user.LockedBy,
		LockReason:         user.LockReason,
		SocialTwitter:      user.SocialTwitter,
		SocialDiscord:      user.SocialDiscord,
		SocialTumblr:       user.SocialTumblr,
		SocialGithub:       user.SocialGithub,
		SocialBluesky:      user.SocialBluesky,
		SocialFediverse:    user.SocialFediverse,
		Website:            user.Website,
		BannerPosition:     user.BannerPosition,
		Email:              user.Email,
		EmailPublic:        user.EmailPublic,
		EmailVerified:      user.EmailVerified,
		VerifyGraceUntil:   user.VerifyGraceUntil,
		EmailNotifications: user.EmailNotifications,
		DefaultProfileTab:  user.DefaultProfileTab,
		Theme:              user.Theme,
		DmsFrom:            user.DmsFrom,
		HideMature:         user.HideMature,
		Dob:                user.Dob,
		DobPublic:          user.DobPublic,
		AllowKudos:         user.AllowKudos,
		NotificationPopups: user.NotificationPopups,
		DefaultLanguage:    user.DefaultLanguage,
		StoryLanguages:     user.StoryLanguages,
		Role:               role,
	}
}

func banningUser(row sqlcgen.GetUserAdminDetailRow) *model.User {
	if row.BanningUserID == nil {
		return nil
	}

	return &model.User{
		ID:          *row.BanningUserID,
		Username:    row.BanningUsername,
		DisplayName: row.BanningDisplayName,
		AvatarURL:   row.BanningAvatarUrl,
		Role:        row.BanningRole,
		CreatedAt:   row.BanningCreatedAt.Time.UTC().Format(time.RFC3339),
		BannedAt:    nullTimeToStringPtr(row.BanningBannedAt),
		BanReason:   row.BanningBanReason,
		LockedAt:    nullTimeToStringPtr(row.BanningLockedAt),
		LockReason:  row.BanningLockReason,
	}
}

func (r *userDAO) Create(ctx context.Context, s spec.NewUser, tx ...*sql.Tx) (*model.User, error) {
	created, err := genQueries(r.db, tx).CreateUser(ctx, sqlcgen.CreateUserParams{
		Username:      s.Username,
		Email:         s.Email,
		PasswordHash:  s.PasswordHash,
		DisplayName:   s.DisplayName,
		AvatarUrl:     s.AvatarURL,
		EmailVerified: s.EmailVerified,
	})
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	user, err := toUserModel(userJoinRow(created))
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userDAO) SetEmail(ctx context.Context, s spec.UserEmailUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetUserEmail(ctx, sqlcgen.SetUserEmailParams{
		Email: s.Email,
		ID:    s.UserID,
	})
	if err != nil {
		return fmt.Errorf("set email: %w", err)
	}

	return nil
}

func (r *userDAO) SetDisplayName(ctx context.Context, s spec.UserDisplayNameUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetUserDisplayName(ctx, sqlcgen.SetUserDisplayNameParams{
		DisplayName: s.DisplayName,
		ID:          s.UserID,
	})
	if err != nil {
		return fmt.Errorf("set display name: %w", err)
	}

	return nil
}

func (r *userDAO) SetDisplayNameLocked(ctx context.Context, s spec.UserDisplayNameLockUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetUserDisplayNameLocked(ctx, sqlcgen.SetUserDisplayNameLockedParams{
		DisplayNameLocked: s.Locked,
		ID:                s.UserID,
	})
	if err != nil {
		return fmt.Errorf("set display name locked: %w", err)
	}

	return nil
}

func (r *userDAO) MarkEmailVerified(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkUserEmailVerified(ctx, userID); err != nil {
		return fmt.Errorf("mark email verified: %w", err)
	}

	return nil
}

func (r *userDAO) MarkEmailUnverified(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkUserEmailUnverified(ctx, userID); err != nil {
		return fmt.Errorf("mark email unverified: %w", err)
	}

	return nil
}

func (r *userDAO) EmailInUse(ctx context.Context, s spec.UserEmailFilter, tx ...*sql.Tx) (bool, error) {
	exists, err := genQueries(r.db, tx).UserEmailInUse(ctx, sqlcgen.UserEmailInUseParams{
		Lower: s.Email,
		ID:    s.ExcludeUserID,
	})
	if err != nil {
		return false, fmt.Errorf("check email in use: %w", err)
	}

	return exists, nil
}

func (r *userDAO) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.User, error) {
	row, err := genQueries(r.db, tx).GetUserByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	user, err := toUserModel(row)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userDAO) GetByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).GetUsersByIDs(ctx, joinUUIDs(ids))
	if err != nil {
		return nil, fmt.Errorf("get users by ids: %w", err)
	}

	var users []model.User
	for _, row := range rows {
		user, err := toUserModel(userJoinRow(row))
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *userDAO) GetByUsername(ctx context.Context, username string, tx ...*sql.Tx) (*model.User, error) {
	row, err := genQueries(r.db, tx).GetUserByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}

	user, err := toUserModel(userJoinRow(row))
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userDAO) GetByUsernames(ctx context.Context, usernames []string, tx ...*sql.Tx) ([]model.User, error) {
	if len(usernames) == 0 {
		return nil, nil
	}

	lowered := make([]string, 0, len(usernames))
	for _, username := range usernames {
		lowered = append(lowered, strings.ToLower(username))
	}

	rows, err := genQueries(r.db, tx).GetUsersByUsernames(ctx, strings.Join(lowered, ","))
	if err != nil {
		return nil, fmt.Errorf("get users by usernames: %w", err)
	}

	var users []model.User
	for _, row := range rows {
		user, err := toUserModel(userJoinRow(row))
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *userDAO) ExistsByUsername(ctx context.Context, username string, tx ...*sql.Tx) (bool, error) {
	count, err := genQueries(r.db, tx).CountUsersByUsername(ctx, username)
	if err != nil {
		return false, fmt.Errorf("check username exists: %w", err)
	}

	return count > 0, nil
}

func (r *userDAO) Count(ctx context.Context, tx ...*sql.Tx) (int, error) {
	count, err := genQueries(r.db, tx).CountUsers(ctx)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}

	return int(count), nil
}

func (r *userDAO) GetProfileByUsername(ctx context.Context, s spec.UserProfileLookup, tx ...*sql.Tx) (*model.UserProfile, error) {
	row, err := genQueries(r.db, tx).GetUserProfileByUsername(ctx, sqlcgen.GetUserProfileByUsernameParams{
		ViewerID:    s.Reader.ID,
		HidesMature: s.Reader.HidesMature,
		Languages:   orEmpty(s.Reader.Languages),
		Blocked:     orEmpty(s.ExcludeUserIDs),
		Username:    s.Username,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user profile: %w", err)
	}

	user, err := toUserModel(embeddedUserRow(row.User, row.Role))
	if err != nil {
		return nil, err
	}

	return &model.UserProfile{
		User: user,
		Stats: model.UserStats{
			StoryCount:    int(row.StoryCount),
			SeriesCount:   int(row.SeriesCount),
			BookmarkCount: int(row.BookmarkCount),
			UniverseCount: int(row.UniverseCount),
			FollowerCount: int(row.FollowerCount),
		},
	}, nil
}

func (r *userDAO) GetAdminDetail(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.UserAdminDetail, error) {
	row, err := genQueries(r.db, tx).GetUserAdminDetail(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user admin detail: %w", err)
	}

	user, err := toUserModel(embeddedUserRow(row.User, row.Role))
	if err != nil {
		return nil, err
	}

	return &model.UserAdminDetail{
		User:         user,
		BannedByUser: banningUser(row),
	}, nil
}

func (r *userDAO) UpdateProfile(ctx context.Context, s spec.UserProfileUpdate, tx ...*sql.Tx) error {
	req := s.Profile
	if req.StoryLanguages == nil {
		req.StoryLanguages = []string{}
	}

	fediverse := ""
	if req.SocialFediverse != nil {
		fediverse = *req.SocialFediverse
	}

	err := genQueries(r.db, tx).UpdateUserProfile(ctx, sqlcgen.UpdateUserProfileParams{
		DisplayName:        req.DisplayName,
		Bio:                req.Bio,
		BannerPosition:     float32(req.BannerPosition),
		PronounSubject:     req.PronounSubject,
		PronounPossessive:  req.PronounPossessive,
		SocialTwitter:      req.SocialTwitter,
		SocialDiscord:      req.SocialDiscord,
		SocialTumblr:       req.SocialTumblr,
		SocialGithub:       req.SocialGithub,
		SocialBluesky:      req.SocialBluesky,
		SocialFediverse:    fediverse,
		Website:            req.Website,
		EmailPublic:        req.EmailPublic,
		EmailNotifications: req.EmailNotifications,
		DefaultProfileTab:  req.DefaultProfileTab,
		DmsFrom:            req.DMsFrom,
		Gender:             req.Gender,
		HideMature:         req.HideMature,
		Dob:                req.DOB,
		DobPublic:          req.DOBPublic,
		AllowKudos:         req.AllowKudos,
		NotificationPopups: req.NotificationPopups,
		DefaultLanguage:    req.DefaultLanguage,
		StoryLanguages:     req.StoryLanguages,
		ID:                 s.UserID,
	})
	if err != nil {
		return fmt.Errorf("update profile: %w", err)
	}

	return nil
}

func (r *userDAO) UpdateAvatarURL(ctx context.Context, s spec.UserAvatarUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpdateUserAvatarURL(ctx, sqlcgen.UpdateUserAvatarURLParams{
		AvatarUrl: s.AvatarURL,
		ID:        s.UserID,
	})
	if err != nil {
		return fmt.Errorf("update avatar url: %w", err)
	}

	return nil
}

func (r *userDAO) UpdateBannerURL(ctx context.Context, s spec.UserBannerUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpdateUserBannerURL(ctx, sqlcgen.UpdateUserBannerURLParams{
		BannerUrl: s.BannerURL,
		ID:        s.UserID,
	})
	if err != nil {
		return fmt.Errorf("update banner url: %w", err)
	}

	return nil
}

func (r *userDAO) UpdateAppearance(ctx context.Context, s spec.UserAppearanceUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpdateUserAppearance(ctx, sqlcgen.UpdateUserAppearanceParams{
		Theme: s.Theme,
		ID:    s.UserID,
	})
	if err != nil {
		return fmt.Errorf("update appearance: %w", err)
	}

	return nil
}

func (r *userDAO) SetSettings(ctx context.Context, s spec.UserSettingsUpdate, tx ...*sql.Tx) error {
	settings, err := json.Marshal(s.Settings)
	if err != nil {
		return fmt.Errorf("encode settings of user %s: %w", s.UserID, err)
	}

	err = genQueries(r.db, tx).SetUserSettings(ctx, sqlcgen.SetUserSettingsParams{UserID: s.UserID, Settings: settings})
	if err != nil {
		return fmt.Errorf("set settings of user %s: %w", s.UserID, err)
	}

	return nil
}

func (r *userDAO) SetPasswordHash(ctx context.Context, s spec.UserPasswordHashUpdate, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetUserPasswordHash(ctx, sqlcgen.SetUserPasswordHashParams{
		PasswordHash: s.PasswordHash,
		ID:           s.UserID,
	})
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	return nil
}

func (r *userDAO) DeleteAccount(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("delete account: %w", err)
	}

	return nil
}

func (r *userDAO) ListAll(ctx context.Context, s spec.UserListFilter, tx ...*sql.Tx) ([]model.User, int, error) {
	queries := genQueries(r.db, tx)

	total, err := queries.CountUsers(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	rows, err := queries.ListUsers(ctx, sqlcgen.ListUsersParams{
		Limit:  int32(s.Limit),
		Offset: int32(s.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}

	var users []model.User
	for _, row := range rows {
		user, err := toUserModel(userJoinRow(row))
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, int(total), nil
}

func (r *userDAO) ListPublic(ctx context.Context, tx ...*sql.Tx) ([]model.User, error) {
	rows, err := genQueries(r.db, tx).ListPublicUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list public users: %w", err)
	}

	var users []model.User
	for _, row := range rows {
		user, err := toUserModel(userJoinRow(row))
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *userDAO) BanUser(ctx context.Context, s spec.UserBan, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).BanUser(ctx, sqlcgen.BanUserParams{
		BannedBy:  &s.BannedBy,
		BanReason: s.Reason,
		ID:        s.UserID,
	})
	if err != nil {
		return fmt.Errorf("ban user: %w", err)
	}

	return nil
}

func (r *userDAO) UnbanUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).UnbanUser(ctx, userID); err != nil {
		return fmt.Errorf("unban user: %w", err)
	}

	return nil
}

func (r *userDAO) LockUser(ctx context.Context, s spec.UserLock, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).LockUser(ctx, sqlcgen.LockUserParams{
		LockedBy:   &s.LockedBy,
		LockReason: s.Reason,
		ID:         s.UserID,
	})
	if err != nil {
		return fmt.Errorf("lock user: %w", err)
	}

	return nil
}

func (r *userDAO) UnlockUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).UnlockUser(ctx, userID); err != nil {
		return fmt.Errorf("unlock user: %w", err)
	}

	return nil
}

func (r *userDAO) IsLocked(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) (bool, error) {
	lockedAt, err := genQueries(r.db, tx).GetUserLockedAt(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check lock: %w", err)
	}

	return lockedAt.Valid, nil
}
