package auth

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/auth/engine"
	"fanfiction.moe/internal/authctx"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/token"
	"fanfiction.moe/internal/twofactor"
	"fanfiction.moe/internal/user"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		userSvc      *user.MockService
		settingsSvc  *settings.MockService
		inviteRepo   *repository.MockInviteRepository
		userRepo     *repository.MockUserRepository
		resetRepo    *repository.MockPasswordResetRepository
		verifyRepo   *repository.MockEmailVerificationRepository
		auditRepo    *repository.MockAuditLogRepository
		emailSvc     *email.MockService
		twoFactor    *twofactor.MockService
		engine       *engine.MockEngine
		disconnector *MockDisconnector
	}
)

const (
	testEngine = "session"
)

func newTestService(t *testing.T) (*service, *testMocks) {
	m := &testMocks{
		userSvc:      user.NewMockService(t),
		settingsSvc:  settings.NewMockService(t),
		inviteRepo:   repository.NewMockInviteRepository(t),
		userRepo:     repository.NewMockUserRepository(t),
		resetRepo:    repository.NewMockPasswordResetRepository(t),
		verifyRepo:   repository.NewMockEmailVerificationRepository(t),
		auditRepo:    repository.NewMockAuditLogRepository(t),
		emailSvc:     email.NewMockService(t),
		twoFactor:    twofactor.NewMockService(t),
		engine:       engine.NewMockEngine(t),
		disconnector: NewMockDisconnector(t),
	}
	m.engine.EXPECT().Name().Return(testEngine).Maybe()

	filter := contentfilter.New(slursrule.NewStrict())
	manager := NewManager(NewFactory(m.engine), m.disconnector)
	svc := NewService(m.userSvc, manager, m.settingsSvc, m.inviteRepo, m.userRepo, m.resetRepo, m.verifyRepo, m.auditRepo, m.emailSvc, filter, m.twoFactor).(*service)

	return svc, m
}

func acquireCtx[P interface{ *E }, E any](acquire func(P) fiber.CustomCtx) fiber.CustomCtx {
	return acquire(new(E))
}

func newRequest(t *testing.T) fiber.Ctx {
	t.Helper()

	app := fiber.New()
	c := acquireCtx(app.AcquireCtx)
	t.Cleanup(func() {
		app.ReleaseCtx(c)
	})

	return c
}

func TestAuthenticate(t *testing.T) {
	userID := uuid.New()
	locked := "2026-11-01T10:00:00Z"
	live := &model.User{ID: userID, Username: "victorique", LockedAt: &locked}
	banned := &model.User{ID: userID, BannedAt: &locked}
	errDatabaseDown := errors.New("database down")

	tests := []struct {
		name       string
		presented  string
		found      *model.User
		lookupErr  error
		wantRevoke bool
		revokeErr  error
		want       *model.User
		wantErr    error
	}{
		{name: "a live login answers the whole user", presented: "login-token", found: live, want: live},
		{name: "a request with no credential is not signed in", wantErr: ErrNotSignedIn},
		{name: "a failed lookup is refused with its error", presented: "login-token", lookupErr: errDatabaseDown, wantErr: errDatabaseDown},
		{name: "an unknown or expired login is refused", presented: "login-token", wantErr: ErrLoginExpired},
		{name: "a banned account loses the login and is refused as banned", presented: "login-token", found: banned, wantRevoke: true, wantErr: ErrUserBanned},
		{name: "a failed revoke still refuses the ban", presented: "login-token", found: banned, wantRevoke: true, revokeErr: errDatabaseDown, wantErr: ErrUserBanned},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			c := newRequest(t)
			m.engine.EXPECT().Token(c).Return(tt.presented, nil).Once()
			if tt.presented != "" {
				m.engine.EXPECT().User(mock.Anything, tt.presented).Return(tt.found, tt.lookupErr).Once()
			}
			if tt.wantRevoke {
				m.engine.EXPECT().Revoke(mock.Anything, tt.presented).Return(tt.revokeErr).Once()
			}

			// when
			got, err := svc.Authenticate(c)

			// then
			current, signedIn := CurrentUser(c)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, got)
				assert.False(t, signedIn)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.True(t, signedIn)
			assert.Equal(t, tt.want, current)
			fromContext, ok := authctx.UserID(c.Context())
			assert.True(t, ok)
			assert.Equal(t, userID, fromContext)
		})
	}
}

func TestAuthenticate_AsksTheEngineOncePerRequest(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	live := &model.User{ID: uuid.New()}
	m.engine.EXPECT().Token(c).Return("login-token", nil).Once()
	m.engine.EXPECT().User(mock.Anything, "login-token").Return(live, nil).Once()

	// when
	first, firstErr := svc.Authenticate(c)
	second, secondErr := svc.Authenticate(c)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Same(t, first, second)
}

func TestAuthenticate_ARefusedLoginIsNotLookedUpAgain(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	m.engine.EXPECT().Token(c).Return("login-token", nil).Once()
	m.engine.EXPECT().User(mock.Anything, "login-token").Return(nil, nil).Once()

	// when
	_, firstErr := svc.Authenticate(c)
	_, secondErr := svc.Authenticate(c)

	// then the second ask reuses the first answer
	require.ErrorIs(t, firstErr, ErrLoginExpired)
	require.ErrorIs(t, secondErr, ErrLoginExpired)
}

func TestCurrentUser_IsNobodyBeforeAnyoneAsked(t *testing.T) {
	// when
	got, ok := CurrentUser(newRequest(t))

	// then
	assert.False(t, ok)
	assert.Nil(t, got)
}

func TestLogout(t *testing.T) {
	tests := []struct {
		name           string
		presented      string
		found          *model.User
		wantDisconnect bool
	}{
		{name: "a signed-in member loses the login and their sockets", presented: "login-token", found: &model.User{ID: uuid.New()}, wantDisconnect: true},
		{name: "a login that no longer finds anyone is still revoked", presented: "login-token"},
		{name: "a visitor only has the cookie cleared"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			c := newRequest(t)
			m.engine.EXPECT().Token(c).Return(tt.presented, nil)
			if tt.presented != "" {
				m.engine.EXPECT().User(mock.Anything, tt.presented).Return(tt.found, nil).Once()
				m.engine.EXPECT().Revoke(mock.Anything, tt.presented).Return(nil).Once()
			}
			if tt.wantDisconnect {
				m.disconnector.EXPECT().DisconnectUser(tt.found.ID).Return(1).Once()
			}
			m.engine.EXPECT().Clear(c).Return(nil).Once()

			// when
			err := svc.Logout(c)

			// then
			require.NoError(t, err)
		})
	}
}

func TestLogout_KeepsTheCookieWhenTheLoginCannotBeRevoked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	m.engine.EXPECT().Token(c).Return("login-token", nil)
	m.engine.EXPECT().User(mock.Anything, "login-token").Return(&model.User{ID: uuid.New()}, nil)
	m.engine.EXPECT().Revoke(mock.Anything, "login-token").Return(errors.New("database down"))

	// when
	err := svc.Logout(c)

	// then the strict mocks see no cookie cleared and no socket closed
	require.Error(t, err)
}

