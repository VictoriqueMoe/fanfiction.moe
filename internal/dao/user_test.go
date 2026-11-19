package dao_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func userIDs(users []model.User) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}

	return ids
}

func userNamesByID(users []model.User) map[uuid.UUID]string {
	names := make(map[uuid.UUID]string, len(users))
	for _, u := range users {
		names[u.ID] = u.Username
	}

	return names
}

func userRegistration(username, verificationHash, sessionToken string) spec.NewRegistration {
	return spec.NewRegistration{
		Account: spec.NewAccount{
			User: spec.NewUser{
				Username:     username,
				Email:        username + "@example.com",
				PasswordHash: "hashed-secret",
				DisplayName:  username,
			},
			Role: role.RoleSuperAdmin,
		},
		VerificationHash:      verificationHash,
		VerificationExpiresAt: time.Now().Add(24 * time.Hour),
		SessionToken:          sessionToken,
		SessionExpiresAt:      time.Now().Add(time.Hour),
	}
}

func TestUserDAO_Create(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()

	// when
	u, err := repos.User.Create(ctx, spec.NewUser{
		Username:     "alice",
		Email:        "alice@example.com",
		PasswordHash: "opaque-hash",
		DisplayName:  "Alice",
	})

	// then
	require.NoError(t, err)
	require.NotNil(t, u)
	assert.Equal(t, "alice", u.Username)
	assert.Equal(t, "Alice", u.DisplayName)
	assert.NotEqual(t, uuid.Nil, u.ID)

	byID, err := repos.User.GetByID(ctx, u.ID)
	require.NoError(t, err)
	require.NotNil(t, byID)
	assert.Equal(t, u.ID, byID.ID)
	assert.Equal(t, "alice", byID.Username)

	assert.Equal(t, "opaque-hash", byID.PasswordHash, "the hash is stored verbatim, never re-hashed")

	// when the password hash is replaced
	err = repos.User.SetPasswordHash(ctx, spec.UserPasswordHashUpdate{UserID: u.ID, PasswordHash: "brand-new-hash"})

	// then
	require.NoError(t, err)
	rehashed, err := repos.User.GetByID(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, "brand-new-hash", rehashed.PasswordHash)

	// when an unknown user is looked up
	unknown, err := repos.User.GetByID(ctx, uuid.New())
	require.NoError(t, err)

	// then
	assert.Nil(t, unknown)

	// when the username is taken a second time
	_, err = repos.User.Create(ctx, spec.NewUser{Username: "alice", PasswordHash: "pw2", DisplayName: "Second"})

	// then
	require.Error(t, err)
}

func TestUserDAO_GetByUsername(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos, daotest.WithUsername("MixedCase"))
	daotest.CreateUser(t, repos, daotest.WithUsername("bystander"))

	cases := []struct {
		name     string
		username string
		found    bool
	}{
		{name: "the exact username", username: "MixedCase", found: true},
		{name: "the username in another case", username: "mixedcase", found: true},
		{name: "an unknown username", username: "ghost", found: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := repos.User.GetByUsername(ctx, tc.username)
			require.NoError(t, err)

			exists, err := repos.User.ExistsByUsername(ctx, tc.username)
			require.NoError(t, err)

			// then
			assert.Equal(t, tc.found, exists)
			if !tc.found {
				assert.Nil(t, got)

				return
			}

			require.NotNil(t, got)
			assert.Equal(t, user.ID, got.ID)
		})
	}
}

