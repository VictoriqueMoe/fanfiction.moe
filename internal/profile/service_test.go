package profile

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/social"
	"fanfiction.moe/internal/upload"
	userpkg "fanfiction.moe/internal/user"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		users    *repository.MockUserRepository
		fanfics  *repository.MockFanficRepository
		audit    *repository.MockAuditLogRepository
		user     *userpkg.MockService
		upload   *upload.MockService
		settings *settings.MockService
		blocks   *block.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		users:    repository.NewMockUserRepository(t),
		fanfics:  repository.NewMockFanficRepository(t),
		audit:    repository.NewMockAuditLogRepository(t),
		user:     userpkg.NewMockService(t),
		upload:   upload.NewMockService(t),
		settings: settings.NewMockService(t),
		blocks:   block.NewMockService(t),
	}
	m.fanfics.EXPECT().GetLanguages(mock.Anything).Return([]model.Language{{Code: "en", Name: "English"}, {Code: "de", Name: "German"}}, nil).Maybe()
	svc := NewService(m.users, m.fanfics, m.audit, m.user, m.upload, m.settings, contentfilter.New(), contentfilter.New(), m.blocks).(*service)

	return svc, m
}

func profileOf(id uuid.UUID, edit func(*model.User)) *model.User {
	user := &model.User{
		ID:                 id,
		Username:           "alice",
		DisplayName:        "Alice",
		Email:              "a@x.com",
		EmailNotifications: true,
		DefaultProfileTab:  "series",
		DMsFrom:            "following",
		BanReason:          "spam",
	}
	if edit != nil {
		edit(user)
	}

	return user
}

func TestGetProfile_SelfViewIncludesPrivate(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.blocks.EXPECT().GetBlockedIDs(mock.Anything, userID).Return(nil, nil)
	m.users.EXPECT().GetProfileByUsername(mock.Anything, spec.UserProfileLookup{Username: "alice", Reader: spec.Reader{ID: userID}}).
		Return(&model.UserProfile{User: *profileOf(userID, nil), Stats: model.UserStats{StoryCount: 3, FollowerCount: 2}}, nil)

	// when
	got, err := svc.GetProfile(context.Background(), "alice", spec.Reader{ID: userID})

	// then
	require.NoError(t, err)
	assert.Equal(t, "a@x.com", got.Email)
	assert.Equal(t, 3, got.Stats.StoryCount)
	assert.Equal(t, 2, got.Stats.FollowerCount)
	require.NotNil(t, got.Private)
	assert.Equal(t, "series", got.Private.DefaultProfileTab)
	assert.True(t, got.Private.EmailNotifications)
}

func TestGetProfile_OthersSeeNoPrivateFieldsEmailOrStaffNotes(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	viewer := spec.Reader{ID: uuid.New(), HidesMature: true, Languages: []string{"de"}}
	blocked := []uuid.UUID{uuid.New()}
	m.blocks.EXPECT().GetBlockedIDs(mock.Anything, viewer.ID).Return(blocked, nil)
	m.users.EXPECT().GetProfileByUsername(mock.Anything, spec.UserProfileLookup{Username: "alice", Reader: viewer, ExcludeUserIDs: blocked}).
		Return(&model.UserProfile{User: *profileOf(userID, nil)}, nil)

	// when
	got, err := svc.GetProfile(context.Background(), "alice", viewer)

	// then
	require.NoError(t, err)
	assert.Nil(t, got.Private)
	assert.Empty(t, got.Email)
	assert.Empty(t, got.BanReason)
	assert.Equal(t, "following", got.DMsFrom)
}

func TestGetProfile_PublicEmailVisibleToOthers(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.blocks.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.users.EXPECT().GetProfileByUsername(mock.Anything, mock.Anything).
		Return(&model.UserProfile{User: *profileOf(uuid.New(), func(u *model.User) { u.EmailPublic = true })}, nil)

	// when
	got, err := svc.GetProfile(context.Background(), "alice", spec.Reader{})

	// then
	require.NoError(t, err)
	assert.Equal(t, "a@x.com", got.Email)
}

func TestGetProfile_NotFound(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.blocks.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.users.EXPECT().GetProfileByUsername(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	_, err := svc.GetProfile(context.Background(), "nobody", spec.Reader{})

	// then
	assert.ErrorIs(t, err, ErrUserNotFound)
}

func TestGetProfile_AFailedReadIsSurfaced(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.blocks.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.users.EXPECT().GetProfileByUsername(mock.Anything, mock.Anything).Return(nil, errors.New("db down"))

	// when
	_, err := svc.GetProfile(context.Background(), "alice", spec.Reader{})

	// then
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrUserNotFound)
}