func TestLogoutEverywhere_RevokesEveryLoginAndClosesTheSockets(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.engine.EXPECT().RevokeAll(mock.Anything, userID).Return(nil)
	m.disconnector.EXPECT().DisconnectUser(userID).Return(2)

	// when
	err := svc.LogoutEverywhere(context.Background(), userID)

	// then
	require.NoError(t, err)
}

func TestLogoutEverywhere_LeavesTheSocketsOpenWhenTheLoginsWereNotRevoked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	errDatabaseDown := errors.New("database down")
	m.engine.EXPECT().RevokeAll(mock.Anything, userID).Return(errDatabaseDown)

	// when
	err := svc.LogoutEverywhere(context.Background(), userID)

	// then
	require.ErrorIs(t, err, errDatabaseDown)
}

func TestConfirmTwoFactorEnrolment_KeepsThisLoginAndClosesTheSockets(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	userID := uuid.New()
	recovery := &dto.TwoFactorRecoveryCodesResponse{RecoveryCodes: []string{"code"}}
	m.engine.EXPECT().Token(c).Return("login-token", nil)
	m.twoFactor.EXPECT().ConfirmEnrolment(mock.Anything, spec.TwoFactorConfirmation{UserID: userID, Code: "081804", KeepToken: "login-token"}).Return(recovery, nil)
	m.disconnector.EXPECT().DisconnectUser(userID).Return(1)

	// when
	got, err := svc.ConfirmTwoFactorEnrolment(c, spec.TwoFactorConfirmation{UserID: userID, Code: "081804"})

	// then
	require.NoError(t, err)
	assert.Equal(t, recovery, got)
}

func TestConfirmTwoFactorEnrolment_TurnedOnWithoutAnAuditStillClosesTheSockets(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	userID := uuid.New()
	recovery := &dto.TwoFactorRecoveryCodesResponse{RecoveryCodes: []string{"code"}}
	m.engine.EXPECT().Token(c).Return("login-token", nil)
	m.twoFactor.EXPECT().ConfirmEnrolment(mock.Anything, mock.Anything).Return(recovery, twofactor.ErrNotAudited)
	m.disconnector.EXPECT().DisconnectUser(userID).Return(1)

	// when
	got, err := svc.ConfirmTwoFactorEnrolment(c, spec.TwoFactorConfirmation{UserID: userID, Code: "081804"})

	// then
	require.ErrorIs(t, err, twofactor.ErrNotAudited)
	assert.Equal(t, recovery, got)
}

func TestConfirmTwoFactorEnrolment_AWrongCodeLeavesTheSocketsOpen(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	m.engine.EXPECT().Token(c).Return("login-token", nil)
	m.twoFactor.EXPECT().ConfirmEnrolment(mock.Anything, mock.Anything).Return(nil, twofactor.ErrInvalidCode)

	// when
	got, err := svc.ConfirmTwoFactorEnrolment(c, spec.TwoFactorConfirmation{UserID: uuid.New(), Code: "000000"})

	// then the strict disconnector sees no call
	require.ErrorIs(t, err, twofactor.ErrInvalidCode)
	assert.Nil(t, got)
}

func expectGranted(m *testMocks, userID uuid.UUID, remember bool) {
	m.engine.EXPECT().Grant(mock.Anything, spec.LoginGrant{UserID: userID, Remember: remember}).Return(nil).Once()
}

func validRegisterRequest() dto.RegisterRequest {
	return dto.RegisterRequest{
		Username:    "alice",
		Password:    "password123",
		Email:       "alice@example.com",
		DisplayName: "Alice",
	}
}

func accountSpec(username, address, displayName string) spec.NewAccount {
	return spec.NewAccount{
		User: spec.NewUser{
			Username:     username,
			Email:        address,
			PasswordHash: "already-hashed",
			DisplayName:  displayName,
		},
	}
}

func matchesRegistration(account spec.NewAccount, inviteCode string) any {
	return mock.MatchedBy(func(registration spec.NewRegistration) bool {
		return registration.Account == account &&
			registration.InviteCode == inviteCode &&
			registration.VerificationHash != "" &&
			!registration.VerificationExpiresAt.IsZero()
	})
}

func expectAccountBuilt(m *testMocks, req dto.RegisterRequest, displayName string) spec.NewAccount {
	account := accountSpec(req.Username, "alice@example.com", displayName)
	m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "alice@example.com", ExcludeUserID: uuid.Nil}).Return(false, nil)
	m.userSvc.EXPECT().CheckUsernameAvailable(mock.Anything, req.Username).Return(nil)
	m.userSvc.EXPECT().NewAccountSpec(mock.Anything, req.Username, "alice@example.com", req.Password, displayName).Return(account, nil)

	return account
}

func expectSiteSettings(m *testMocks) {
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("http://localhost:4330")
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
}

func expectSiteEmailSent(m *testMocks, to string) {
	expectSiteSettings(m)
	m.emailSvc.EXPECT().Send(mock.Anything, to, mock.Anything, mock.Anything).Return(nil)
}

func expectVerificationSent(m *testMocks, userID uuid.UUID, address string) {
	m.verifyRepo.EXPECT().Issue(mock.Anything, mock.MatchedBy(func(verification spec.NewEmailVerification) bool {
		return verification.UserID == userID && verification.TokenHash != "" && verification.PendingEmail == "" && !verification.ExpiresAt.IsZero()
	})).Return(nil)
	expectSiteEmailSent(m, address)
}

func expectEmailReplaced(m *testMocks, userID uuid.UUID, previousEmail string) {
	m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "new@example.com", ExcludeUserID: userID}).Return(false, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, userID).Return(&model.User{ID: userID, Email: previousEmail}, nil)
	m.userRepo.EXPECT().SetEmail(mock.Anything, spec.UserEmailUpdate{UserID: userID, Email: "new@example.com"}).Return(nil)
	expectVerificationSent(m, userID, "new@example.com")
}

func expectPreviousAddressAlerted(m *testMocks) {
	m.emailSvc.EXPECT().Enabled(mock.Anything).Return(true)
	m.emailSvc.EXPECT().Send(mock.Anything, "old@example.com", mock.Anything, mock.Anything).Return(nil)
}

func expectValidCredentials(m *testMocks, req dto.LoginRequest) uuid.UUID {
	userID := uuid.New()
	m.userSvc.EXPECT().ValidateCredentials(mock.Anything, req.Username, req.Password).Return(&dto.UserResponse{ID: userID, Username: req.Username}, nil)

	return userID
}

func expectLoginAllowed(m *testMocks, req dto.LoginRequest) uuid.UUID {
	userID := expectValidCredentials(m, req)
	m.twoFactor.EXPECT().Challenge(mock.Anything, spec.TwoFactorPending{UserID: userID, Remember: req.Remember}).Return("", nil)

	return userID
}

func expectLiveResetToken(m *testMocks) uuid.UUID {
	userID := uuid.New()
	m.resetRepo.EXPECT().GetByTokenHash(mock.Anything, token.Hash("sometoken")).Return(&model.PasswordResetToken{UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}, nil)

	return userID
}

func expectLiveVerificationToken(m *testMocks, pending string) uuid.UUID {
	userID := uuid.New()
	m.verifyRepo.EXPECT().GetByTokenHash(mock.Anything, token.Hash("sometoken")).Return(&model.EmailVerificationToken{UserID: userID, PendingEmail: pending, CurrentEmail: "old@example.com", ExpiresAt: time.Now().Add(time.Hour)}, nil)

	return userID
}