func TestUserDAO_GetByIDsAndUsernames(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	alice := daotest.CreateUser(t, repos, daotest.WithUsername("alice"))
	bob := daotest.CreateUser(t, repos, daotest.WithUsername("bob"))
	mixed := daotest.CreateUser(t, repos, daotest.WithUsername("MixedCase"))

	// when
	byIDs, err := repos.User.GetByIDs(ctx, []uuid.UUID{alice.ID, bob.ID, uuid.New()})
	require.NoError(t, err)

	byNames, err := repos.User.GetByUsernames(ctx, []string{"alice", "bob", "ghost"})
	require.NoError(t, err)

	byOtherCase, err := repos.User.GetByUsernames(ctx, []string{"mixedcase", "MIXEDCASE"})
	require.NoError(t, err)

	noIDs, err := repos.User.GetByIDs(ctx, nil)
	require.NoError(t, err)

	noNames, err := repos.User.GetByUsernames(ctx, nil)
	require.NoError(t, err)

	// then
	want := map[uuid.UUID]string{alice.ID: "alice", bob.ID: "bob"}

	require.Len(t, byIDs, 2)
	assert.Equal(t, want, userNamesByID(byIDs))

	require.Len(t, byNames, 2)
	assert.Equal(t, want, userNamesByID(byNames))

	require.Len(t, byOtherCase, 1)
	assert.Equal(t, mixed.ID, byOtherCase[0].ID)
	assert.Equal(t, "MixedCase", byOtherCase[0].Username)

	assert.Nil(t, noIDs)
	assert.Nil(t, noNames)
}

func TestUserDAO_CountAndListAll(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	alice := daotest.CreateUser(t, repos, daotest.WithUsername("alice_one"), daotest.WithDisplayName("Alice"))
	bob := daotest.CreateUser(t, repos, daotest.WithUsername("bob_one"), daotest.WithDisplayName("Bob"))
	charlie := daotest.CreateUser(t, repos, daotest.WithUsername("charlie"), daotest.WithDisplayName("Alicia"))
	dora := daotest.CreateUser(t, repos)
	eve := daotest.CreateUser(t, repos)

	// when
	count, err := repos.User.Count(ctx)

	// then
	require.NoError(t, err)
	assert.Equal(t, 5, count)

	cases := []struct {
		name      string
		filter    spec.UserListFilter
		wantTotal int
		wantLen   int
		wantIDs   []uuid.UUID
	}{
		{name: "no search lists everyone", filter: spec.UserListFilter{Limit: 10}, wantTotal: 5, wantLen: 5, wantIDs: []uuid.UUID{alice.ID, bob.ID, charlie.ID, dora.ID, eve.ID}},
		{name: "first page", filter: spec.UserListFilter{Limit: 2, Offset: 0}, wantTotal: 5, wantLen: 2},
		{name: "second page", filter: spec.UserListFilter{Limit: 2, Offset: 2}, wantTotal: 5, wantLen: 2},
		{name: "last page is partial", filter: spec.UserListFilter{Limit: 2, Offset: 4}, wantTotal: 5, wantLen: 1},
		{name: "a page past the end is empty but keeps the total", filter: spec.UserListFilter{Limit: 2, Offset: 10}, wantTotal: 5, wantLen: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when
			users, total, err := repos.User.ListAll(ctx, tc.filter)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.wantTotal, total)
			assert.Len(t, users, tc.wantLen)
			if tc.wantIDs != nil {
				assert.ElementsMatch(t, tc.wantIDs, userIDs(users))
			}
		})
	}
}

