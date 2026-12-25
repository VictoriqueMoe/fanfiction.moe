package user

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/password"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
)

var (
	colourSchemes   = []string{"system", "light", "dark"}
	fonts           = []string{"site", "system", "atkinson", "lexend", "opendyslexic", "literata"}
	textSizes       = []string{"small", "medium", "large", "huge"}
	readerTypefaces = []string{"serif", "sans", "hand"}
	readerMeasures  = []string{"narrow", "medium", "wide", "full"}
	readerLeadings  = []string{"compact", "comfortable", "airy"}
	readerLayouts   = []string{"pages", "scroll"}
	editorModes     = []string{"rich", "markdown"}
	listViews       = []string{"cards", "list"}
)

type (
	Service interface {
		NewAccountSpec(ctx context.Context, username, email, plaintext, displayName string) (spec.NewAccount, error)
		HashPassword(ctx context.Context, plaintext string) (string, error)
		CheckPassword(ctx context.Context, userID uuid.UUID, plaintext string) (*model.User, error)
		GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
		IDByUsername(ctx context.Context, username string) (uuid.UUID, error)
		SaveSettings(ctx context.Context, userID uuid.UUID, req dto.UserSettings) error
		ListStaff(ctx context.Context) ([]*dto.UserResponse, error)
		ValidateCredentials(ctx context.Context, username, plaintext string) (*dto.UserResponse, error)
		CheckUsernameAvailable(ctx context.Context, username string) error
	}

	service struct {
		repo     repository.UserRepository
		roleRepo repository.RoleRepository
		settings settings.Service
	}
)

const (
	MaxPasswordBytes = 1024
	timingDecoy      = "fanfiction.moe compares every sign-in against an argon2id hash"
)

var (
	timingHash = sync.OnceValues(func() (string, error) {
		hash, err := password.Current().Hash(context.Background(), timingDecoy)
		if err != nil {
			return "", fmt.Errorf("build the timing hash: %w", err)
		}

		return hash, nil
	})
)

func NewService(repo repository.UserRepository, roleRepo repository.RoleRepository, settingsSvc settings.Service) Service {
	return &service{repo: repo, roleRepo: roleRepo, settings: settingsSvc}
}

func (s *service) NewAccountSpec(ctx context.Context, username, email, plaintext, displayName string) (spec.NewAccount, error) {
	count, err := s.repo.Count(ctx)
	if err != nil {
		return spec.NewAccount{}, fmt.Errorf("count users: %w", err)
	}

	displayName = ClampDisplayName(displayName)
	if displayName == "" {
		displayName = username
	}

	if count > 0 {
		if err := s.checkPasswordLength(ctx, plaintext); err != nil {
			return spec.NewAccount{}, err
		}
	}

	hash, err := hashPassword(ctx, plaintext)
	if err != nil {
		return spec.NewAccount{}, err
	}

	account := spec.NewAccount{
		User: spec.NewUser{
			Username:     username,
			Email:        email,
			PasswordHash: hash,
			DisplayName:  displayName,
		},
	}

	if count == 0 {
		account.Role = role.RoleSuperAdmin
		account.User.EmailVerified = true
	}

	return account, nil
}

func (s *service) HashPassword(ctx context.Context, plaintext string) (string, error) {
	if err := s.checkPasswordLength(ctx, plaintext); err != nil {
		return "", err
	}

	return hashPassword(ctx, plaintext)
}

func (s *service) checkPasswordLength(ctx context.Context, plaintext string) error {
	minLength := s.settings.GetInt(ctx, config.SettingMinPasswordLength)
	if utf8.RuneCountInString(plaintext) < minLength {
		return PasswordTooShortError{MinLength: minLength}
	}

	return nil
}

func hashPassword(ctx context.Context, plaintext string) (string, error) {
	if len(plaintext) > MaxPasswordBytes {
		return "", ErrPasswordTooLong
	}

	hash, err := password.Current().Hash(ctx, plaintext)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return hash, nil
}

func (s *service) CheckPassword(ctx context.Context, userID uuid.UUID, plaintext string) (*model.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	matches, err := password.Verify(ctx, user.PasswordHash, plaintext)
	if err != nil {
		return nil, fmt.Errorf("check the password of user %s: %w", userID, err)
	}

	if !matches {
		return nil, ErrIncorrectPassword
	}

	return user, nil
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user.ToResponse(), nil
}