func TestForgotPassword_Rejections(t *testing.T) {
	cases := []struct {
		name     string
		enabled  bool
		username string
		found    *model.User
		want     error
	}{
		{name: "email disabled", enabled: false, username: "alice", want: ErrEmailDisabled},
		{name: "user not found", enabled: true, username: "ghost", found: nil, want: nil},
		{name: "no email set", enabled: true, username: "alice", found: &model.User{ID: uuid.New(), Email: ""}, want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			m.emailSvc.EXPECT().Enabled(mock.Anything).Return(tc.enabled)

			if tc.enabled {
				m.userRepo.EXPECT().GetByUsername(mock.Anything, tc.username).Return(tc.found, nil)
			}

			// when
			err := svc.ForgotPassword(context.Background(), tc.username)

			// then nothing is sent, and an unknown account answers the same as a known one so nobody can learn which usernames exist
			if tc.want == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tc.want)
			}
			m.resetRepo.AssertNotCalled(t, "Issue", mock.Anything, mock.Anything)
		})
	}
}

func TestForgotPassword_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.emailSvc.EXPECT().Enabled(mock.Anything).Return(true)
	m.userRepo.EXPECT().GetByUsername(mock.Anything, "alice").Return(&model.User{ID: userID, Email: "alice@example.com"}, nil)

	var issued spec.NewPasswordReset
	m.resetRepo.EXPECT().Issue(mock.Anything, mock.AnythingOfType("spec.NewPasswordReset")).
		Run(func(_ context.Context, reset spec.NewPasswordReset, _ ...*sql.Tx) {
			issued = reset
		}).
		Return(nil)
	expectSiteSettings(m)

	var sent string
	m.emailSvc.EXPECT().Send(mock.Anything, "alice@example.com", mock.Anything, mock.Anything).
		Run(func(_ context.Context, _ string, _ string, body string) {
			sent = body
		}).
		Return(nil)

	// when
	err := svc.ForgotPassword(context.Background(), "alice")

	// then the token travels in the fragment, so it never reaches a proxy or access log
	require.NoError(t, err)
	assert.Equal(t, userID, issued.UserID)
	assert.False(t, issued.ExpiresAt.IsZero())
	assert.Contains(t, sent, "http://localhost:4330/reset-password#token=")
	assert.NotContains(t, sent, "reset-password?token=")
}

func TestResetPassword_Rejections(t *testing.T) {
	cases := []struct {
		name   string
		token  string
		lookup bool
		found  *model.PasswordResetToken
	}{
		{name: "empty token", token: ""},
		{name: "unknown token", token: "sometoken", lookup: true, found: nil},
		{name: "expired token", token: "sometoken", lookup: true, found: &model.PasswordResetToken{UserID: uuid.New(), ExpiresAt: time.Now().Add(-time.Hour)}},
		{name: "already used token", token: "sometoken", lookup: true, found: &model.PasswordResetToken{UserID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), UsedAt: new(time.Now().Add(-time.Minute))}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)

			if tc.lookup {
				m.resetRepo.EXPECT().GetByTokenHash(mock.Anything, token.Hash(tc.token)).Return(tc.found, nil)
			}

			// when
			err := svc.ResetPassword(context.Background(), tc.token, "newpassword123")

			// then
			require.ErrorIs(t, err, ErrInvalidResetToken)
			m.userSvc.AssertNotCalled(t, "HashPassword", mock.Anything, mock.Anything)
			m.userRepo.AssertNotCalled(t, "ResetPassword", mock.Anything, mock.Anything)
		})
	}
}

func TestResetPassword_PasswordRejections(t *testing.T) {
	cases := []struct {
		name string
		want error
	}{
		{name: "too short", want: user.ErrPasswordTooShort},
		{name: "over 72 bytes", want: user.ErrPasswordTooLong},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			expectLiveResetToken(m)
			m.userSvc.EXPECT().HashPassword(mock.Anything, "candidate").Return("", tc.want)

			// when
			err := svc.ResetPassword(context.Background(), "sometoken", "candidate")

			// then
			require.ErrorIs(t, err, tc.want)
			m.userRepo.AssertNotCalled(t, "ResetPassword", mock.Anything, mock.Anything)
		})
	}
}

func TestResetPassword_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := expectLiveResetToken(m)
	m.userSvc.EXPECT().HashPassword(mock.Anything, "newpassword123").Return("new-hash", nil)
	m.userRepo.EXPECT().ResetPassword(mock.Anything, spec.PasswordUpdate{UserID: userID, PasswordHash: "new-hash", TokenHash: token.Hash("sometoken")}).Return(nil)
	m.disconnector.EXPECT().DisconnectUser(userID).Return(1)

	// when
	err := svc.ResetPassword(context.Background(), "sometoken", "newpassword123")

	// then every session was revoked with the password change, so their live sockets close too
	require.NoError(t, err)
}

func TestResetPassword_RepositoryErrorBubbles(t *testing.T) {
	// given
	svc, m := newTestService(t)
	expectLiveResetToken(m)
	m.userSvc.EXPECT().HashPassword(mock.Anything, "newpassword123").Return("new-hash", nil)
	m.userRepo.EXPECT().ResetPassword(mock.Anything, mock.Anything).Return(errors.New("mark reset token used: boom"))

	// when
	err := svc.ResetPassword(context.Background(), "sometoken", "newpassword123")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mark reset token used")
}

func TestRegister_RegistrationGate(t *testing.T) {
	dbDown := errors.New("db down")

	cases := []struct {
		name       string
		regType    string
		inviteCode string
		invite     *model.Invite
		lookupErr  error
		want       error
		wantMsg    string
	}{
		{name: "closed registration is rejected", regType: "closed", want: ErrRegistrationDisabled},
		{name: "invite required but missing", regType: "invite", want: ErrInviteRequired},
		{name: "invite lookup error", regType: "invite", inviteCode: "code123", lookupErr: dbDown, want: dbDown, wantMsg: "check invite"},
		{name: "invite not found", regType: "invite", inviteCode: "code123", invite: nil, want: ErrInvalidInvite},
		{name: "invite already used", regType: "invite", inviteCode: "code123", invite: &model.Invite{Code: "code123", UsedBy: new(uuid.New())}, want: ErrInvalidInvite},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			req := validRegisterRequest()
			req.InviteCode = tc.inviteCode
			m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return(tc.regType)

			if tc.inviteCode != "" {
				m.inviteRepo.EXPECT().GetByCode(mock.Anything, tc.inviteCode).Return(tc.invite, tc.lookupErr)
			}

			// when
			resp, err := svc.Register(newRequest(t), req)

			// then
			require.ErrorIs(t, err, tc.want)
			assert.ErrorContains(t, err, tc.wantMsg)
			assert.Nil(t, resp)
		})
	}
}