func TestUserDAO_UpdateProfile(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	require.NoError(t, repos.User.UpdateAvatarURL(ctx, spec.UserAvatarUpdate{UserID: user.ID, AvatarURL: "/uploads/avatars/keep.webp"}))
	require.NoError(t, repos.User.UpdateBannerURL(ctx, spec.UserBannerUpdate{UserID: user.ID, BannerURL: "/uploads/banners/keep.webp"}))
	fresh, err := repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)

	req := dto.UpdateProfileRequest{
		DisplayName:        "New Name",
		Bio:                "A bio",
		BannerPosition:     0.5,
		PronounSubject:     "she",
		PronounPossessive:  "her",
		SocialTwitter:      "tw",
		SocialDiscord:      "dc",
		SocialTumblr:       "tb",
		SocialGithub:       "gh",
		SocialBluesky:      "bsky",
		Website:            "https://example.com",
		EmailPublic:        true,
		EmailNotifications: true,
		DefaultProfileTab:  "bookmarks",
		DMsFrom:            "nobody",
		HideMature:         true,
		DOB:                "2000-04-15",
		DOBPublic:          true,
	}

	// when
	err = repos.User.UpdateProfile(ctx, spec.UserProfileUpdate{UserID: user.ID, Profile: req})

	// then
	require.NoError(t, err)
	got, err := repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, req.DisplayName, got.DisplayName)
	assert.Equal(t, req.Bio, got.Bio)
	assert.Equal(t, req.BannerPosition, got.BannerPosition)
	assert.Equal(t, req.PronounSubject, got.PronounSubject)
	assert.Equal(t, req.PronounPossessive, got.PronounPossessive)
	assert.Equal(t, req.SocialTwitter, got.SocialTwitter)
	assert.Equal(t, req.SocialDiscord, got.SocialDiscord)
	assert.Equal(t, req.SocialTumblr, got.SocialTumblr)
	assert.Equal(t, req.SocialGithub, got.SocialGithub)
	assert.Equal(t, req.SocialBluesky, got.SocialBluesky)
	assert.Equal(t, req.Website, got.Website)
	assert.Equal(t, user.Email, got.Email, "the address changes only through the verified email change")
	assert.Equal(t, req.EmailPublic, got.EmailPublic)
	assert.Equal(t, req.EmailNotifications, got.EmailNotifications)
	assert.Equal(t, req.DefaultProfileTab, got.DefaultProfileTab)
	assert.Equal(t, req.DMsFrom, got.DMsFrom)
	assert.True(t, got.HideMature)
	assert.Equal(t, req.DOB, got.DOB)
	assert.True(t, got.DOBPublic)
	assert.True(t, fresh.AllowKudos, "kudos are on for a new account")
	assert.False(t, got.AllowKudos)
	assert.True(t, fresh.NotificationPopups, "notification pop-ups are on for a new account")
	assert.False(t, got.NotificationPopups)
	assert.Equal(t, "/uploads/avatars/keep.webp", got.AvatarURL, "a profile save carries no avatar and must not clobber the uploaded one")
	assert.Equal(t, "/uploads/banners/keep.webp", got.BannerURL, "a profile save carries no banner and must not clobber the uploaded one")

	// when the user does not exist
	err = repos.User.UpdateProfile(ctx, spec.UserProfileUpdate{UserID: uuid.New(), Profile: req})

	// then
	require.NoError(t, err)
}

func TestUserDAO_UpdateProfile_RejectsAnUnknownProfileTab(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)

	// when
	err := repos.User.UpdateProfile(ctx, spec.UserProfileUpdate{
		UserID:  user.ID,
		Profile: dto.UpdateProfileRequest{DisplayName: "Name", DefaultProfileTab: "theories"},
	})

	// then
	require.Error(t, err)
}

func TestUserDAO_SingleFieldUpdates(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	require.NoError(t, repos.User.MarkEmailVerified(ctx, user.ID))

	// when
	require.NoError(t, repos.User.MarkEmailUnverified(ctx, user.ID))
	require.NoError(t, repos.User.SetDisplayName(ctx, spec.UserDisplayNameUpdate{UserID: user.ID, DisplayName: "Renamed By Staff"}))
	require.NoError(t, repos.User.SetDisplayNameLocked(ctx, spec.UserDisplayNameLockUpdate{UserID: user.ID, Locked: true}))
	require.NoError(t, repos.User.UpdateAppearance(ctx, spec.UserAppearanceUpdate{UserID: user.ID, Theme: "dark"}))

	// then
	got, err := repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.False(t, got.EmailVerified)
	assert.Equal(t, "Renamed By Staff", got.DisplayName)
	assert.True(t, got.DisplayNameLocked)
	assert.Equal(t, "dark", got.Theme)

	// when the display name is unlocked again
	err = repos.User.SetDisplayNameLocked(ctx, spec.UserDisplayNameLockUpdate{UserID: user.ID, Locked: false})

	// then
	require.NoError(t, err)
	got, err = repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.False(t, got.DisplayNameLocked)
}

