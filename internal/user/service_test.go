package user

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/password"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func hashFor(t *testing.T, plaintext string) string {
	t.Helper()
	h, err := password.Current().Hash(t.Context(), plaintext)
	require.NoError(t, err)
	return h
}

func staleHashFor(t *testing.T, plaintext string) string {
	t.Helper()
	h, err := password.Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1, KeyLength: 32}.Hash(t.Context(), plaintext)
	require.NoError(t, err)
	return h
}

func assertCurrentHashOf(t *testing.T, encoded, plaintext string) {
	t.Helper()
	matches, err := password.Verify(t.Context(), encoded, plaintext)
	require.NoError(t, err)
	assert.True(t, matches)
	stale, err := password.Current().NeedsRehash(encoded)
	require.NoError(t, err)
	assert.False(t, stale)
}

func newTestService(t *testing.T) (
	*service,
	*repository.MockUserRepository,
	*repository.MockRoleRepository,
	*settings.MockService,
) {
	userRepo := repository.NewMockUserRepository(t)
	roleRepo := repository.NewMockRoleRepository(t)
	settingsSvc := settings.NewMockService(t)
	svc := NewService(userRepo, roleRepo, settingsSvc).(*service)
	return svc, userRepo, roleRepo, settingsSvc
}

func TestIDByUsername_FindsTheMemberOrSaysNotFound(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	member := uuid.New()
	userRepo.EXPECT().GetByUsername(mock.Anything, "marginalia").Return(&model.User{ID: member, Username: "marginalia"}, nil)
	userRepo.EXPECT().GetByUsername(mock.Anything, "nobody").Return(nil, nil)

	// when
	found, foundErr := svc.IDByUsername(context.Background(), "marginalia")
	_, missingErr := svc.IDByUsername(context.Background(), "nobody")

	// then
	require.NoError(t, foundErr)
	assert.Equal(t, member, found)
	assert.ErrorIs(t, missingErr, ErrUserNotFound)
}

func TestNewAccountSpec_FirstUserCarriesSuperAdmin(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().Count(mock.Anything).Return(0, nil)

	// when
	spec, err := svc.NewAccountSpec(context.Background(), "alice", "alice@example.com", "pw", "Alice")

	// then
	require.NoError(t, err)
	assert.Equal(t, role.RoleSuperAdmin, spec.Role)
	assert.True(t, spec.User.EmailVerified, "the site's first admin must be able to save settings before email works")
	assert.Equal(t, "alice", spec.User.Username)
	assert.Equal(t, "alice@example.com", spec.User.Email)
	assert.Equal(t, "Alice", spec.User.DisplayName)
	assertCurrentHashOf(t, spec.User.PasswordHash, "pw")
}

func TestNewAccountSpec_DefaultsDisplayNameToUsername(t *testing.T) {
	// given
	svc, userRepo, _, settingsSvc := newTestService(t)
	userRepo.EXPECT().Count(mock.Anything).Return(3, nil)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMinPasswordLength).Return(1)

	// when
	spec, err := svc.NewAccountSpec(context.Background(), "alice", "alice@example.com", "pw", "   ")

	// then
	require.NoError(t, err)
	assert.Equal(t, "alice", spec.User.DisplayName)
}

func TestNewAccountSpec_SubsequentUserCarriesNoRole(t *testing.T) {
	// given
	svc, userRepo, _, settingsSvc := newTestService(t)
	userRepo.EXPECT().Count(mock.Anything).Return(5, nil)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMinPasswordLength).Return(1)

	// when
	spec, err := svc.NewAccountSpec(context.Background(), "bob", "bob@example.com", "pw", "Bob")

	// then
	require.NoError(t, err)
	assert.Empty(t, spec.Role)
	assert.False(t, spec.User.EmailVerified)
	assert.Equal(t, "bob", spec.User.Username)
}