func TestRegister_UsernameRejections(t *testing.T) {
	cases := []struct {
		name     string
		username string
		want     error
	}{
		{name: "too short", username: "ab", want: ErrInvalidUsername},
		{name: "too long", username: "a123456789012345678901234567890", want: ErrInvalidUsername},
		{name: "bad characters", username: "alice!", want: ErrInvalidUsername},
		{name: "spaces", username: "alice bob", want: ErrInvalidUsername},
		{name: "the site's own name", username: "fanfictionmoe", want: user.ErrUsernameTaken},
		{name: "the site's name inside another", username: "Official_Fanfiction-Moe", want: user.ErrUsernameTaken},
		{name: "a staff title", username: "the_moderator", want: user.ErrUsernameTaken},
		{name: "another staff title", username: "Wrangler99", want: user.ErrUsernameTaken},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return("open")
			req := validRegisterRequest()
			req.Username = tc.username
			if !errors.Is(tc.want, ErrInvalidUsername) {
				m.userRepo.EXPECT().Count(mock.Anything).Return(1, nil)
			}

			// when
			_, err := svc.Register(newRequest(t), req)

			// then
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRegister_ReservedRouteSegment(t *testing.T) {
	cases := []struct {
		name     string
		username string
	}{
		{name: "the stories route", username: "stories"},
		{name: "the browse route", username: "browse"},
		{name: "the profile prefix", username: "user"},
		{name: "a static mount", username: "uploads"},
		{name: "a hyphenated route", username: "content-policy"},
		{name: "casing does not get past the guard", username: "STORIES"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given a site route segment offered as a username
			svc, m := newTestService(t)
			m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return("open")
			m.userRepo.EXPECT().Count(mock.Anything).Return(1, nil)
			req := validRegisterRequest()
			req.Username = tc.username

			// when the account is registered
			_, err := svc.Register(newRequest(t), req)

			// then it is refused, so a profile path can never shadow a site route
			require.ErrorIs(t, err, ErrReservedUsername)
		})
	}
}

func TestRegister_Rejections(t *testing.T) {
	accountFailure := errors.New("db down")
	inviteFailure := errors.New("mark invite as used: boom")
	emailFilter := spec.UserEmailFilter{Email: "alice@example.com", ExcludeUserID: uuid.Nil}
	noArrange := func(*testMocks, dto.RegisterRequest) {}

	cases := []struct {
		name       string
		regType    string
		inviteCode string
		email      string
		arrange    func(m *testMocks, req dto.RegisterRequest)
		want       error
		wantMsg    string
	}{
		{name: "invalid email", regType: "open", email: "not-an-email", arrange: noArrange, want: ErrInvalidEmail},
		{
			name:    "email taken",
			regType: "open",
			arrange: func(m *testMocks, _ dto.RegisterRequest) {
				m.userRepo.EXPECT().EmailInUse(mock.Anything, emailFilter).Return(true, nil)
			},
			want: ErrEmailTaken,
		},
		{
			name:    "username taken",
			regType: "open",
			arrange: func(m *testMocks, req dto.RegisterRequest) {
				m.userRepo.EXPECT().EmailInUse(mock.Anything, emailFilter).Return(false, nil)
				m.userSvc.EXPECT().CheckUsernameAvailable(mock.Anything, req.Username).Return(user.ErrUsernameTaken)
			},
			want: user.ErrUsernameTaken,
		},
		{
			name:    "password too short",
			regType: "open",
			arrange: func(m *testMocks, req dto.RegisterRequest) {
				m.userRepo.EXPECT().EmailInUse(mock.Anything, emailFilter).Return(false, nil)
				m.userSvc.EXPECT().CheckUsernameAvailable(mock.Anything, req.Username).Return(nil)
				m.userSvc.EXPECT().NewAccountSpec(mock.Anything, req.Username, "alice@example.com", req.Password, req.DisplayName).Return(spec.NewAccount{}, user.ErrPasswordTooShort)
			},
			want: user.ErrPasswordTooShort,
		},
		{
			name:    "create user error",
			regType: "open",
			arrange: func(m *testMocks, req dto.RegisterRequest) {
				m.userRepo.EXPECT().EmailInUse(mock.Anything, emailFilter).Return(false, nil)
				m.userSvc.EXPECT().CheckUsernameAvailable(mock.Anything, req.Username).Return(nil)
				m.userSvc.EXPECT().NewAccountSpec(mock.Anything, req.Username, "alice@example.com", req.Password, req.DisplayName).Return(spec.NewAccount{}, accountFailure)
			},
			want:    accountFailure,
			wantMsg: "create user",
		},
		{
			name:       "invite mark-used failure aborts registration",
			regType:    "invite",
			inviteCode: "code123",
			arrange: func(m *testMocks, req dto.RegisterRequest) {
				m.inviteRepo.EXPECT().GetByCode(mock.Anything, "code123").Return(&model.Invite{Code: "code123"}, nil)
				account := expectAccountBuilt(m, req, req.DisplayName)
				m.userRepo.EXPECT().RegisterAccount(mock.Anything, matchesRegistration(account, "code123")).Return(nil, inviteFailure)
			},
			want:    inviteFailure,
			wantMsg: "mark invite as used",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			req := validRegisterRequest()
			req.InviteCode = tc.inviteCode
			req.Email = cmp.Or(tc.email, req.Email)
			m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return(tc.regType)
			m.userRepo.EXPECT().Count(mock.Anything).Return(1, nil)
			tc.arrange(m, req)

			// when
			resp, err := svc.Register(newRequest(t), req)

			// then the strict engine mock sees no login granted
			require.ErrorIs(t, err, tc.want)
			assert.ErrorContains(t, err, tc.wantMsg)
			assert.Nil(t, resp)
			m.emailSvc.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestRegister_AFailedSignInIsReportedAfterTheAccountIsWritten(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	req := validRegisterRequest()
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return("open")
	m.userRepo.EXPECT().Count(mock.Anything).Return(1, nil)
	account := expectAccountBuilt(m, req, req.DisplayName)
	m.userRepo.EXPECT().RegisterAccount(mock.Anything, matchesRegistration(account, "")).Return(&model.User{ID: userID, Username: req.Username}, nil)
	expectSiteEmailSent(m, "alice@example.com")
	m.engine.EXPECT().Grant(mock.Anything, spec.LoginGrant{UserID: userID}).Return(errors.New("database down"))

	// when
	resp, err := svc.Register(newRequest(t), req)

	// then
	require.ErrorContains(t, err, "sign in user")
	assert.Nil(t, resp)
}

func TestRegister_OK(t *testing.T) {
	cases := []struct {
		name            string
		regType         string
		inviteCode      string
		displayName     string
		remember        bool
		wantDisplayName string
	}{
		{name: "open registration defaults the display name to the username", regType: "open", displayName: "", wantDisplayName: "alice"},
		{name: "invite registration passes the code to the repository", regType: "invite", inviteCode: "code123", displayName: "Alice", wantDisplayName: "Alice"},
		{name: "remember me asks for a login that lasts", regType: "open", displayName: "Alice", remember: true, wantDisplayName: "Alice"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			req := validRegisterRequest()
			req.InviteCode = tc.inviteCode
			req.DisplayName = tc.displayName
			req.Remember = tc.remember
			m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return(tc.regType)
			m.userRepo.EXPECT().Count(mock.Anything).Return(1, nil)

			if tc.inviteCode != "" {
				m.inviteRepo.EXPECT().GetByCode(mock.Anything, tc.inviteCode).Return(&model.Invite{Code: tc.inviteCode}, nil)
			}

			account := expectAccountBuilt(m, req, tc.wantDisplayName)
			m.userRepo.EXPECT().RegisterAccount(mock.Anything, matchesRegistration(account, tc.inviteCode)).Return(&model.User{ID: userID, Username: req.Username}, nil)
			expectSiteEmailSent(m, "alice@example.com")
			expectGranted(m, userID, tc.remember)

			// when
			resp, err := svc.Register(newRequest(t), req)

			// then
			require.NoError(t, err)
			assert.Equal(t, userID, resp.ID)
			m.inviteRepo.AssertNotCalled(t, "MarkUsed", mock.Anything, mock.Anything)
		})
	}
}

func TestRegister_TheFirstAccountStartsVerifiedWithNoTokenOrEmail(t *testing.T) {
	// given the very first account, which becomes super admin
	svc, m := newTestService(t)
	userID := uuid.New()
	req := validRegisterRequest()
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return("open")
	m.userRepo.EXPECT().Count(mock.Anything).Return(0, nil)
	account := accountSpec(req.Username, "alice@example.com", req.DisplayName)
	account.Role = "super_admin"
	account.User.EmailVerified = true
	m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "alice@example.com", ExcludeUserID: uuid.Nil}).Return(false, nil)
	m.userSvc.EXPECT().CheckUsernameAvailable(mock.Anything, req.Username).Return(nil)
	m.userSvc.EXPECT().NewAccountSpec(mock.Anything, req.Username, "alice@example.com", req.Password, req.DisplayName).Return(account, nil)

	var registered spec.NewRegistration
	m.userRepo.EXPECT().RegisterAccount(mock.Anything, mock.Anything).
		Run(func(_ context.Context, registration spec.NewRegistration, _ ...*sql.Tx) {
			registered = registration
		}).
		Return(&model.User{ID: userID, Username: req.Username, EmailVerified: true}, nil)
	expectGranted(m, userID, false)

	// when
	resp, err := svc.Register(newRequest(t), req)

	// then the strict email mock sees nothing sent, so a site without email still gets its admin in
	require.NoError(t, err)
	assert.Equal(t, userID, resp.ID)
	assert.Empty(t, registered.VerificationHash)
	assert.True(t, registered.VerificationExpiresAt.IsZero())
	assert.True(t, registered.Account.User.EmailVerified)
}

func TestRegister_TheFirstAccountMayTakeAReservedUsername(t *testing.T) {
	for _, username := range []string{"admin", "administrator"} {
		t.Run(username, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			req := validRegisterRequest()
			req.Username = username
			m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return("open")
			m.userRepo.EXPECT().Count(mock.Anything).Return(0, nil)
			account := expectAccountBuilt(m, req, req.DisplayName)
			m.userRepo.EXPECT().RegisterAccount(mock.Anything, matchesRegistration(account, "")).Return(&model.User{ID: userID, Username: username}, nil)
			expectSiteEmailSent(m, "alice@example.com")
			expectGranted(m, userID, false)

			// when
			resp, err := svc.Register(newRequest(t), req)

			// then
			require.NoError(t, err)
			assert.Equal(t, username, resp.Username)
		})
	}
}