func TestUserDAO_DeleteAccount(t *testing.T) {
	cases := []struct {
		name   string
		remove func(repository.UserRepository, context.Context, uuid.UUID, ...*sql.Tx) error
	}{
		{name: "delete", remove: repository.UserRepository.DeleteAccount},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)
			ctx := context.Background()
			user := daotest.CreateUser(t, repos)

			// when an unknown user is deleted
			err := tc.remove(repos.User, ctx, uuid.New())

			// then it is a no-op
			require.NoError(t, err)
			still, err := repos.User.GetByID(ctx, user.ID)
			require.NoError(t, err)
			assert.NotNil(t, still)

			// when
			err = tc.remove(repos.User, ctx, user.ID)

			// then
			require.NoError(t, err)
			gone, err := repos.User.GetByID(ctx, user.ID)
			require.NoError(t, err)
			assert.Nil(t, gone)
		})
	}
}

func TestUserDAO_DeleteAccount_TakesEverythingOfTheirsAndLeavesOthersStoriesHeadless(t *testing.T) {
	// given a member whose universe and original character another writer's story uses, who notified that writer and was reported by them
	w := newStoryWorld(t)
	ctx := context.Background()
	leaving := daotest.CreateUser(t, w.repos)
	universe, err := w.repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: leaving.ID, Name: "Lantern Isles"})
	require.NoError(t, err)
	original, err := w.repos.Character.Create(ctx, spec.NewCharacter{
		CategoryID: &w.category,
		Name:       "Mirelle",
		IsOriginal: true,
		OwnerID:    &leaving.ID,
		Status:     model.ReviewStatusUnreviewed,
		CreatedBy:  leaving.ID,
	})
	require.NoError(t, err)
	story := w.story(t, "Borrowed lamps", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{universe}
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: original}, {CharacterID: w.kazuya}}
	})
	_, err = w.repos.Notification.Create(ctx, spec.NewNotification{UserID: w.author, Type: dto.NotifFanficCommented, ReferenceID: story, ReferenceType: "fanfic", ActorID: leaving.ID})
	require.NoError(t, err)
	_, err = w.repos.Report.Create(ctx, spec.NewReport{ReporterID: w.author, TargetType: "universe", TargetID: universe.String(), SubjectID: &leaving.ID, Excerpt: "Lit from below", Reason: "copied"})
	require.NoError(t, err)

	// when
	err = w.repos.User.DeleteAccount(ctx, leaving.ID)

	// then
	require.NoError(t, err)
	kept, err := w.repos.Fanfic.GetByID(ctx, story)
	require.NoError(t, err)
	require.NotNil(t, kept)
	relations, err := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	require.NoError(t, err)
	assert.Empty(t, relations.Categories[story])
	require.Len(t, relations.Characters[story], 1)
	assert.Equal(t, w.kazuya, relations.Characters[story][0].ID)
	_, notifications, err := w.repos.Notification.ListByUser(ctx, spec.NotificationListing{UserID: w.author, Limit: 10})
	require.NoError(t, err)
	assert.Zero(t, notifications)
	_, reports, err := w.repos.Report.List(ctx, spec.ReportFilter{Limit: 10})
	require.NoError(t, err)
	assert.Zero(t, reports)
}

func TestUserDAO_ListPublic_ExcludesBanned(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	good := daotest.CreateUser(t, repos, daotest.WithDisplayName("Good"))
	bad := daotest.CreateUser(t, repos, daotest.WithDisplayName("Bad"))
	mod := daotest.CreateUser(t, repos)
	require.NoError(t, repos.User.BanUser(ctx, spec.UserBan{UserID: bad.ID, BannedBy: mod.ID, Reason: "bad behaviour"}))

	// when
	users, err := repos.User.ListPublic(ctx)

	// then
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{good.ID, mod.ID}, userIDs(users), "the banned user is left out and the rest are ordered by display name")
}