func TestNewAccountSpec_CountErrorBubbles(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().Count(mock.Anything).Return(0, errors.New("db down"))

	// when
	_, err := svc.NewAccountSpec(context.Background(), "alice", "alice@example.com", "pw", "Alice")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "count users")
}

func TestNewAccountSpec_PasswordErrorBubbles(t *testing.T) {
	// given
	svc, userRepo, _, settingsSvc := newTestService(t)
	userRepo.EXPECT().Count(mock.Anything).Return(5, nil)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMinPasswordLength).Return(8)

	// when
	_, err := svc.NewAccountSpec(context.Background(), "alice", "alice@example.com", "short", "Alice")

	// then
	require.ErrorIs(t, err, ErrPasswordTooShort)
}

func TestNewAccountSpec_FirstUserPasswordStillHasAMaximum(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().Count(mock.Anything).Return(0, nil)

	// when
	_, err := svc.NewAccountSpec(context.Background(), "admin", "admin@example.com", strings.Repeat("a", MaxPasswordBytes+1), "Admin")

	// then
	require.ErrorIs(t, err, ErrPasswordTooLong)
}

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     error
	}{
		{name: "a password at the minimum is hashed", password: "eightchr"},
		{name: "a password under the minimum is too short", password: "seven77", want: ErrPasswordTooShort},
		{name: "the minimum counts characters, not bytes", password: "ぱすわーどです！", want: nil},
		{name: "seven multi-byte characters are still too short", password: "ぱすわーどで", want: ErrPasswordTooShort},
		{name: "more than bcrypt's 72 bytes is hashed in full", password: strings.Repeat("a", 100)},
		{name: "exactly the maximum is hashed", password: strings.Repeat("a", MaxPasswordBytes)},
		{name: "over the maximum is refused", password: strings.Repeat("a", MaxPasswordBytes+1), want: ErrPasswordTooLong},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, _, _, settingsSvc := newTestService(t)
			settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMinPasswordLength).Return(8)

			// when
			hash, err := svc.HashPassword(context.Background(), tc.password)

			// then
			if tc.want != nil {
				require.ErrorIs(t, err, tc.want)
				assert.Empty(t, hash)
				return
			}

			require.NoError(t, err)
			assertCurrentHashOf(t, hash, tc.password)
		})
	}
}

func TestCheckPassword(t *testing.T) {
	tests := []struct {
		name      string
		plaintext string
		want      error
	}{
		{name: "the right password passes", plaintext: "pw"},
		{name: "a wrong password is incorrect", plaintext: "nope", want: ErrIncorrectPassword},
		{name: "an empty password is incorrect", plaintext: "", want: ErrIncorrectPassword},
	}

	stored := hashFor(t, "pw")

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, userRepo, _, _ := newTestService(t)
			userID := uuid.New()
			loaded := &model.User{ID: userID, PasswordHash: stored}
			userRepo.EXPECT().GetByID(mock.Anything, userID).Return(loaded, nil)

			// when
			got, err := svc.CheckPassword(context.Background(), userID, tc.plaintext)

			// then
			if tc.want == nil {
				require.NoError(t, err)
				assert.Same(t, loaded, got)
				return
			}
			require.ErrorIs(t, err, tc.want)
			assert.Nil(t, got)
		})
	}
}

func TestCheckPassword_ACorruptStoredHashIsAnErrorNotAMismatch(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	userRepo.EXPECT().GetByID(mock.Anything, userID).Return(&model.User{ID: userID, PasswordHash: "$2a$12$not-argon"}, nil)

	// when
	_, err := svc.CheckPassword(context.Background(), userID, "pw")

	// then
	require.ErrorIs(t, err, password.ErrMalformedHash)
	assert.NotErrorIs(t, err, ErrIncorrectPassword)
}