func TestRegister_CountErrorBubbles(t *testing.T) {
	// given
	svc, m := newTestService(t)
	databaseDown := errors.New("database down")
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return("open")
	m.userRepo.EXPECT().Count(mock.Anything).Return(0, databaseDown)

	// when
	resp, err := svc.Register(newRequest(t), validRegisterRequest())

	// then
	require.ErrorIs(t, err, databaseDown)
	assert.Nil(t, resp)
}

func TestRegister_AVerificationEmailFailureKeepsTheAccount(t *testing.T) {
	// given an account that is written but whose verification email bounces
	svc, m := newTestService(t)
	userID := uuid.New()
	req := validRegisterRequest()
	m.settingsSvc.EXPECT().Get(mock.Anything, config.SettingRegistrationType).Return("open")
	m.userRepo.EXPECT().Count(mock.Anything).Return(1, nil)
	account := expectAccountBuilt(m, req, req.DisplayName)
	m.userRepo.EXPECT().RegisterAccount(mock.Anything, matchesRegistration(account, "")).Return(&model.User{ID: userID, Username: req.Username}, nil)
	expectSiteSettings(m)
	m.emailSvc.EXPECT().Send(mock.Anything, "alice@example.com", mock.Anything, mock.Anything).Return(errors.New("smtp down"))
	expectGranted(m, userID, false)

	// when
	resp, err := svc.Register(newRequest(t), req)

	// then the member is signed in and can resend the email later
	require.NoError(t, err)
	assert.Equal(t, userID, resp.ID)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	// given
	svc, m := newTestService(t)
	req := dto.LoginRequest{Username: "alice", Password: "wrong"}
	m.userSvc.EXPECT().ValidateCredentials(mock.Anything, req.Username, req.Password).Return(nil, user.ErrInvalidCredentials)

	// when
	_, err := svc.Login(newRequest(t), req, "")

	// then
	require.ErrorIs(t, err, user.ErrInvalidCredentials)
}

func TestLogin_BannedUser(t *testing.T) {
	// given
	svc, m := newTestService(t)
	req := dto.LoginRequest{Username: "alice", Password: "password123"}
	userID := uuid.New()
	m.userSvc.EXPECT().ValidateCredentials(mock.Anything, req.Username, req.Password).Return(&dto.UserResponse{ID: userID, Username: req.Username, Banned: true}, nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    userID,
		Action:     audit.ActionLoginBanned,
		TargetType: audit.TargetUser,
		TargetID:   userID.String(),
		Details:    "username=alice",
		SubjectID:  userID,
	}).Return(nil)

	// when
	_, err := svc.Login(newRequest(t), req, "")

	// then no second-factor challenge is issued for a banned account
	require.ErrorIs(t, err, ErrUserBanned)
}

func TestLogin_AFailedGrantRefusesTheLogin(t *testing.T) {
	// given
	svc, m := newTestService(t)
	req := dto.LoginRequest{Username: "alice", Password: "password123"}
	userID := expectLoginAllowed(m, req)
	m.engine.EXPECT().Grant(mock.Anything, spec.LoginGrant{UserID: userID}).Return(errors.New("boom"))

	// when
	result, err := svc.Login(newRequest(t), req, "")

	// then
	require.ErrorContains(t, err, "sign in user")
	assert.Nil(t, result)
}

func TestLogin_OK(t *testing.T) {
	cases := []struct {
		name     string
		remember bool
	}{
		{name: "without remember me the login ends with the browser", remember: false},
		{name: "with remember me the login lasts", remember: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			req := dto.LoginRequest{Username: "alice", Password: "password123", Remember: tc.remember}
			userID := expectLoginAllowed(m, req)
			expectGranted(m, userID, tc.remember)

			// when
			result, err := svc.Login(newRequest(t), req, "")

			// then
			require.NoError(t, err)
			assert.Empty(t, result.ChallengeToken)
			assert.Equal(t, userID, result.User.ID)
		})
	}
}