func TestUserDAO_GetAdminDetail(t *testing.T) {
	// given a member banned by a moderator, and one nobody has banned
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	banned := daotest.CreateUser(t, repos)
	mod := daotest.CreateUser(t, repos)
	clean := daotest.CreateUser(t, repos)
	require.NoError(t, repos.Role.SetRole(ctx, spec.UserRoleSpec{UserID: mod.ID, Role: role.RoleModerator}))
	require.NoError(t, repos.User.BanUser(ctx, spec.UserBan{UserID: banned.ID, BannedBy: mod.ID, Reason: "spamming"}))

	// when
	got, err := repos.User.GetAdminDetail(ctx, banned.ID)
	cleanGot, cleanErr := repos.User.GetAdminDetail(ctx, clean.ID)
	missing, missingErr := repos.User.GetAdminDetail(ctx, uuid.New())

	// then
	require.NoError(t, err)
	require.NoError(t, cleanErr)
	require.NoError(t, missingErr)
	assert.Nil(t, missing)
	assert.Equal(t, banned.ID, got.ID)
	assert.Equal(t, "spamming", got.BanReason)
	require.NotNil(t, got.BannedByUser)
	assert.Equal(t, mod.ID, got.BannedByUser.ID)
	assert.Equal(t, mod.Username, got.BannedByUser.Username)
	assert.Equal(t, string(role.RoleModerator), got.BannedByUser.Role)
	assert.Nil(t, cleanGot.BannedByUser)
}

func TestUserDAO_BanAndUnban(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	mod := daotest.CreateUser(t, repos)

	// when
	notBanned, err := repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)

	unknown, err := repos.User.GetByID(ctx, uuid.New())
	require.NoError(t, err)

	// then
	assert.Nil(t, notBanned.BannedAt)
	assert.Nil(t, unknown)

	// when the user is banned
	err = repos.User.BanUser(ctx, spec.UserBan{UserID: user.ID, BannedBy: mod.ID, Reason: "spamming"})

	// then
	require.NoError(t, err)
	got, err := repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, got.BannedAt)
	require.NotNil(t, got.BannedBy)
	assert.Equal(t, mod.ID, *got.BannedBy)
	assert.Equal(t, "spamming", got.BanReason)

	// when the ban is lifted
	err = repos.User.UnbanUser(ctx, user.ID)

	// then
	require.NoError(t, err)
	got, err = repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Nil(t, got.BannedAt)
	assert.Nil(t, got.BannedBy)
	assert.Empty(t, got.BanReason)
}

func TestUserDAO_LockAndUnlock(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	mod := daotest.CreateUser(t, repos)

	// when
	require.NoError(t, repos.User.LockUser(ctx, spec.UserLock{UserID: user.ID, LockedBy: mod.ID, Reason: "under review"}))

	// then
	locked, err := repos.User.IsLocked(ctx, user.ID)
	require.NoError(t, err)
	assert.True(t, locked)

	got, err := repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, got.LockedBy)
	assert.Equal(t, mod.ID, *got.LockedBy)
	assert.Equal(t, "under review", got.LockReason)

	// when the lock is lifted
	require.NoError(t, repos.User.UnlockUser(ctx, user.ID))

	// then
	locked, err = repos.User.IsLocked(ctx, user.ID)
	require.NoError(t, err)
	assert.False(t, locked)

	got, err = repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Empty(t, got.LockReason)

	unknownLocked, err := repos.User.IsLocked(ctx, uuid.New())
	require.NoError(t, err)
	assert.False(t, unknownLocked)
}