func TestCheckPassword_AnUnknownUserIsNotFound(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	userRepo.EXPECT().GetByID(mock.Anything, userID).Return(nil, nil)

	// when
	_, err := svc.CheckPassword(context.Background(), userID, "pw")

	// then
	require.ErrorIs(t, err, ErrUserNotFound)
}

func TestListStaff_OK_FiltersBannedAndSorts(t *testing.T) {
	// given
	svc, userRepo, roleRepo, _ := newTestService(t)
	ids := []uuid.UUID{uuid.New(), uuid.New(), uuid.New(), uuid.New()}
	roleRepo.EXPECT().GetUsersByRoles(mock.Anything, []role.Role{role.RoleSuperAdmin, role.RoleAdmin}).Return(ids, nil)
	userRepo.EXPECT().GetByIDs(mock.Anything, ids).Return([]model.User{
		{ID: ids[0], Username: "bob", DisplayName: "Bob", Role: string(role.RoleAdmin)},
		{ID: ids[1], Username: "zelda", DisplayName: "Zelda", Role: string(role.RoleSuperAdmin)},
		{ID: ids[2], Username: "anna", DisplayName: "Anna", Role: string(role.RoleSuperAdmin)},
		{ID: ids[3], Username: "evil", DisplayName: "Evil", Role: string(role.RoleAdmin), BannedAt: new("2026-01-01")},
	}, nil)

	// when
	staff, err := svc.ListStaff(context.Background())

	// then
	require.NoError(t, err)
	require.Len(t, staff, 3)
	assert.Equal(t, "Anna", staff[0].DisplayName)
	assert.Equal(t, "Zelda", staff[1].DisplayName)
	assert.Equal(t, "Bob", staff[2].DisplayName)
}

func TestListStaff_NoStaff(t *testing.T) {
	// given
	svc, _, roleRepo, _ := newTestService(t)
	roleRepo.EXPECT().GetUsersByRoles(mock.Anything, []role.Role{role.RoleSuperAdmin, role.RoleAdmin}).Return(nil, nil)

	// when
	staff, err := svc.ListStaff(context.Background())

	// then
	require.NoError(t, err)
	assert.Empty(t, staff)
}

func TestListStaff_RoleRepoError(t *testing.T) {
	// given
	svc, _, roleRepo, _ := newTestService(t)
	roleRepo.EXPECT().GetUsersByRoles(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	// when
	_, err := svc.ListStaff(context.Background())

	// then
	require.Error(t, err)
}

func TestListStaff_UserRepoError(t *testing.T) {
	// given
	svc, userRepo, roleRepo, _ := newTestService(t)
	ids := []uuid.UUID{uuid.New()}
	roleRepo.EXPECT().GetUsersByRoles(mock.Anything, mock.Anything).Return(ids, nil)
	userRepo.EXPECT().GetByIDs(mock.Anything, ids).Return(nil, errors.New("boom"))

	// when
	_, err := svc.ListStaff(context.Background())

	// then
	require.Error(t, err)
}

func TestGetByID_OK(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	found := &model.User{ID: userID, Username: "alice", DisplayName: "Alice"}
	userRepo.EXPECT().GetByID(mock.Anything, userID).Return(found, nil)

	// when
	got, err := svc.GetByID(context.Background(), userID)

	// then
	require.NoError(t, err)
	assert.Equal(t, userID, got.ID)
	assert.Equal(t, "alice", got.Username)
}

func TestGetByID_NotFound(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	userRepo.EXPECT().GetByID(mock.Anything, userID).Return(nil, nil)

	// when
	_, err := svc.GetByID(context.Background(), userID)

	// then
	require.ErrorIs(t, err, ErrUserNotFound)
}

func TestGetByID_RepoError(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	userRepo.EXPECT().GetByID(mock.Anything, userID).Return(nil, errors.New("boom"))

	// when
	_, err := svc.GetByID(context.Background(), userID)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "get user")
}