func TestLogin_AFailedCredentialLoadRefusesTheLogin(t *testing.T) {
	// given a credential check that cannot read the account, ban state included
	svc, m := newTestService(t)
	req := dto.LoginRequest{Username: "alice", Password: "password123"}
	m.userSvc.EXPECT().ValidateCredentials(mock.Anything, req.Username, req.Password).Return(nil, errors.New("db down"))

	// when
	result, err := svc.Login(newRequest(t), req, "")

	// then no session is issued, because an unanswerable check is not an absent ban
	require.Error(t, err)
	assert.Nil(t, result)
}

func TestLogin_AnAccountWithTwoFactorGetsAChallengeInsteadOfASession(t *testing.T) {
	// given a member with two-factor on, signing in from a device they once trusted
	svc, m := newTestService(t)
	req := dto.LoginRequest{Username: "alice", Password: "password123", Remember: true}
	userID := expectValidCredentials(m, req)
	m.twoFactor.EXPECT().Challenge(mock.Anything, spec.TwoFactorPending{UserID: userID, Remember: true, TrustedDeviceToken: "device-token"}).Return("challenge-token", nil)

	// when
	result, err := svc.Login(newRequest(t), req, "device-token")

	// then the strict engine mock sees no login granted
	require.NoError(t, err)
	assert.Equal(t, "challenge-token", result.ChallengeToken)
}

func TestLogin_ASecondFactorThatCannotBeCheckedRefusesTheLogin(t *testing.T) {
	// given
	svc, m := newTestService(t)
	req := dto.LoginRequest{Username: "alice", Password: "password123"}
	expectValidCredentials(m, req)
	m.twoFactor.EXPECT().Challenge(mock.Anything, mock.Anything).Return("", errors.New("db down"))

	// when
	result, err := svc.Login(newRequest(t), req, "")

	// then no session is issued without the second factor
	require.Error(t, err)
	assert.Nil(t, result)
}

func TestCompleteTwoFactor_StartsTheSessionTheSignInAskedFor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	verification := spec.TwoFactorVerification{ChallengeToken: "challenge-token", Code: "081804", TrustDevice: true}
	m.twoFactor.EXPECT().Verify(mock.Anything, verification).Return(&twofactor.Passed{UserID: userID, Remember: true, TrustedDeviceToken: "device-token"}, nil)
	m.userSvc.EXPECT().GetByID(mock.Anything, userID).Return(&dto.UserResponse{ID: userID, Username: "alice"}, nil)
	expectGranted(m, userID, true)

	// when
	got, err := svc.CompleteTwoFactor(newRequest(t), verification)

	// then the remember-me choice made at the password step carries through
	require.NoError(t, err)
	assert.Equal(t, userID, got.User.ID)
	assert.Equal(t, "device-token", got.TrustedDeviceToken)
}

func TestCompleteTwoFactor_RefusesWithoutASession(t *testing.T) {
	tests := []struct {
		name  string
		setup func(m *testMocks, userID uuid.UUID)
		want  error
	}{
		{
			name: "the code is wrong",
			setup: func(m *testMocks, _ uuid.UUID) {
				m.twoFactor.EXPECT().Verify(mock.Anything, mock.Anything).Return(nil, twofactor.ErrInvalidCode)
			},
			want: twofactor.ErrInvalidCode,
		},
		{
			name: "the account was deleted meanwhile",
			setup: func(m *testMocks, userID uuid.UUID) {
				m.twoFactor.EXPECT().Verify(mock.Anything, mock.Anything).Return(&twofactor.Passed{UserID: userID}, nil)
				m.userSvc.EXPECT().GetByID(mock.Anything, userID).Return(nil, user.ErrUserNotFound)
			},
			want: twofactor.ErrChallengeExpired,
		},
		{
			name: "the account was banned meanwhile",
			setup: func(m *testMocks, userID uuid.UUID) {
				m.twoFactor.EXPECT().Verify(mock.Anything, mock.Anything).Return(&twofactor.Passed{UserID: userID}, nil)
				m.userSvc.EXPECT().GetByID(mock.Anything, userID).Return(&dto.UserResponse{ID: userID, Username: "alice", Banned: true}, nil)
				m.auditRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
			},
			want: ErrUserBanned,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			tc.setup(m, userID)

			// when
			got, err := svc.CompleteTwoFactor(newRequest(t), spec.TwoFactorVerification{ChallengeToken: "challenge-token", Code: "081804"})

			// then the strict engine mock sees no login granted
			require.ErrorIs(t, err, tc.want)
			assert.Nil(t, got)
		})
	}
}

func TestChangePassword_RevokesOtherSessionsKeepingCurrent(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	userID := uuid.New()
	m.engine.EXPECT().Token(c).Return("current-token", nil)
	m.userSvc.EXPECT().CheckPassword(mock.Anything, userID, "oldpass").Return(&model.User{ID: userID}, nil)
	m.userSvc.EXPECT().HashPassword(mock.Anything, "newpass").Return("hashed", nil)
	m.userRepo.EXPECT().SetPasswordHash(mock.Anything, spec.UserPasswordHashUpdate{UserID: userID, PasswordHash: "hashed"}).Return(nil)
	m.engine.EXPECT().RevokeOthers(mock.Anything, userID, "current-token").Return(nil)
	m.disconnector.EXPECT().DisconnectUser(userID).Return(1)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    userID,
		Action:     audit.ActionChangePassword,
		TargetType: audit.TargetUser,
		TargetID:   userID.String(),
		Details:    "other_sessions_revoked=true",
		SubjectID:  userID,
	}).Return(nil)

	// when
	err := svc.ChangePassword(c, userID, dto.ChangePasswordRequest{OldPassword: "oldpass", NewPassword: "newpass"})

	// then
	require.NoError(t, err)
}

func TestChangePassword_WrongCurrentPasswordChangesNothing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	userID := uuid.New()
	m.engine.EXPECT().Token(c).Return("current-token", nil)
	m.userSvc.EXPECT().CheckPassword(mock.Anything, userID, "guess").Return(nil, user.ErrIncorrectPassword)

	// when
	err := svc.ChangePassword(c, userID, dto.ChangePasswordRequest{OldPassword: "guess", NewPassword: "newpass"})

	// then the strict engine mock sees no login revoked
	require.ErrorIs(t, err, user.ErrIncorrectPassword)
	m.userRepo.AssertNotCalled(t, "SetPasswordHash", mock.Anything, mock.Anything)
}

func TestChangePassword_TooShortChangesNothing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	userID := uuid.New()
	m.engine.EXPECT().Token(c).Return("current-token", nil)
	m.userSvc.EXPECT().CheckPassword(mock.Anything, userID, "oldpass").Return(&model.User{ID: userID}, nil)
	m.userSvc.EXPECT().HashPassword(mock.Anything, "abc").Return("", user.ErrPasswordTooShort)

	// when
	err := svc.ChangePassword(c, userID, dto.ChangePasswordRequest{OldPassword: "oldpass", NewPassword: "abc"})

	// then
	require.ErrorIs(t, err, user.ErrPasswordTooShort)
	m.userRepo.AssertNotCalled(t, "SetPasswordHash", mock.Anything, mock.Anything)
}