func TestUserRepository_RegisterAccountWritesEveryRow(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	inviter := daotest.CreateUser(t, repos, daotest.WithUsername("inviter"))
	require.NoError(t, repos.Invite.Create(ctx, spec.NewInvite{Code: "invite-code-1", CreatedBy: inviter.ID}))

	registration := userRegistration("newcomer", "verify-hash-1", "session-token-1")
	registration.InviteCode = "invite-code-1"

	// when
	created, err := repos.User.RegisterAccount(ctx, registration)

	// then
	require.NoError(t, err)
	require.NotNil(t, created)

	assigned, err := repos.Role.GetRole(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, role.RoleSuperAdmin, assigned)

	verification, err := repos.EmailVerification.GetByTokenHash(ctx, "verify-hash-1")
	require.NoError(t, err)
	require.NotNil(t, verification)
	assert.Equal(t, created.ID, verification.UserID)

	invite, err := repos.Invite.GetByCode(ctx, "invite-code-1")
	require.NoError(t, err)
	require.NotNil(t, invite)
	require.NotNil(t, invite.UsedBy)
	assert.Equal(t, created.ID, *invite.UsedBy)

	signedIn, err := repos.Session.GetUser(ctx, "session-token-1")
	require.NoError(t, err)
	require.NotNil(t, signedIn)
	assert.Equal(t, created.ID, signedIn.ID)

	entries, total, err := repos.AuditLog.ListForUser(ctx, spec.AuditLogUserListing{UserID: created.ID, Page: bounds.NewPage(10, 0)})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, entries, 1)
	assert.Equal(t, audit.ActionUserCreated, entries[0].Action)
	assert.Equal(t, "username=newcomer", entries[0].Details)
}

func TestUserRepository_RegisterAccountStoresAVerifiedAccountWithoutAToken(t *testing.T) {
	// given the site's first account, created already verified
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	registration := userRegistration("founder", "", "session-token-founder")
	registration.VerificationExpiresAt = time.Time{}
	registration.Account.User.EmailVerified = true

	// when
	created, err := repos.User.RegisterAccount(ctx, registration)

	// then the account needs no verification and no token was stored for it
	require.NoError(t, err)
	assert.True(t, created.EmailVerified)
	signedIn, err := repos.Session.GetUser(ctx, "session-token-founder")
	require.NoError(t, err)
	require.NotNil(t, signedIn)
	assert.False(t, signedIn.MustVerifyEmail(time.Now()))
	assert.Equal(t, 0, countRows(t, repos, "email_verification_tokens"))
}

func TestUserRepository_RegisterAccountRollsBackWhenSessionCreationFails(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	holder := daotest.CreateUser(t, repos, daotest.WithUsername("tokenholder"))
	takenToken := daotest.CreateSession(t, repos, holder.ID)

	// when
	created, err := repos.User.RegisterAccount(ctx, userRegistration("rolledback", "verify-hash-2", takenToken))

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create session")
	assert.Nil(t, created)

	orphan, err := repos.User.GetByUsername(ctx, "rolledback")
	require.NoError(t, err)
	assert.Nil(t, orphan)

	verification, err := repos.EmailVerification.GetByTokenHash(ctx, "verify-hash-2")
	require.NoError(t, err)
	assert.Nil(t, verification)
}

func TestUserRepository_ConfirmEmailVerification(t *testing.T) {
	tests := []struct {
		name      string
		pending   string
		wantEmail string
	}{
		{name: "a plain verification keeps the address and verifies it", pending: "", wantEmail: "current@example.com"},
		{name: "a change applies the new address and verifies it", pending: "new@example.com", wantEmail: "new@example.com"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)
			ctx := context.Background()
			user := daotest.CreateUser(t, repos, daotest.WithEmail("current@example.com"))
			require.NoError(t, repos.EmailVerification.Issue(ctx, spec.NewEmailVerification{TokenHash: "confirm-hash", UserID: user.ID, PendingEmail: tc.pending, ExpiresAt: time.Now().Add(time.Hour)}))

			// when
			err := repos.User.ConfirmEmailVerification(ctx, spec.UserEmailConfirmation{UserID: user.ID, TokenHash: "confirm-hash", PendingEmail: tc.pending})

			// then
			require.NoError(t, err)
			got, err := repos.User.GetByID(ctx, user.ID)
			require.NoError(t, err)
			assert.Equal(t, tc.wantEmail, got.Email)
			assert.True(t, got.EmailVerified)
			token, err := repos.EmailVerification.GetByTokenHash(ctx, "confirm-hash")
			require.NoError(t, err)
			require.NotNil(t, token.UsedAt)
		})
	}
}