func TestUpdateProfile_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	req := dto.UpdateProfileRequest{DisplayName: "New Name", Website: " https://example.com ", BannerPosition: 140}
	expected := req
	expected.Website = "https://example.com"
	expected.SocialFediverse = new("")
	expected.BannerPosition = 100
	expected.DefaultProfileTab = "stories"
	expected.DMsFrom = "following"
	expected.StoryLanguages = []string{}
	m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, nil), nil)
	m.users.EXPECT().UpdateProfile(mock.Anything, spec.UserProfileUpdate{UserID: userID, Profile: expected}).Return(nil)

	// when
	err := svc.UpdateProfile(context.Background(), userID, req)

	// then
	require.NoError(t, err)
}

func TestUpdateProfile_Fediverse(t *testing.T) {
	tests := []struct {
		name string
		sent *string
		want string
	}{
		{name: "a new handle is trimmed and saved", sent: new(" @fox@mastodon.social "), want: "@fox@mastodon.social"},
		{name: "an empty handle clears it", sent: new(""), want: ""},
		{name: "a client that does not know the field leaves it alone", sent: nil, want: "@old@mastodon.social"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, func(u *model.User) {
				u.SocialFediverse = "@old@mastodon.social"
			}), nil)
			var saved spec.UserProfileUpdate
			m.users.EXPECT().UpdateProfile(mock.Anything, mock.Anything).
				Run(func(_ context.Context, update spec.UserProfileUpdate, _ ...*sql.Tx) {
					saved = update
				}).
				Return(nil)

			// when
			err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{DisplayName: "A", SocialFediverse: tt.sent})

			// then
			require.NoError(t, err)
			require.NotNil(t, saved.Profile.SocialFediverse)
			assert.Equal(t, tt.want, *saved.Profile.SocialFediverse)
		})
	}
}

func TestUpdateProfile_SocialAccounts(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, func(u *model.User) {
		u.SocialGithub = " ink well "
	}), nil)
	var saved dto.UpdateProfileRequest
	m.users.EXPECT().UpdateProfile(mock.Anything, mock.Anything).
		Run(func(_ context.Context, update spec.UserProfileUpdate, _ ...*sql.Tx) {
			saved = update.Profile
		}).
		Return(nil)

	// when
	err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{
		DisplayName:   "A",
		SocialTwitter: "https://x.com/FeatherineFAA",
		SocialTumblr:  "https://www.tumblr.com/blog/filigranka",
		SocialBluesky: "https://bsky.app/profile/lamps.bsky.social",
		SocialGithub:  "ink well",
	})

	// then links become usernames, and an old value that was not touched does not block the save
	require.NoError(t, err)
	assert.Equal(t, "FeatherineFAA", saved.SocialTwitter)
	assert.Equal(t, "filigranka", saved.SocialTumblr)
	assert.Equal(t, "lamps.bsky.social", saved.SocialBluesky)
	assert.Equal(t, "ink well", saved.SocialGithub)
}

func TestUpdateProfile_RefusesABadSocialAccount(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, nil), nil)

	// when
	err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{DisplayName: "A", SocialTwitter: "https://example.com/fox"})

	// then
	require.Equal(t, social.InvalidError{Platform: social.X}, err)
}

func TestUpdateProfile_HidesMatureStoriesByDefaultForSomeoneUnderEighteen(t *testing.T) {
	yearsAgo := func(years int) string {
		return time.Now().UTC().AddDate(-years, 0, 0).Format(dobLayout)
	}
	sixteen := yearsAgo(16)

	tests := []struct {
		name     string
		current  string
		dob      string
		asked    bool
		wantHide bool
	}{
		{name: "someone under 18 who supplies their age", dob: sixteen, wantHide: true},
		{name: "the day before turning 18", dob: time.Now().UTC().AddDate(-18, 0, 1).Format(dobLayout), wantHide: true},
		{name: "on their 18th birthday", dob: yearsAgo(18), wantHide: false},
		{name: "an adult", dob: yearsAgo(30), wantHide: false},
		{name: "no age supplied", dob: "", wantHide: false},
		{name: "an under-18 who already saved their age can turn it off", current: sixteen, dob: sixteen, wantHide: false},
		{name: "an adult who asks keeps it", dob: yearsAgo(30), asked: true, wantHide: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, func(u *model.User) { u.DOB = tt.current }), nil)
			m.users.EXPECT().UpdateProfile(mock.Anything, mock.MatchedBy(func(update spec.UserProfileUpdate) bool {
				return update.Profile.HideMature == tt.wantHide
			})).Return(nil)

			// when
			err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{DisplayName: "A", DOB: tt.dob, HideMature: tt.asked})

			// then
			require.NoError(t, err)
		})
	}
}