func TestChangePassword_DoesNotRevokeWhenChangeFails(t *testing.T) {
	// given
	svc, m := newTestService(t)
	c := newRequest(t)
	userID := uuid.New()
	m.engine.EXPECT().Token(c).Return("current-token", nil)
	m.userSvc.EXPECT().CheckPassword(mock.Anything, userID, "oldpass").Return(&model.User{ID: userID}, nil)
	m.userSvc.EXPECT().HashPassword(mock.Anything, "newpass").Return("hashed", nil)
	m.userRepo.EXPECT().SetPasswordHash(mock.Anything, mock.Anything).Return(errors.New("write failed"))

	// when
	err := svc.ChangePassword(c, userID, dto.ChangePasswordRequest{OldPassword: "oldpass", NewPassword: "newpass"})

	// then the strict engine mock sees no login revoked
	require.Error(t, err)
}

func TestRequestEmailChange_Rejections(t *testing.T) {
	cases := []struct {
		name           string
		email          string
		password       string
		emailDisabled  bool
		checksPassword bool
		passwordErr    error
		current        string
		emailTaken     bool
		want           error
	}{
		{name: "invalid email", email: "nope", password: "pw", want: ErrInvalidEmail},
		{name: "a site that cannot send email cannot confirm a change", email: "new@example.com", password: "pw", emailDisabled: true, want: ErrEmailChangeUnavailable},
		{name: "wrong password is rejected", email: "new@example.com", password: "wrong", checksPassword: true, passwordErr: user.ErrIncorrectPassword, want: user.ErrIncorrectPassword},
		{name: "empty password is rejected", email: "new@example.com", password: "", checksPassword: true, passwordErr: user.ErrIncorrectPassword, want: user.ErrIncorrectPassword},
		{name: "the current address is not a change", email: "Old@Example.com", password: "pw", checksPassword: true, current: "old@example.com", want: ErrEmailUnchanged},
		{name: "email taken", email: "taken@example.com", password: "pw", checksPassword: true, current: "old@example.com", emailTaken: true, want: ErrEmailTaken},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()

			if tc.email != "nope" {
				m.emailSvc.EXPECT().Enabled(mock.Anything).Return(!tc.emailDisabled)
			}

			if tc.checksPassword {
				m.userSvc.EXPECT().CheckPassword(mock.Anything, userID, tc.password).Return(&model.User{ID: userID, Email: tc.current}, tc.passwordErr)
			}

			if tc.emailTaken {
				m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: tc.email, ExcludeUserID: userID}).Return(true, nil)
			}

			// when
			err := svc.RequestEmailChange(context.Background(), userID, tc.email, tc.password)

			// then
			require.ErrorIs(t, err, tc.want)
			m.verifyRepo.AssertNotCalled(t, "Issue", mock.Anything, mock.Anything)
			m.userRepo.AssertNotCalled(t, "SetEmail", mock.Anything, mock.Anything)
			m.emailSvc.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestRequestEmailChange_HoldsTheNewAddressUntilItIsConfirmed(t *testing.T) {
	// given a member asking to move from their current address
	svc, m := newTestService(t)
	userID := uuid.New()
	m.emailSvc.EXPECT().Enabled(mock.Anything).Return(true)
	m.userSvc.EXPECT().CheckPassword(mock.Anything, userID, "pw").Return(&model.User{ID: userID, Email: "old@example.com"}, nil)
	m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "new@example.com", ExcludeUserID: userID}).Return(false, nil)
	m.verifyRepo.EXPECT().Issue(mock.Anything, mock.MatchedBy(func(verification spec.NewEmailVerification) bool {
		return verification.UserID == userID && verification.PendingEmail == "new@example.com" && verification.TokenHash != ""
	})).Return(nil)
	expectSiteSettings(m)
	m.emailSvc.EXPECT().Send(mock.Anything, "old@example.com", mock.Anything, mock.Anything).Return(nil)

	var confirmation string
	m.emailSvc.EXPECT().Send(mock.Anything, "new@example.com", mock.Anything, mock.Anything).
		Run(func(_ context.Context, _ string, _ string, body string) {
			confirmation = body
		}).
		Return(nil)

	// when
	err := svc.RequestEmailChange(context.Background(), userID, "New@Example.com", "pw")

	// then the account keeps the old address, and both addresses are told
	require.NoError(t, err)
	m.userRepo.AssertNotCalled(t, "SetEmail", mock.Anything, mock.Anything)
	m.auditRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	assert.Contains(t, confirmation, "Confirm your new email address")
	assert.Contains(t, confirmation, "/verify-email#token=")
}

func TestRequestEmailChange_AFailedAlertToTheOldAddressStopsTheChange(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.emailSvc.EXPECT().Enabled(mock.Anything).Return(true)
	m.userSvc.EXPECT().CheckPassword(mock.Anything, userID, "pw").Return(&model.User{ID: userID, Email: "old@example.com"}, nil)
	m.userRepo.EXPECT().EmailInUse(mock.Anything, mock.Anything).Return(false, nil)
	m.verifyRepo.EXPECT().Issue(mock.Anything, mock.Anything).Return(nil)
	expectSiteSettings(m)
	m.emailSvc.EXPECT().Send(mock.Anything, "old@example.com", mock.Anything, mock.Anything).Return(errors.New("smtp down"))

	// when
	err := svc.RequestEmailChange(context.Background(), userID, "new@example.com", "pw")

	// then the confirmation is never sent, so the change cannot complete without the owner being told
	require.ErrorContains(t, err, "alert the previous email address")
	m.emailSvc.AssertNotCalled(t, "Send", mock.Anything, "new@example.com", mock.Anything, mock.Anything)
}

func TestSetEmail_OK(t *testing.T) {
	cases := []struct {
		name          string
		input         string
		previousEmail string
	}{
		{name: "a first address is normalised and needs no password", input: "  New@Example.com  ", previousEmail: ""},
		{name: "a replaced address alerts the previous address", input: "new@example.com", previousEmail: "old@example.com"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			expectEmailReplaced(m, userID, tc.previousEmail)

			if tc.previousEmail != "" {
				expectPreviousAddressAlerted(m)
			}

			// when
			err := svc.SetEmail(context.Background(), userID, tc.input)

			// then
			require.NoError(t, err)
			m.userSvc.AssertNotCalled(t, "CheckPassword", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestSetEmail_Rejections(t *testing.T) {
	cases := []struct {
		name    string
		email   string
		arrange func(m *testMocks, userID uuid.UUID)
		want    error
	}{
		{
			name:    "invalid email",
			email:   "nope",
			arrange: func(*testMocks, uuid.UUID) {},
			want:    ErrInvalidEmail,
		},
		{
			name:  "email already in use",
			email: "taken@example.com",
			arrange: func(m *testMocks, userID uuid.UUID) {
				m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "taken@example.com", ExcludeUserID: userID}).Return(true, nil)
			},
			want: ErrEmailTaken,
		},
		{
			name:  "user gone",
			email: "new@example.com",
			arrange: func(m *testMocks, userID uuid.UUID) {
				m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "new@example.com", ExcludeUserID: userID}).Return(false, nil)
				m.userRepo.EXPECT().GetByID(mock.Anything, userID).Return(nil, nil)
			},
			want: ErrUserNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			tc.arrange(m, userID)

			// when
			err := svc.SetEmail(context.Background(), userID, tc.email)

			// then
			require.ErrorIs(t, err, tc.want)
			m.userRepo.AssertNotCalled(t, "SetEmail", mock.Anything, mock.Anything)
		})
	}
}