func TestValidateCredentials_OK(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	found := &model.User{ID: userID, Username: "alice", DisplayName: "Alice", PasswordHash: hashFor(t, "pw")}
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(found, nil)

	// when
	got, err := svc.ValidateCredentials(context.Background(), "alice", "pw")

	// then
	require.NoError(t, err)
	assert.Equal(t, userID, got.ID)
}

func TestValidateCredentials_UnknownUserReturnsErr(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(nil, nil)

	// when
	_, err := svc.ValidateCredentials(context.Background(), "alice", "wrong")

	// then the caller cannot tell an unknown username from a wrong password
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestValidateCredentials_UnknownUserWithAnOverlongPasswordStillReturnsErr(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(nil, nil)

	// when
	_, err := svc.ValidateCredentials(context.Background(), "alice", strings.Repeat("a", 100))

	// then
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestValidateCredentials_WrongPasswordReturnsErr(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	found := &model.User{ID: uuid.New(), Username: "alice", PasswordHash: hashFor(t, "pw")}
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(found, nil)

	// when
	_, err := svc.ValidateCredentials(context.Background(), "alice", "wrong")

	// then
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestValidateCredentials_RepoError(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(nil, errors.New("boom"))

	// when
	_, err := svc.ValidateCredentials(context.Background(), "alice", "pw")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validate credentials")
}

func TestValidateCredentials_UpgradesAHashMadeWithOlderParameters(t *testing.T) {
	// given a member whose hash predates the current parameters
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	found := &model.User{ID: userID, Username: "alice", PasswordHash: staleHashFor(t, "pw")}
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(found, nil)

	var upgraded spec.UserPasswordHashUpdate
	userRepo.EXPECT().SetPasswordHash(mock.Anything, mock.AnythingOfType("spec.UserPasswordHashUpdate")).
		Run(func(_ context.Context, update spec.UserPasswordHashUpdate, _ ...*sql.Tx) {
			upgraded = update
		}).
		Return(nil)

	// when
	got, err := svc.ValidateCredentials(context.Background(), "alice", "pw")

	// then the sign-in succeeds and the hash is rewritten with the current parameters
	require.NoError(t, err)
	assert.Equal(t, userID, got.ID)
	assert.Equal(t, userID, upgraded.UserID)
	assertCurrentHashOf(t, upgraded.PasswordHash, "pw")
}

func TestValidateCredentials_AFailedUpgradeStillSignsIn(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userID := uuid.New()
	found := &model.User{ID: userID, Username: "alice", PasswordHash: staleHashFor(t, "pw")}
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(found, nil)
	userRepo.EXPECT().SetPasswordHash(mock.Anything, mock.Anything).Return(errors.New("db down"))

	// when
	got, err := svc.ValidateCredentials(context.Background(), "alice", "pw")

	// then the old hash stays valid, so the member is not locked out
	require.NoError(t, err)
	assert.Equal(t, userID, got.ID)
}

func TestValidateCredentials_ACurrentHashIsNotRewritten(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	found := &model.User{ID: uuid.New(), Username: "alice", PasswordHash: hashFor(t, "pw")}
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(found, nil)

	// when
	_, err := svc.ValidateCredentials(context.Background(), "alice", "pw")

	// then
	require.NoError(t, err)
	userRepo.AssertNotCalled(t, "SetPasswordHash", mock.Anything, mock.Anything)
}

func TestValidateCredentials_ACorruptStoredHashIsAnError(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	found := &model.User{ID: uuid.New(), Username: "alice", PasswordHash: "$2a$12$not-argon"}
	userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(found, nil)

	// when
	_, err := svc.ValidateCredentials(context.Background(), "alice", "pw")

	// then it is reported, never passed off as a wrong password
	require.ErrorIs(t, err, password.ErrMalformedHash)
	assert.NotErrorIs(t, err, ErrInvalidCredentials)
}

func TestTimingHash_UsesTheCurrentParameters(t *testing.T) {
	// given
	hash, err := timingHash()
	require.NoError(t, err)

	// when
	stale, err := password.Current().NeedsRehash(hash)

	// then an unknown username costs as much as a wrong password
	require.NoError(t, err)
	assert.False(t, stale)
}

func TestCheckUsernameAvailable_Available(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().ExistsByUsername(mock.Anything, "alice").Return(false, nil)

	// when
	err := svc.CheckUsernameAvailable(context.Background(), "alice")

	// then
	require.NoError(t, err)
}

func TestCheckUsernameAvailable_Taken(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().ExistsByUsername(mock.Anything, "alice").Return(true, nil)

	// when
	err := svc.CheckUsernameAvailable(context.Background(), "alice")

	// then
	require.ErrorIs(t, err, ErrUsernameTaken)
}

func TestCheckUsernameAvailable_RepoError(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	userRepo.EXPECT().ExistsByUsername(mock.Anything, "alice").Return(false, errors.New("boom"))

	// when
	err := svc.CheckUsernameAvailable(context.Background(), "alice")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "check username")
}

func TestSaveSettings_StoresTheChosenSettings(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	me := uuid.New()
	req := dto.UserSettings{ColourScheme: "dark", Font: "lexend", TextSize: "large", ReaderTypeface: "hand", ReaderSize: "huge", ReaderMeasure: "full", ReaderLeading: "airy", ReaderLayout: "scroll", EditorMode: "markdown", ListView: "list"}
	want := model.UserSettings{ColourScheme: "dark", Font: "lexend", TextSize: "large", ReaderTypeface: "hand", ReaderSize: "huge", ReaderMeasure: "full", ReaderLeading: "airy", ReaderLayout: "scroll", EditorMode: "markdown", ListView: "list"}
	userRepo.EXPECT().SetSettings(mock.Anything, spec.UserSettingsUpdate{UserID: me, Settings: want}).Return(nil)

	// when
	err := svc.SaveSettings(context.Background(), me, req)

	// then
	require.NoError(t, err)
}

func TestSaveSettings_StoresOnlyWhatWasChosen(t *testing.T) {
	// given
	svc, userRepo, _, _ := newTestService(t)
	me := uuid.New()
	userRepo.EXPECT().SetSettings(mock.Anything, spec.UserSettingsUpdate{UserID: me, Settings: model.UserSettings{Font: "lexend"}}).Return(nil)

	// when
	err := svc.SaveSettings(context.Background(), me, dto.UserSettings{Font: "lexend"})

	// then the other settings are left as they were
	require.NoError(t, err)
}

func TestSaveSettings_NothingChosenStoresNothing(t *testing.T) {
	// given
	svc, _, _, _ := newTestService(t)

	// when
	err := svc.SaveSettings(context.Background(), uuid.New(), dto.UserSettings{})

	// then nothing is stored, which the strict repository mock enforces
	require.NoError(t, err)
}

func TestSaveSettings_RefusesAnythingElse(t *testing.T) {
	tests := []struct {
		name string
		req  dto.UserSettings
	}{
		{name: "a font the site does not have", req: dto.UserSettings{Font: "papyrus"}},
		{name: "a choice with more around it", req: dto.UserSettings{Font: `lexend","junk":"`}},
		{name: "a text size the site does not have", req: dto.UserSettings{TextSize: "enormous"}},
		{name: "one bad choice among good ones", req: dto.UserSettings{Font: "lexend", ReaderLayout: "spiral"}},
		{name: "a writing mode the editor does not have", req: dto.UserSettings{EditorMode: "html"}},
		{name: "a list view the site does not have", req: dto.UserSettings{ListView: "gallery"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, _, _, _ := newTestService(t)

			// when
			err := svc.SaveSettings(context.Background(), uuid.New(), tt.req)

			// then nothing is stored, which the strict repository mock enforces
			assert.ErrorIs(t, err, ErrInvalidSetting)
		})
	}
}