func TestProfileResponse_ShowsTheDateOfBirthOnlyWhenPublicOrYourOwn(t *testing.T) {
	tests := []struct {
		name   string
		public bool
		isSelf bool
		want   string
	}{
		{name: "public to another reader", public: true, want: "2000-04-15"},
		{name: "private to another reader"},
		{name: "private to its owner", isSelf: true, want: "2000-04-15"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			profile := model.UserProfile{User: *profileOf(uuid.New(), func(u *model.User) {
				u.DOB = "2000-04-15"
				u.DOBPublic = tt.public
			})}

			// when
			got := profile.ToProfileResponse(tt.isSelf)

			// then
			assert.Equal(t, tt.want, got.DOB)
			assert.Equal(t, tt.public, got.DOBPublic)
		})
	}
}

func TestUpdateProfile_DisplayNameLocked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, func(u *model.User) {
		u.DisplayName = "Locked Name"
		u.DisplayNameLocked = true
	}), nil)

	// when
	err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{DisplayName: "Something Else"})

	// then
	require.ErrorIs(t, err, ErrDisplayNameLocked)
}

func TestUpdateProfile_LockedNameUnchangedStillSaves(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, func(u *model.User) {
		u.DisplayName = "Locked Name"
		u.DisplayNameLocked = true
	}), nil)
	m.users.EXPECT().UpdateProfile(mock.Anything, mock.Anything).Return(nil)

	// when
	err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{DisplayName: "Locked Name", Bio: "new bio"})

	// then
	require.NoError(t, err)
}

func TestUpdateProfile_RefusesBadInput(t *testing.T) {
	tests := []struct {
		name string
		req  dto.UpdateProfileRequest
		want error
	}{
		{name: "empty display name", req: dto.UpdateProfileRequest{DisplayName: "   "}, want: ErrEmptyDisplayName},
		{name: "unknown tab", req: dto.UpdateProfileRequest{DisplayName: "A", DefaultProfileTab: "theories"}, want: ErrInvalidDefaultProfileTab},
		{name: "script website", req: dto.UpdateProfileRequest{DisplayName: "A", Website: "javascript:alert(1)"}, want: ErrInvalidWebsite},
		{name: "website without a host", req: dto.UpdateProfileRequest{DisplayName: "A", Website: "https://"}, want: ErrInvalidWebsite},
		{name: "unknown letters setting", req: dto.UpdateProfileRequest{DisplayName: "A", DMsFrom: "friends"}, want: ErrInvalidDMsFrom},
		{name: "date of birth in the wrong format", req: dto.UpdateProfileRequest{DisplayName: "A", DOB: "15-04-2000"}, want: ErrInvalidDOB},
		{name: "date of birth in the future", req: dto.UpdateProfileRequest{DisplayName: "A", DOB: time.Now().UTC().AddDate(1, 0, 0).Format(dobLayout)}, want: ErrFutureDOB},
		{name: "a default language the site does not have", req: dto.UpdateProfileRequest{DisplayName: "A", DefaultLanguage: "klingon"}, want: ErrUnknownLanguage},
		{name: "a story language the site does not have", req: dto.UpdateProfileRequest{DisplayName: "A", StoryLanguages: []string{"en", "klingon"}}, want: ErrUnknownLanguage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			userID := uuid.New()
			m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, nil), nil).Maybe()

			// when
			err := svc.UpdateProfile(context.Background(), userID, tt.req)

			// then
			require.ErrorIs(t, err, tt.want)
			m.users.AssertNotCalled(t, "UpdateProfile", mock.Anything, mock.Anything)
		})
	}
}

func TestUpdateProfile_KeepsEachChosenLanguageOnce(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, nil), nil)
	m.users.EXPECT().UpdateProfile(mock.Anything, mock.MatchedBy(func(s spec.UserProfileUpdate) bool {
		return s.Profile.DefaultLanguage == "de" && slices.Equal(s.Profile.StoryLanguages, []string{"en", "de"})
	})).Return(nil)

	// when
	err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{
		DisplayName:     "A",
		DefaultLanguage: "de",
		StoryLanguages:  []string{"en", "de", "en"},
	})

	// then
	require.NoError(t, err)
}