func TestUserRepository_ConfirmEmailVerificationRefusesAnAddressTakenInTheMeantime(t *testing.T) {
	// given a change to an address another account claimed after it was requested
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos, daotest.WithEmail("current@example.com"))
	daotest.CreateUser(t, repos, daotest.WithEmail("taken@example.com"))
	require.NoError(t, repos.EmailVerification.Issue(ctx, spec.NewEmailVerification{TokenHash: "race-hash", UserID: user.ID, PendingEmail: "Taken@example.com", ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	err := repos.User.ConfirmEmailVerification(ctx, spec.UserEmailConfirmation{UserID: user.ID, TokenHash: "race-hash", PendingEmail: "Taken@example.com"})

	// then nothing changes and the token stays unused
	require.Error(t, err)
	got, err := repos.User.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "current@example.com", got.Email)
	token, err := repos.EmailVerification.GetByTokenHash(ctx, "race-hash")
	require.NoError(t, err)
	assert.Nil(t, token.UsedAt)
}

func TestUserRepository_ResetPasswordCancelsAPendingEmailChange(t *testing.T) {
	// given an account with a pending change and a live session
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	sessionToken := daotest.CreateSession(t, repos, user.ID)
	require.NoError(t, repos.EmailVerification.Issue(ctx, spec.NewEmailVerification{TokenHash: "pending-hash", UserID: user.ID, PendingEmail: "attacker@example.com", ExpiresAt: time.Now().Add(time.Hour)}))
	require.NoError(t, repos.PasswordReset.Issue(ctx, spec.NewPasswordReset{TokenHash: "reset-hash", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	err := repos.User.ResetPassword(ctx, spec.PasswordUpdate{UserID: user.ID, PasswordHash: "new-hash", TokenHash: "reset-hash"})

	// then
	require.NoError(t, err)
	pending, err := repos.EmailVerification.GetByTokenHash(ctx, "pending-hash")
	require.NoError(t, err)
	assert.Nil(t, pending)
	signedOut, err := repos.Session.GetUser(ctx, sessionToken)
	require.NoError(t, err)
	assert.Nil(t, signedOut)
}

func TestUserDAO_KeepsEveryMembersSettingsInOneDocumentAndLoadsItWithTheUser(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	member := daotest.CreateUser(t, repos)
	other := daotest.CreateUser(t, repos)

	// when
	require.NoError(t, repos.User.SetSettings(ctx, spec.UserSettingsUpdate{UserID: member.ID, Settings: model.UserSettings{Font: "lexend"}}))
	require.NoError(t, repos.User.SetSettings(ctx, spec.UserSettingsUpdate{UserID: member.ID, Settings: model.UserSettings{TextSize: "large"}}))
	require.NoError(t, repos.User.SetSettings(ctx, spec.UserSettingsUpdate{UserID: member.ID, Settings: model.UserSettings{Font: "atkinson"}}))
	got, err := repos.User.GetByID(ctx, member.ID)
	require.NoError(t, err)
	untouched, err := repos.User.GetByID(ctx, other.ID)

	// then each save joins the one document, a later choice replaces the first, and a member with no settings has none
	require.NoError(t, err)
	assert.Equal(t, model.UserSettings{Font: "atkinson", TextSize: "large"}, got.Settings)
	assert.Equal(t, model.UserSettings{}, untouched.Settings)
}