func TestEmailVerificationState_Rejections(t *testing.T) {
	cases := []struct {
		name string
		call func(*service, context.Context, uuid.UUID) error
		user *model.User
		want error
	}{
		{name: "mark verified: user gone", call: (*service).MarkEmailVerified, user: nil, want: ErrUserNotFound},
		{name: "mark verified: no email set", call: (*service).MarkEmailVerified, user: &model.User{}, want: ErrNoEmailAddress},
		{name: "mark verified: already verified", call: (*service).MarkEmailVerified, user: &model.User{Email: "a@example.com", EmailVerified: true}, want: ErrEmailAlreadyVerified},
		{name: "mark unverified: user gone", call: (*service).MarkEmailUnverified, user: nil, want: ErrUserNotFound},
		{name: "mark unverified: no email set", call: (*service).MarkEmailUnverified, user: &model.User{}, want: ErrNoEmailAddress},
		{name: "mark unverified: not verified yet", call: (*service).MarkEmailUnverified, user: &model.User{Email: "a@example.com"}, want: ErrEmailNotVerified},
		{name: "resend: user gone", call: (*service).ResendVerification, user: nil, want: ErrUserNotFound},
		{name: "resend: no email set", call: (*service).ResendVerification, user: &model.User{Email: ""}, want: ErrNoEmailAddress},
		{name: "resend: already verified", call: (*service).ResendVerification, user: &model.User{Email: "a@example.com", EmailVerified: true}, want: ErrEmailAlreadyVerified},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			m.userRepo.EXPECT().GetByID(mock.Anything, userID).Return(tc.user, nil)

			// when
			err := tc.call(svc, context.Background(), userID)

			// then
			require.ErrorIs(t, err, tc.want)
			m.userRepo.AssertNotCalled(t, "SetEmailVerified", mock.Anything, mock.Anything)
			m.verifyRepo.AssertNotCalled(t, "Issue", mock.Anything, mock.Anything)
			m.emailSvc.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestMarkEmailVerification_OK(t *testing.T) {
	cases := []struct {
		name        string
		call        func(*service, context.Context, uuid.UUID) error
		wasVerified bool
	}{
		{name: "mark verified", call: (*service).MarkEmailVerified, wasVerified: false},
		{name: "mark unverified sends no email", call: (*service).MarkEmailUnverified, wasVerified: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			m.userRepo.EXPECT().GetByID(mock.Anything, userID).Return(&model.User{ID: userID, Email: "a@example.com", EmailVerified: tc.wasVerified}, nil)
			m.userRepo.EXPECT().SetEmailVerified(mock.Anything, spec.UserEmailVerification{UserID: userID, Verified: !tc.wasVerified}).Return(nil)

			// when
			err := tc.call(svc, context.Background(), userID)

			// then
			require.NoError(t, err)
			m.emailSvc.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
			m.verifyRepo.AssertNotCalled(t, "Issue", mock.Anything, mock.Anything)
		})
	}
}

func TestVerifyEmail_Rejections(t *testing.T) {
	cases := []struct {
		name  string
		token string
		found *model.EmailVerificationToken
	}{
		{name: "empty token", token: ""},
		{name: "unknown token", token: "sometoken", found: nil},
		{name: "expired token", token: "sometoken", found: &model.EmailVerificationToken{UserID: uuid.New(), ExpiresAt: time.Now().Add(-time.Hour)}},
		{name: "already used token", token: "sometoken", found: &model.EmailVerificationToken{UserID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), UsedAt: new(time.Now().Add(-time.Minute))}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)

			if tc.token != "" {
				m.verifyRepo.EXPECT().GetByTokenHash(mock.Anything, token.Hash(tc.token)).Return(tc.found, nil)
			}

			// when
			err := svc.VerifyEmail(context.Background(), tc.token)

			// then
			require.ErrorIs(t, err, ErrInvalidVerificationToken)
			m.userRepo.AssertNotCalled(t, "ConfirmEmailVerification", mock.Anything, mock.Anything)
		})
	}
}

func TestVerifyEmail_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := expectLiveVerificationToken(m, "")
	m.userRepo.EXPECT().ConfirmEmailVerification(mock.Anything, spec.UserEmailConfirmation{UserID: userID, TokenHash: token.Hash("sometoken")}).Return(nil)

	// when
	err := svc.VerifyEmail(context.Background(), "sometoken")

	// then
	require.NoError(t, err)
	m.auditRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestVerifyEmail_ConfirmingAChangeAppliesAndAuditsIt(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := expectLiveVerificationToken(m, "new@example.com")
	m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "new@example.com", ExcludeUserID: userID}).Return(false, nil)
	m.userRepo.EXPECT().ConfirmEmailVerification(mock.Anything, spec.UserEmailConfirmation{UserID: userID, TokenHash: token.Hash("sometoken"), PendingEmail: "new@example.com"}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    userID,
		Action:     audit.ActionChangeEmail,
		TargetType: audit.TargetUser,
		TargetID:   userID.String(),
		Details:    "old@example.com -> new@example.com",
		SubjectID:  userID,
	}).Return(nil)

	// when
	err := svc.VerifyEmail(context.Background(), "sometoken")

	// then
	require.NoError(t, err)
}

func TestVerifyEmail_AChangeToAnAddressTakenSinceIsRefused(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := expectLiveVerificationToken(m, "new@example.com")
	m.userRepo.EXPECT().EmailInUse(mock.Anything, spec.UserEmailFilter{Email: "new@example.com", ExcludeUserID: userID}).Return(true, nil)

	// when
	err := svc.VerifyEmail(context.Background(), "sometoken")

	// then
	require.ErrorIs(t, err, ErrEmailTaken)
	m.userRepo.AssertNotCalled(t, "ConfirmEmailVerification", mock.Anything, mock.Anything)
}

func TestVerifyEmail_TokenConsumptionFailureBubbles(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := expectLiveVerificationToken(m, "")
	m.userRepo.EXPECT().ConfirmEmailVerification(mock.Anything, spec.UserEmailConfirmation{UserID: userID, TokenHash: token.Hash("sometoken")}).Return(errors.New("mark verification token used: boom"))

	// when
	err := svc.VerifyEmail(context.Background(), "sometoken")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mark verification token used")
}

func TestResendVerification_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.userRepo.EXPECT().GetByID(mock.Anything, userID).Return(&model.User{ID: userID, Email: "a@example.com", EmailVerified: false}, nil)
	expectVerificationSent(m, userID, "a@example.com")

	// when
	err := svc.ResendVerification(context.Background(), userID)

	// then
	require.NoError(t, err)
}

func TestResendVerification_AStoreFailureIsReported(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.userRepo.EXPECT().GetByID(mock.Anything, userID).Return(&model.User{ID: userID, Email: "a@example.com", EmailVerified: false}, nil)
	m.verifyRepo.EXPECT().Issue(mock.Anything, mock.Anything).Return(errors.New("db down"))

	// when
	err := svc.ResendVerification(context.Background(), userID)

	// then the member is told it failed rather than waiting for an email that never comes
	require.ErrorContains(t, err, "store verification token")
	m.emailSvc.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}