func TestUpdateProfile_TrimsAndClampsGenderAndPronouns(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, userID).Return(profileOf(userID, nil), nil)
	m.users.EXPECT().UpdateProfile(mock.Anything, mock.MatchedBy(func(s spec.UserProfileUpdate) bool {
		return s.Profile.PronounSubject == strings.Repeat("x", maxPronounLength) &&
			s.Profile.PronounPossessive == "xem" &&
			s.Profile.Gender == strings.Repeat("g", maxGenderLength)
	})).Return(nil)

	// when
	err := svc.UpdateProfile(context.Background(), userID, dto.UpdateProfileRequest{
		DisplayName:       "A",
		Gender:            "  " + strings.Repeat("g", 60),
		PronounSubject:    strings.Repeat("x", 40),
		PronounPossessive: " xem ",
	})

	// then
	require.NoError(t, err)
}

func TestUploadAvatar_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.settings.EXPECT().GetInt(mock.Anything, config.SettingMaxImageSize).Return(1024)
	m.upload.EXPECT().SaveImage(mock.Anything, "avatars", userID, int64(10), int64(1024), mock.Anything).Return("/uploads/avatars/a.webp", nil)
	m.users.EXPECT().UpdateAvatarURL(mock.Anything, spec.UserAvatarUpdate{UserID: userID, AvatarURL: "/uploads/avatars/a.webp"}).Return(nil)

	// when
	got, err := svc.UploadAvatar(context.Background(), userID, 10, strings.NewReader("image"))

	// then
	require.NoError(t, err)
	assert.Equal(t, "/uploads/avatars/a.webp", got)
}

func TestUploadBanner_UploadErrorIsReturned(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.settings.EXPECT().GetInt(mock.Anything, config.SettingMaxImageSize).Return(1024)
	m.upload.EXPECT().SaveImage(mock.Anything, "banners", userID, int64(10), int64(1024), mock.Anything).Return("", upload.ErrInvalidFileType)

	// when
	_, err := svc.UploadBanner(context.Background(), userID, 10, strings.NewReader("image"))

	// then
	require.ErrorIs(t, err, upload.ErrInvalidFileType)
	m.users.AssertNotCalled(t, "UpdateBannerURL", mock.Anything, mock.Anything)
}

func TestDeleteAccount_OK_CleansUpUploadsAndKeepsNoNameInTheAuditLog(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	user := profileOf(userID, func(u *model.User) {
		u.AvatarURL = "/uploads/avatars/a.webp"
		u.BannerURL = "/uploads/banners/b.webp"
	})
	m.user.EXPECT().CheckPassword(mock.Anything, userID, "pw").Return(user, nil)
	m.users.EXPECT().RemoveAccount(mock.Anything, spec.AccountDeletion{
		UserID: userID,
		Audit: audit.NewEntry{
			ActorID:    userID,
			Action:     audit.ActionDeleteAccount,
			TargetType: audit.TargetUser,
			TargetID:   userID.String(),
		},
	}).Return(nil)
	m.upload.EXPECT().Delete([]string{"/uploads/avatars/a.webp", "/uploads/banners/b.webp"}).Return()

	// when
	err := svc.DeleteAccount(context.Background(), userID, dto.DeleteAccountRequest{Password: "pw"})

	// then
	require.NoError(t, err)
}

func TestDeleteAccount_UnknownUserIsRejected(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.user.EXPECT().CheckPassword(mock.Anything, userID, "pw").Return(nil, userpkg.ErrUserNotFound)

	// when
	err := svc.DeleteAccount(context.Background(), userID, dto.DeleteAccountRequest{Password: "pw"})

	// then
	require.ErrorIs(t, err, userpkg.ErrUserNotFound)
	m.users.AssertNotCalled(t, "DeleteAccount", mock.Anything, mock.Anything)
}

func TestDeleteAccount_WrongPasswordIsRejected(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.user.EXPECT().CheckPassword(mock.Anything, userID, "wrong").Return(nil, userpkg.ErrIncorrectPassword)

	// when
	err := svc.DeleteAccount(context.Background(), userID, dto.DeleteAccountRequest{Password: "wrong"})

	// then
	require.ErrorIs(t, err, userpkg.ErrIncorrectPassword)
	m.users.AssertNotCalled(t, "DeleteAccount", mock.Anything, mock.Anything)
}

func TestDeleteAccount_DeleteRepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID := uuid.New()
	m.user.EXPECT().CheckPassword(mock.Anything, userID, "pw").Return(profileOf(userID, nil), nil)
	m.users.EXPECT().RemoveAccount(mock.Anything, mock.MatchedBy(func(s spec.AccountDeletion) bool { return s.UserID == userID })).Return(errors.New("db down"))

	// when
	err := svc.DeleteAccount(context.Background(), userID, dto.DeleteAccountRequest{Password: "pw"})

	// then
	require.Error(t, err)
	m.upload.AssertNotCalled(t, "Delete", mock.Anything)
}