func (s *service) SaveSettings(ctx context.Context, userID uuid.UUID, req dto.UserSettings) error {
	chosen := model.NewUserSettings(req)

	picks := []struct {
		value   string
		choices []string
	}{
		{chosen.ColourScheme, colourSchemes},
		{chosen.Font, fonts},
		{chosen.TextSize, textSizes},
		{chosen.ReaderTypeface, readerTypefaces},
		{chosen.ReaderSize, textSizes},
		{chosen.ReaderMeasure, readerMeasures},
		{chosen.ReaderLeading, readerLeadings},
		{chosen.ReaderLayout, readerLayouts},
		{chosen.EditorMode, editorModes},
		{chosen.ListView, listViews},
	}
	for _, pick := range picks {
		if pick.value != "" && !slices.Contains(pick.choices, pick.value) {
			return ErrInvalidSetting
		}
	}

	if chosen == (model.UserSettings{}) {
		return nil
	}

	return s.repo.SetSettings(ctx, spec.UserSettingsUpdate{UserID: userID, Settings: chosen})
}

func (s *service) ListStaff(ctx context.Context) ([]*dto.UserResponse, error) {
	ids, err := s.roleRepo.GetUsersByRoles(ctx, []role.Role{role.RoleSuperAdmin, role.RoleAdmin})
	if err != nil {
		return nil, fmt.Errorf("get staff ids: %w", err)
	}
	if len(ids) == 0 {
		return []*dto.UserResponse{}, nil
	}

	users, err := s.repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("get staff users: %w", err)
	}

	staff := make([]*dto.UserResponse, 0, len(users))
	for _, member := range users {
		if member.BannedAt != nil {
			continue
		}
		staff = append(staff, member.ToPublicResponse())
	}

	slices.SortFunc(staff, func(a, b *dto.UserResponse) int {
		if a.Role != b.Role {
			if a.Role == role.RoleSuperAdmin {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName))
	})
	return staff, nil
}

func (s *service) IDByUsername(ctx context.Context, username string) (uuid.UUID, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return uuid.Nil, fmt.Errorf("look up member %q: %w", username, err)
	}
	if user == nil {
		return uuid.Nil, ErrUserNotFound
	}

	return user.ID, nil
}

func (s *service) ValidateCredentials(ctx context.Context, username, plaintext string) (*dto.UserResponse, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("validate credentials: %w", err)
	}
	if user == nil {
		return nil, refuseAfterComparing(ctx, plaintext)
	}

	matches, err := password.Verify(ctx, user.PasswordHash, plaintext)
	if err != nil {
		return nil, fmt.Errorf("check the password of user %s: %w", user.ID, err)
	}
	if !matches {
		return nil, ErrInvalidCredentials
	}

	stale, err := password.Current().NeedsRehash(user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("read the password hash of user %s: %w", user.ID, err)
	}
	if stale {
		s.upgradeHash(ctx, user.ID, plaintext)
	}

	return user.ToResponse(), nil
}

func (s *service) upgradeHash(ctx context.Context, userID uuid.UUID, plaintext string) {
	hash, err := password.Current().Hash(ctx, plaintext)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to rehash a password with the current parameters; the old hash stays valid")
		return
	}

	if err := s.repo.SetPasswordHash(ctx, spec.UserPasswordHashUpdate{UserID: userID, PasswordHash: hash}); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to store an upgraded password hash; the old hash stays valid")
	}
}

func (s *service) CheckUsernameAvailable(ctx context.Context, username string) error {
	exists, err := s.repo.ExistsByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("check username: %w", err)
	}
	if exists {
		return ErrUsernameTaken
	}
	return nil
}

func refuseAfterComparing(ctx context.Context, plaintext string) error {
	hash, err := timingHash()
	if err != nil {
		return err
	}

	if _, err := password.Verify(ctx, hash, plaintext); err != nil {
		return fmt.Errorf("compare against the timing hash: %w", err)
	}

	return ErrInvalidCredentials
}
